package music

import (
	"encoding/xml"
	"errors"
	"io"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// ParseAppleLyrics joins Apple's sidecar captions to the original TTML paragraphs.
// Identical text in repeated verses can have different annotations.
func ParseAppleLyrics(raw, target string) (Lyrics, error) {
	if len(raw) > 1000000 {
		return Lyrics{}, errors.New("lyrics document too large")
	}
	d := xml.NewDecoder(strings.NewReader(raw))
	type paragraph struct {
		key  string
		line LyricLine
	}
	var rows []paragraph
	var translation, pronunciation captionLayer
	var layer *captionLayer
	head, body := false, false
	depth := 0
	for {
		token, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return Lyrics{}, err
		}
		switch t := token.(type) {
		case xml.StartElement:
			depth++
			if depth > 64 {
				return Lyrics{}, errors.New("lyrics XML too deep")
			}
			switch t.Name.Local {
			case "head":
				head = true
			case "body":
				body = true
			case "translation", "transliteration":
				if !head {
					continue
				}
				lang := attr(t, "lang")
				layer = nil
				if len(lang) > 35 || !lyricLanguageTag.MatchString(lang) {
					continue
				}
				if t.Name.Local == "translation" && sameLanguage(lang, target) {
					rank := 1
					if strings.EqualFold(lang, target) {
						rank += 2
					}
					if attr(t, "type") == "subtitle" {
						rank++
					}
					layer = translation.selectLanguage(lang, rank)
				} else if t.Name.Local == "transliteration" && strings.Contains("-"+strings.ToLower(lang)+"-", "-latn-") {
					layer = pronunciation.selectLanguage(lang, 1)
				}
			case "p":
				if !body {
					continue
				}
				if len(rows) >= maxLyricCues {
					return Lyrics{}, errors.New("too many lyric lines")
				}
				value, err := captionText(d)
				if err != nil {
					return Lyrics{}, err
				}
				depth--
				if value != "" {
					rows = append(rows, paragraph{attr(t, "key"), LyricLine{StartMS: captionTime(attr(t, "begin")), Text: value}})
				}
			case "text":
				if !head || layer == nil {
					continue
				}
				key := strings.TrimPrefix(attr(t, "for"), "#")
				value, err := captionText(d)
				if err != nil {
					return Lyrics{}, err
				}
				depth--
				if key == "" || value == "" {
					continue
				}
				layer.lines[key] = value
			}
		case xml.EndElement:
			depth--
			switch t.Name.Local {
			case "translation", "transliteration":
				layer = nil
			case "head":
				head = false
			case "body":
				body = false
			}
		}
	}
	if len(rows) == 0 {
		return Lyrics{}, ErrNoLyrics
	}
	result := Lyrics{Source: "Apple Music"}
	for _, p := range rows {
		l := p.line
		l.Translation, l.Pronunciation = translation.lines[p.key], pronunciation.lines[p.key]
		if l.Translation != "" {
			result.TranslationLanguage = translation.language
		}
		if l.Pronunciation != "" {
			result.PronunciationLanguage = pronunciation.language
		}
		if l.StartMS < 0 {
			result.Untimed = true
		}
		result.Lines = append(result.Lines, l)
	}
	if !result.Untimed {
		slices.SortStableFunc(result.Lines, func(a, b LyricLine) int { return int(a.StartMS - b.StartMS) })
	}
	plain := make([]string, len(result.Lines))
	for i, l := range result.Lines {
		plain[i] = l.Text
	}
	result.Text = strings.Join(plain, "\n")
	return result, nil
}

var lyricLanguageTag = regexp.MustCompile(`(?i)^[a-z]{2,3}(-[a-z0-9]{2,8})*$`)

type captionLayer struct {
	language string
	rank     int
	lines    map[string]string
}

func (c *captionLayer) selectLanguage(lang string, rank int) *captionLayer {
	if rank > c.rank {
		*c = captionLayer{language: lang, rank: rank, lines: make(map[string]string)}
	}
	if c.rank == rank && strings.EqualFold(c.language, lang) {
		return c
	}
	return nil
}

func sameLanguage(a, b string) bool {
	a, _, _ = strings.Cut(a, "-")
	b, _, _ = strings.Cut(b, "-")
	return a != "" && strings.EqualFold(a, b)
}

func attr(e xml.StartElement, local string) string {
	for _, a := range e.Attr {
		if a.Name.Local == local {
			return a.Value
		}
	}
	return ""
}

func captionText(d *xml.Decoder) (string, error) {
	var b strings.Builder
	depth := 1
	for depth > 0 {
		t, err := d.Token()
		if err != nil {
			return "", err
		}
		switch v := t.(type) {
		case xml.StartElement:
			depth++
			if depth > 64 {
				return "", errors.New("lyric line too deep")
			}
			if v.Name.Local == "br" {
				b.WriteByte(' ')
			}
		case xml.EndElement:
			depth--
		case xml.CharData:
			b.Write(v)
		}
	}
	// Preserve whitespace between words and join adjacent syllables without adding spaces.
	return lyricPrefix(strings.Join(strings.Fields(b.String()), " "), maxCueBytes), nil
}

func captionTime(s string) int64 {
	if strings.HasSuffix(s, "ms") {
		v, err := strconv.ParseFloat(strings.TrimSuffix(s, "ms"), 64)
		if err == nil && v >= 0 && v <= 86400000 {
			return int64(math.Round(v))
		}
		return -1
	}
	s = strings.TrimSuffix(s, "s")
	parts := strings.Split(s, ":")
	if len(parts) > 3 {
		return -1
	}
	var sec float64
	for i, part := range parts {
		v, err := strconv.ParseFloat(part, 64)
		if err != nil || math.IsNaN(v) || v < 0 || (i > 0 && v >= 60) {
			return -1
		}
		sec = sec*60 + v
	}
	if sec > 86400 {
		return -1
	}
	return int64(math.Round(sec * 1000))
}
