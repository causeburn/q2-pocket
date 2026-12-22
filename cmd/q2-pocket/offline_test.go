package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"q2-pocket/internal/clean"
	"q2-pocket/internal/feed"
	"q2-pocket/internal/library"
	"q2-pocket/internal/pocketcasts"
)

// Without Wi-Fi each page says so, and when the last sync worked, and is asked again by itself; the
// Wi-Fi back, it syncs at once.
func TestOffline(t *testing.T) {
	var online atomic.Bool
	a, _, _ := startSignedWith(t, online.Load)
	for _, op := range []string{"upnext", "new", "files"} {
		r := spot(t, a, op)
		if r.message != "refresh" || r.rows[0][2] != "No Wi-Fi" || !strings.Contains(r.rows[0][3], "Trying again by itself") {
			t.Errorf("%s: %+v", op, r)
		}
		findRow(t, r, "Downloaded")
	}
	if r := spot(t, a, "dlist", "trending"); r.message != "refresh" || r.rows[0][2] != "No Wi-Fi" {
		t.Errorf("Discover: %+v", r)
	}
	if r := spot(t, a, "search", "night"); r.message != "refresh" || r.rows[0][2] != "No Wi-Fi" {
		t.Errorf("search: %+v", r)
	}
	if row := findRow(t, spot(t, a, "menu"), "Sync Now"); row[3] != "No Wi-Fi · Not synced yet · Syncs once it's back" {
		t.Errorf("%v", row)
	}
	online.Store(true) // nothing pressed
	for start := time.Now(); ; time.Sleep(50 * time.Millisecond) {
		if at, _, busy := a.sy.status(); !at.IsZero() && !busy {
			break
		}
		if time.Since(start) > 10*time.Second {
			t.Fatal("no sync once back online")
		}
	}
	if r := spot(t, a, "upnext"); r.rows[0][2] != "Download All" && r.rows[0][2] != "Episode 2" {
		t.Errorf("Up Next: %+v", r)
	}

	// offline again: what was synced shows, and says how old it is, after a restart of the state too
	online.Store(false)
	if r := spot(t, a, "upnext"); r.rows[0][2] != "No Wi-Fi" || r.rows[0][3] != "This list is from just now" || len(r.rows) < 3 {
		t.Errorf("Up Next: %+v", r)
	}
	a.sy.mu.Lock()
	a.sy.st.At = time.Now().Add(-10*time.Minute - time.Second).Unix()
	a.sy.mu.Unlock()
	a.sy.save()
	if at, _, _ := newSyncer(a).status(); ago(at) != "10 min ago" {
		t.Errorf("after a restart: synced %v", at)
	}
}

// Pocket Casts out of reach with the Wi-Fi up: said so, tried again soon, no more than once in
// retryAfter by an open page; a refused session says to sign in and isn't retried sooner.
func TestOutOfReach(t *testing.T) {
	a, _, _ := startByHand(t)
	a.sy.once(context.Background())
	var asked atomic.Int32
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer down.Close()
	pocketcasts.Base = down.URL
	a.sy.once(context.Background())
	if row := findRow(t, spot(t, a, "menu"), "Sync Now"); row[3] != "Can't Reach Pocket Casts · Last synced just now · Trying again soon" {
		t.Errorf("%v", row)
	}
	for i, want := range []time.Duration{30 * time.Second, time.Minute, 2 * time.Minute, 2 * time.Minute} {
		a.sy.mu.Lock()
		a.sy.soon = false
		a.sy.mu.Unlock()
		if got := a.sy.wait(); got != want {
			t.Errorf("wait after %d failures: %v", i+1, got)
		}
		a.sy.once(context.Background())
	}
	asked.Store(0)
	for i := 0; i < 5; i++ {
		spot(t, a, "history")
		time.Sleep(60 * time.Millisecond)
	}
	if r := spot(t, a, "history"); r.rows[0][2] != "Can't Reach Pocket Casts" || r.message != "refresh" || asked.Load() != 1 {
		t.Errorf("asked %d times: %+v", asked.Load(), r)
	}
	a.sy.fail(pocketcasts.ErrSignIn)
	if a.sy.wait() != syncEvery {
		t.Error("a refused session tried again sooner")
	}
	if r := spot(t, a, "upnext"); r.rows[0][2] != signInAgain || len(r.rows) < 3 { // the older copy still there
		t.Errorf("%+v", r)
	}
}

func TestLetterOf(t *testing.T) {
	for title, want := range map[string]string{"The Daily": "D", "acquired": "A", "Écoute": "E", "“Quoted”": "Q",
		"99% Invisible": otherLetter, "Кино": otherLetter, "": otherLetter, "...": otherLetter, "The": "T"} {
		if got := letterOf(title); got != want {
			t.Errorf("%q: %q, want %q", title, got, want)
		}
	}
}

// A to Z with the user's 227 shows: every show is in one letter, and still in the whole list; one
// letter with more than a page of shows goes on.
func TestLetters(t *testing.T) {
	a, _ := startApp(t)
	var outs []feed.Outline
	for i := 0; i < 227; i++ {
		title := fmt.Sprintf("%c show %d", 'A'+i%26, i)
		if i >= 150 {
			title = fmt.Sprintf("The Best %d", i)
		}
		if i%50 == 0 {
			title = fmt.Sprintf("%d questions", i)
		}
		outs = append(outs, feed.Outline{Title: title, URL: fmt.Sprintf("http://127.0.0.1:1/%d", i)})
	}
	if n := a.lib.Import(outs); n != 227 {
		t.Fatal(n)
	}
	all := func(op string, args ...string) map[string]bool {
		seen, cur := map[string]bool{}, ""
		for {
			with := args
			if cur != "" {
				with = append(append([]string{}, args...), cur)
			}
			r := spot(t, a, op, with...)
			for _, row := range r.rows {
				if row[1] == "show" {
					if seen[row[4]] {
						t.Fatalf("%s twice", row[2])
					}
					seen[row[4]] = true
				}
			}
			if cur = r.cursor; cur == "" {
				return seen
			}
			if r.message != "pages" {
				t.Fatalf("%q", r.message)
			}
		}
	}
	if r := spot(t, a, "shows"); r.rows[0][1] != "letters" {
		t.Errorf("%v", r.rows[0])
	}
	if n := len(all("shows")); n != 227 {
		t.Errorf("%d in the whole list", n)
	}
	in := map[string]bool{}
	for _, row := range spot(t, a, "letters").rows {
		shows := all(row[1], row[4])
		if row[3] != plural(len(shows), "show") {
			t.Errorf("%s: %s, %d there", row[2], row[3], len(shows))
		}
		for k := range shows {
			in[k] = true
		}
	}
	if len(in) != 227 {
		t.Errorf("%d in the letters", len(in))
	}
	if n := len(all("letter", "B")); n < 51 {
		t.Errorf("B: %d", n)
	}
}

// A show's Ad Removal goes Default, Always On, Always Off and round, wins over the settings, stays
// over a restart, and Always Off keeps the show's episodes out of Ads Not Removed and its Remove Ads
// Again for All.
func TestShowAds(t *testing.T) {
	a, card, _ := startByHand(t)
	for start := time.Now(); ; time.Sleep(20 * time.Millisecond) {
		a.sy.once(context.Background())
		if eps, _ := a.lib.Downloaded(); len(eps) == 2 {
			break
		}
		if time.Since(start) > 15*time.Second {
			t.Fatal("not downloaded")
		}
	}
	si, _ := a.lib.ByPC(podA)
	left := func(s clean.Settings) string { return strings.Join(adsFor(a.lib.Ads(si.Key), s).Left(), ",") }
	none, every := clean.Settings{YouTubeKey: "k"}, clean.Settings{Ads: true, Sponsors: true, SelfPromo: true, Copy: true}
	findRow(t, spot(t, a, "opts", si.Key), "Ad Removal: Default")
	if left(none) != "ads,sponsor reads,self-promotion" || left(every) != "" {
		t.Error("Default doesn't follow the settings")
	}
	spot(t, a, "showads", si.Key)
	findRow(t, spot(t, a, "opts", si.Key), "Ad Removal: Always On")
	if left(none) != "" || adsFor(library.AdsOn, none).YouTubeKey != "k" {
		t.Error("Always On doesn't win")
	}
	for _, e := range a.onCard().eps { // as with the switches off
		clean.Forget(a.opts.dir, e.Key, e.EID)
	}
	cardChanged()
	if not, _ := a.notRemovedEps(); len(not) != 2 {
		t.Fatalf("%d not removed", len(not))
	}
	spot(t, a, "showads", si.Key)
	findRow(t, spot(t, a, "opts", si.Key), "Ad Removal: Always Off")
	if left(every) != "ads,sponsor reads,self-promotion" {
		t.Error("Always Off doesn't win")
	}
	if row := findRow(t, spot(t, a, "adfree"), "Ads Not Removed: None"); !strings.Contains(row[3], "Always Off") {
		t.Errorf("%v", row)
	}
	if n := a.redoAll(); n != 0 {
		t.Errorf("%d asked for again", n)
	}
	b, _ := os.ReadFile(card + "/.pocket/subscriptions.opml")
	if outs, _ := feed.ParseOPML(strings.NewReader(string(b))); len(outs) != 1 || outs[0].Ads != library.AdsOff {
		t.Errorf("saved: %s", b)
	}
	spot(t, a, "showads", si.Key)
	findRow(t, spot(t, a, "opts", si.Key), "Ad Removal: Default")
	if not, _ := a.notRemovedEps(); len(not) != 2 {
		t.Errorf("back on Default: %d not removed", len(not))
	}
}

// The cleaner itself takes the show's choice: an episode of a show Always Off is downloaded with the
// settings all on, and left whole.
func TestShowAdsDownload(t *testing.T) {
	a, _, _ := startByHand(t)
	a.sy.once(context.Background())
	si, _ := a.lib.ByPC(podA)
	if err := a.lib.SetAds(si.Key, library.AdsOff); err != nil {
		t.Fatal(err)
	}
	ep, err := a.lib.PCEpisode(podA, epA3) // not in Up Next: checked only now
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.lib.DL.Queue(ep.Key, ep.EID); err != nil {
		t.Fatal(err)
	}
	for start := time.Now(); ; time.Sleep(20 * time.Millisecond) {
		if r := clean.Load(a.opts.dir, ep.Key, ep.EID); r != nil {
			if len(r.Left) != 3 || len(r.Cuts) != 0 {
				t.Errorf("%+v", r)
			}
			break
		}
		if time.Since(start) > 15*time.Second {
			t.Fatal("not downloaded")
		}
	}
}
