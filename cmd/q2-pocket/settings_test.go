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

// The ad removals are on unless turned off, and saved as chosen (the user's, 2026-12-22). A config from
// before that, when they were locked on, has each one on, whatever it holds. The sync is one-way
// unless chosen.
func TestRemovalsSaved(t *testing.T) {
	if s := loadSettings(t.TempDir()); s.TwoWay || !s.allRemovals() {
		t.Fatalf("new config: %+v", s)
	}
	for _, old := range []string{
		`{"web_key":"ABCDEFGHJKMN","pin":"123456","settings_version":2,"remove_ads":false,"remove_sponsor_reads":false,"compare_copies":false,"download_up_next":-1}`,
		`{"web_key":"ABCDEFGHJKMN","pin":"123456","settings_version":3,"download_up_next":-1}`, // v1.20.3's: none held
	} {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "config.json"), []byte(old), 0o644)
		s := loadSettings(dir)
		if s.UpNext != -1 || s.Version != settingsVersion || !s.allRemovals() {
			t.Fatalf("%s: %+v", old, s)
		}
		s.Ads, s.SelfPromo = false, false
		if err := saveSettings(dir, s); err != nil {
			t.Fatal(err)
		}
		if s := loadSettings(dir); s.Ads || !s.Sponsors || s.SelfPromo || !s.Copy {
			t.Fatalf("chosen: %+v", s)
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
