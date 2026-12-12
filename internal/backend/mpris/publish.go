package mpris

import (
	"context"
	"encoding/hex"
	"math"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/godbus/dbus/v5/prop"

	"github.com/stiffis/sidraCLI/internal/music"
)

const rootInterface = "org.mpris.MediaPlayer2"
const trackPrefix = "/org/mpris/MediaPlayer2/track/"

type desktopPlayer struct {
	conn   *dbus.Conn
	call   func(context.Context, string, any, any) error
	mu     sync.RWMutex
	status music.Status
}

// Publish registers the embedded player on the local desktop bus. A busy name
// or an unavailable bus leaves the terminal player fully functional.
func Publish(call func(context.Context, string, any, any) error, initial music.Status) (func(music.Status), func()) {
	conn, err := session(context.Background(), &signals{})
	if err != nil {
		return nil, nil
	}
	d := &desktopPlayer{conn: conn, call: call, status: initial}
	root := desktopRoot{}
	properties := desktopProperties{d}
	node := &introspect.Node{Name: string(path), Interfaces: []introspect.Interface{prop.IntrospectData}}
	methodNames := map[string]string{"SeekRelative": "Seek"}
	for _, api := range []struct {
		name    string
		methods any
	}{{rootInterface, root}, {player, d}} {
		iface := introspect.Interface{Name: api.name, Methods: introspect.Methods(api.methods)}
		for i, m := range iface.Methods {
			if name, ok := methodNames[m.Name]; ok {
				iface.Methods[i].Name = name
			}
		}
		values, _ := properties.GetAll(api.name)
		for key, value := range values {
			access := "read"
			if api.name == player && writable(key) {
				access = "readwrite"
			}
			iface.Properties = append(iface.Properties, introspect.Property{Name: key, Type: value.Signature().String(), Access: access})
		}
		if api.name == player {
			iface.Signals = []introspect.Signal{{Name: "Seeked", Args: []introspect.Arg{{Name: "Position", Type: "x"}}}}
		}
		node.Interfaces = append(node.Interfaces, iface)
		if conn.ExportWithMap(api.methods, methodNames, path, api.name) != nil {
			conn.Close()
			return nil, nil
		}
	}
	if conn.Export(properties, path, props) != nil || conn.Export(introspect.NewIntrospectable(node), path, "org.freedesktop.DBus.Introspectable") != nil {
		conn.Close()
		return nil, nil
	}
	reply, err := conn.RequestName(prefix+"sidraCLI", dbus.NameFlagDoNotQueue)
	if err != nil || reply != dbus.RequestNameReplyPrimaryOwner {
		conn.Close()
		return nil, nil
	}
	return d.update, func() { conn.Close() }
}

func (d *desktopPlayer) update(s music.Status) {
	d.mu.Lock()
	old := d.status
	if s.ObservedAt.Before(old.ObservedAt) {
		d.mu.Unlock()
		return
	}
	d.status = s
	d.mu.Unlock()
	changes := old.Diff(s, 750*time.Millisecond)
	if changes == 0 {
		return
	}
	if changes&music.FieldPosition != 0 && changes&music.FieldTrack == 0 {
		_ = d.conn.Emit(path, player+".Seeked", s.Position.Microseconds())
	}
	if changes&^music.FieldPosition == 0 {
		return
	}
	previous, current := playerValues(old), playerValues(s)
	delta := make(map[string]dbus.Variant)
	for k, v := range current {
		if k != "Position" && !reflect.DeepEqual(previous[k], v) {
			delta[k] = v
		}
	}
	if len(delta) > 0 {
		_ = d.conn.Emit(path, props+".PropertiesChanged", player, delta, []string{})
	}
}
func variants(values map[string]any) map[string]dbus.Variant {
	result := make(map[string]dbus.Variant, len(values))
	for k, v := range values {
		result[k] = dbus.MakeVariant(v)
	}
	return result
}
func playerValues(s music.Status) map[string]dbus.Variant {
	state := "Stopped"
	if s.State == music.StatePlaying {
		state = "Playing"
	} else if s.State == music.StatePaused {
		state = "Paused"
	}
	meta := map[string]dbus.Variant{}
	if s.HasTrack {
		t := s.Track
		meta = variants(map[string]any{
			"mpris:trackid": dbus.ObjectPath(trackPrefix + hex.EncodeToString([]byte(t.Ref.ID))),
			"mpris:length":  s.Duration.Microseconds(),
			"xesam:title":   t.Title,
			"xesam:artist":  []string{t.Artist},
			"xesam:album":   t.Album,
		})
		if t.Art.URL != "" {
			meta["mpris:artUrl"] = dbus.MakeVariant(t.Art.URL)
		}
	}
	loop := "None"
	if s.Repeat == music.RepeatOne {
		loop = "Track"
	} else if s.Repeat == music.RepeatAll {
		loop = "Playlist"
	}
	return variants(map[string]any{
		"Metadata":       meta,
		"PlaybackStatus": state, "LoopStatus": loop,
		"Rate": s.PlaybackRate(), "MinimumRate": 1.0, "MaximumRate": 1.0, "Shuffle": s.Shuffle,
		"Volume":   float64(s.Volume) / 100,
		"Position": s.PositionAt(time.Now()).Microseconds(), "CanPlay": s.HasTrack, "CanPause": s.HasTrack, "CanSeek": s.HasTrack && s.Duration > 0,
		"CanControl": true,
		"CanGoNext":  s.HasTrack, "CanGoPrevious": s.HasTrack,
	})
}

func unavailable() *dbus.Error {
	return dbus.NewError("org.freedesktop.DBus.Error.NotSupported", []any{"Unsupported operation"})
}

type desktopRoot struct{}

func (desktopRoot) Raise() *dbus.Error { return unavailable() }
func (desktopRoot) Quit() *dbus.Error  { return unavailable() }

func (d *desktopPlayer) send(command string, value any, track string) *dbus.Error {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := d.call(ctx, "desktop", map[string]any{"command": command, "value": value, "track": track}, nil); err != nil {
		return dbus.MakeFailedError(err)
	}
	return nil
}
func (d *desktopPlayer) Play() *dbus.Error                     { return d.send("play", nil, "") }
func (d *desktopPlayer) PlayPause() *dbus.Error                { return d.send("playPause", nil, "") }
func (d *desktopPlayer) Pause() *dbus.Error                    { return d.send("pause", nil, "") }
func (d *desktopPlayer) Stop() *dbus.Error                     { return d.send("stop", nil, "") }
func (d *desktopPlayer) Next() *dbus.Error                     { return d.send("next", nil, "") }
func (d *desktopPlayer) Previous() *dbus.Error                 { return d.send("previous", nil, "") }
func (d *desktopPlayer) OpenUri(string) *dbus.Error            { return unavailable() }
func (d *desktopPlayer) SeekRelative(offset int64) *dbus.Error { return d.seek("seek", offset, "") }
func (d *desktopPlayer) SetPosition(track dbus.ObjectPath, pos int64) *dbus.Error {
	id, ok := strings.CutPrefix(string(track), trackPrefix)
	if !ok || len(id) > 256 || pos < 0 {
		return nil
	}
	raw, err := hex.DecodeString(id)
	if err != nil || len(raw) == 0 {
		return nil
	}
	return d.seek("setPosition", pos, string(raw))
}

func (d *desktopPlayer) seek(command string, value int64, track string) *dbus.Error {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	var result *struct {
		Track    string
		Position int64
	}
	if err := d.call(ctx, "desktop", map[string]any{"command": command, "value": value, "track": track}, &result); err != nil {
		return dbus.MakeFailedError(err)
	}
	if result == nil {
		return nil
	}
	d.mu.Lock()
	if d.status.HasTrack && d.status.Track.Ref.ID == result.Track {
		d.status.Position = time.Duration(result.Position) * time.Microsecond
		d.status.ObservedAt = time.Now()
	}
	d.mu.Unlock()
	_ = d.conn.Emit(path, player+".Seeked", result.Position)
	return nil
}

type desktopProperties struct{ d *desktopPlayer }

func (p desktopProperties) GetAll(iface string) (map[string]dbus.Variant, *dbus.Error) {
	switch iface {
	case rootInterface:
		return variants(map[string]any{
			"CanQuit":  false,
			"CanRaise": false, "HasTrackList": false,
			"Identity":            "sidraCLI",
			"SupportedUriSchemes": []string{}, "SupportedMimeTypes": []string{},
		}), nil
	case player:
		p.d.mu.RLock()
		s := p.d.status
		p.d.mu.RUnlock()
		return playerValues(s), nil
	default:
		return nil, dbus.NewError("org.freedesktop.DBus.Error.UnknownInterface", []any{iface})
	}
}
func (p desktopProperties) Get(iface, name string) (dbus.Variant, *dbus.Error) {
	values, err := p.GetAll(iface)
	if err != nil {
		return dbus.Variant{}, err
	}
	if v, ok := values[name]; ok {
		return v, nil
	}
	return dbus.Variant{}, dbus.NewError("org.freedesktop.DBus.Error.UnknownProperty", []any{name})
}
func writable(name string) bool {
	return name == "Volume" || name == "Shuffle" || name == "LoopStatus" || name == "Rate"
}
func (p desktopProperties) Set(iface, name string, v dbus.Variant) *dbus.Error {
	if _, err := p.Get(iface, name); err != nil {
		return err
	}
	if iface != player || !writable(name) {
		return dbus.NewError("org.freedesktop.DBus.Error.PropertyReadOnly", []any{name})
	}
	switch name {
	case "Volume":
		if n, ok := v.Value().(float64); ok && !math.IsNaN(n) && !math.IsInf(n, 0) {
			return p.d.send("volume", max(0.0, min(1.0, n)), "")
		}
	case "Rate":
		if n, ok := v.Value().(float64); ok && n == 1 {
			return nil
		}
	case "Shuffle":
		if on, ok := v.Value().(bool); ok {
			return p.d.send("shuffle", on, "")
		}
	case "LoopStatus":
		if mode, ok := v.Value().(string); ok {
			for i, value := range []string{"None", "Track", "Playlist"} {
				if value == mode {
					return p.d.send("loop", i, "")
				}
			}
		}
	}
	return dbus.NewError("org.freedesktop.DBus.Error.InvalidArgs", []any{name})
}
