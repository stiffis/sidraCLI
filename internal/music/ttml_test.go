package music

import (
	"errors"
	"testing"
	"time"
)

func TestAppleLyricsLinksRepeatedLinesByKeyAndChoosesTheRequestedLanguage(t *testing.T) {
	raw := `<tt xmlns:i="http://music.apple.com/lyric-ttml-internal"><head><metadata>
	<translation xml:lang="en"><text for="b">Wrong language</text></translation>
	<translation xml:lang="es-ES"><text for="b">Regional</text></translation>
	<translation xml:lang="es" type="subtitle"><text for="b">Segunda</text><text for="a">Primera</text></translation>
	<transliteration xml:lang="ja-Kana"><text for="c">kana</text></transliteration>
	<transliteration xml:lang="ja-Latn"><text for="#a"><span>a</span><span>sa</span></text></transliteration>
	</metadata></head><body><div>
	<p i:key="b" begin="01:00.250">Echo</p><p i:key="a" begin="100ms"><span>E</span><span>cho</span></p>
	<p i:key="c" begin="1:00:00"><span>End</span><br/>here</p></div></body></tt>`
	doc, err := ParseAppleLyrics(raw, "es")
	if err != nil {
		t.Fatal(err)
	}
	if doc.TranslationLanguage != "es" || doc.PronunciationLanguage != "ja-Latn" || doc.Untimed || len(doc.Lines) != 3 {
		t.Fatalf("unexpected lyric layers: %#v", doc)
	}
	want := []LyricLine{
		{Text: "Echo", StartMS: 100, Translation: "Primera", Pronunciation: "asa"},
		{Text: "Echo", StartMS: 60250, Translation: "Segunda"},
		{Text: "End here", StartMS: 3600000},
	}
	for i := range want {
		if doc.Lines[i] != want[i] {
			t.Errorf("line %d = %#v, want %#v", i, doc.Lines[i], want[i])
		}
	}
	if doc.ActiveLine(60249) != 0 || doc.ActiveLine(60250) != 1 {
		t.Error("karaoke advanced at the wrong time")
	}
}

func TestAppleLyricsKeepsUntimedOriginalAndSkipsUnmatchedLayers(t *testing.T) {
	raw := `<tt><head><translation xml:lang="es-MX"><text for="unrelated">Otro</text></translation></head>
	<body><p>First</p><p>Second</p></body></tt>`
	doc, err := ParseAppleLyrics(raw, "es")
	if err != nil {
		t.Fatal(err)
	}
	if doc.TranslationLanguage != "" || doc.PronunciationLanguage != "" || doc.Text != "First\nSecond" || !doc.Untimed {
		t.Fatalf("unexpected plain lyrics: %#v", doc)
	}
	if _, ok := doc.NextChange(time.Second); ok || doc.ActiveLine(1000) >= 0 {
		t.Error("untimed lyrics advanced the karaoke clock")
	}
	if _, err := ParseAppleLyrics("<tt/>", "es"); !errors.Is(err, ErrNoLyrics) {
		t.Fatalf("empty document: %v", err)
	}
	if _, err := ParseAppleLyrics("<tt><body>", "es"); err == nil {
		t.Fatal("accepted truncated XML")
	}
}
