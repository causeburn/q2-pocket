package main

import (
	"context"
	"errors"
	"net"
	"net/url"
	"time"

	"q2-pocket/internal/pocketcasts"
	"q2-pocket/internal/q2spot"
)

// Without Wi-Fi, or with Pocket Casts out of reach (the user's, 2026-12-22: say how old what's shown
// is and try again by itself, not only "check the Wi-Fi"). A page with nothing to show says why, when
// the last sync worked, and is asked again every 2 s (live), so it fills in once the Q2 is back
// online; one with an older copy shows that, under a row saying how old it is. The Wi-Fi coming back
// (backOnline) syncs, updates the shows and lets the downloads go at once, and a sync that failed is
// tried again sooner than the next one's time (syncer.wait).

// retryAfter is how soon something that failed is asked for again by a page still open.
const retryAfter = 15 * time.Second

// trouble is why the account can't be asked, as a row's title.
func (a *app) trouble() string {
	if !a.online() {
		return "No Wi-Fi"
	}
	return "Can't Reach Pocket Casts"
}

// lastSynced is when the last sync worked, as a row says it; kept over restarts.
func (a *app) lastSynced() string {
	if at, _, _ := a.sy.status(); !at.IsZero() {
		return "Last synced " + ago(at)
	}
	return "Not synced yet"
}

// offlinePage is a level with nothing to show yet: why, and what still works meanwhile.
func (a *app) offlinePage(detail string) q2spot.Reply {
	return live([]q2spot.Row{info(a.trouble(), join(detail, "Trying again by itself")),
		list("downloaded", "", "Downloaded", "Episodes on the Q2 still play")}, "", true)
}

// staleRow is the first row of a level shown from an older copy, taken at at; signIn: the session is
// to be signed in again.
func (a *app) staleRow(at time.Time, signIn bool) q2spot.Row {
	title := a.trouble()
	if signIn {
		title = signInAgain
	}
	return info(title, "This list is from "+ago(at))
}

// failedLately is whether what failed within retryAfter: a page asked every 2 s doesn't ask for it yet.
func (a *app) failedLately(what string) bool {
	a.pending.Lock()
	defer a.pending.Unlock()
	return time.Since(a.failedAt[what]) < retryAfter
}

func (a *app) noteFailed(what string) {
	a.pending.Lock()
	defer a.pending.Unlock()
	if a.failedAt == nil || len(a.failedAt) > 100 {
		a.failedAt = map[string]time.Time{}
	}
	a.failedAt[what] = time.Now()
}

// why is an error from Pocket Casts as a toast says it.
func (a *app) why(err error) string {
	var ue *url.Error
	var ne net.Error
	switch {
	case errors.Is(err, pocketcasts.ErrSignIn):
		return signInAgain + " on the phone page"
	case !a.online():
		return "No Wi-Fi: connect the Q2, then try again"
	case errors.As(err, &ue), errors.As(err, &ne), errors.Is(err, context.DeadlineExceeded):
		return "Can't reach Pocket Casts: try again in a moment"
	}
	return say(err)
}

// watchOnline notes the Wi-Fi coming back; run asks every second.
func (a *app) watchOnline() {
	on := a.online()
	if on && !a.wasOnline {
		logf("online again")
		a.backOnline()
	}
	a.wasOnline = on
}

// backOnline does at once what waited for the Wi-Fi: the sync, the lists that failed, the downloads,
// and the shows due an update.
func (a *app) backOnline() {
	a.pending.Lock()
	a.failedAt = nil
	a.pending.Unlock()
	a.sy.retryLists()
	if a.pc.SignedIn() {
		a.sy.kick()
	}
	a.lib.DL.Wake()
	select {
	case a.feedsNow <- struct{}{}:
	default:
	}
}
