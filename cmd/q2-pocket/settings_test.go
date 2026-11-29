package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Up Next keeps its first upNextFirst episodes downloaded unless chosen otherwise; a config saved
// before that, which holds the old default (all of it), takes the new one once, and a later choice
// of all of it stays.
func TestUpNextDefault(t *testing.T) {
	dir := t.TempDir()
	if s := loadSettings(dir); s.UpNext != upNextFirst || s.Version != settingsVersion {
		t.Fatalf("new config: %+v", s)
	}
	old := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(old, []byte(`{"web_key":"ABCDEFGHJKMN","pin":"123456","download_up_next":-1,"remove_ads":true}`), 0o644)
	s := loadSettings(filepath.Dir(old))
	if s.UpNext != upNextFirst || s.Version != settingsVersion {
		t.Fatalf("old config: %+v", s)
	}
	var saved settings
	b, _ := os.ReadFile(old)
	json.Unmarshal(b, &saved)
	if saved.UpNext != upNextFirst || saved.Version != settingsVersion {
		t.Fatalf("not saved: %s", b)
	}
	s.UpNext = -1
	saveSettings(filepath.Dir(old), s)
	if s := loadSettings(filepath.Dir(old)); s.UpNext != -1 {
		t.Fatalf("all of it, chosen: %+v", s)
	}
}

// The ad removals aren't in the config (the user's, 2026-11-29: every one on at each start, Allow Ads
// This Time only until Pocket stops; TestAllowAdsThisTime): an older config's, even off, are passed
// over and dropped as it is saved again, and each start has every one on. The sync is one-way unless
// chosen.
func TestRemovalsNotSaved(t *testing.T) {
	if s := loadSettings(t.TempDir()); s.TwoWay {
		t.Fatalf("new config: %+v", s)
	}
	if r := allRemovals(); !r.all() || r.Allowed {
		t.Fatalf("a start's removals: %+v", r)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	os.WriteFile(path, []byte(`{"web_key":"ABCDEFGHJKMN","pin":"123456","settings_version":2,`+
		`"remove_ads":false,"remove_sponsor_reads":false,"remove_self_promotion":false,"compare_copies":false,"download_up_next":-1}`), 0o644)
	s := loadSettings(dir)
	if s.UpNext != -1 || s.Version != settingsVersion {
		t.Fatalf("version 2 config: %+v", s)
	}
	var saved map[string]any
	b, _ := os.ReadFile(path)
	if json.Unmarshal(b, &saved) != nil || saved["download_up_next"] != -1.0 {
		t.Fatalf("not saved: %s", b)
	}
	for _, k := range []string{"remove_ads", "remove_sponsor_reads", "remove_self_promotion", "compare_copies"} {
		if _, ok := saved[k]; ok {
			t.Errorf("%s still saved: %s", k, b)
		}
	}
}

// The phone page's search: every word, in the title or the show, case and accents aside.
func TestMatchName(t *testing.T) {
	for _, c := range []struct {
		q, title, show string
		want           bool
	}{
		{"lex", "#504 – Russia-Ukraine War", "Lex Fridman Podcast", true},
		{"LEX ukraine", "#504 – Russia-Ukraine War", "Lex Fridman Podcast", true},
		{"lex huberman", "#504 – Russia-Ukraine War", "Lex Fridman Podcast", false},
		{"", "anything", "", true},
		{"zelenskyy", "Zélenskyy and Putin", "Show", true},
		{"#504 – russia", "#504 - Russia-Ukraine War", "Lex", true},
	} {
		if got := matchName(c.q, c.title, c.show); got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}
}
