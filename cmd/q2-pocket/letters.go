package main

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"q2-pocket/internal/library"
	"q2-pocket/internal/q2"
	"q2-pocket/internal/q2spot"
)

// A to Z on the Podcasts list (the user's, 2026-12-22, with 227 shows): the list's first row opens the
// letters its shows start with, each opening its own shows. The list itself still has every show. The
// firmware's own sections (its caps' "sections") are eight at most, so the letters are rows.

// lettersFrom is how many shows a list has before A to Z is offered.
const lettersFrom = 20

// otherLetter is the section of the shows starting with no letter from A to Z.
const otherLetter = "0-9 & Other"

// letterOf is a show's section: its title's first letter as the list sorts it ("The " left out),
// accents and opening punctuation aside.
func letterOf(title string) string {
	t := strings.TrimLeftFunc(library.SortTitle(title), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	r, n := utf8.DecodeRuneInString(t)
	if n == 0 {
		return otherLetter
	}
	if f := fold(string(r)); f[0] >= 'a' && f[0] <= 'z' {
		return strings.ToUpper(f[:1])
	}
	return otherLetter
}

// letters is A to Z: the letters with shows, then the rest.
func (a *app) letters() q2spot.Reply {
	count := map[string]int{}
	for _, t := range a.lib.Titles() {
		count[letterOf(t)]++
	}
	var rows []q2spot.Row
	for c := 'A'; c <= 'Z'; c++ {
		if n := count[string(c)]; n > 0 {
			rows = append(rows, list("letter", string(c), string(c), plural(n, "show")))
		}
	}
	if n := count[otherLetter]; n > 0 {
		rows = append(rows, list("letter", otherLetter, otherLetter, plural(n, "show")))
	}
	if len(rows) == 0 {
		rows = append(rows, info("No shows yet", "Search, or add from your phone"))
	}
	return q2spot.Reply{Rows: rows}
}

// letter is one section's shows.
func (a *app) letter(l string, off int) q2spot.Reply {
	rows, busy := showRows(a.lib.ShowsWhere(func(title string) bool { return letterOf(title) == l }))
	if len(rows) == 0 {
		return q2spot.Reply{Rows: []q2spot.Row{info("No shows here", "Press Return")}}
	}
	return showPage(rows, off, busy)
}

// showPage is a page of a list of shows, q2spot.MaxRows a reply (shows says why it is paged so).
func showPage(rows []q2spot.Row, off int, busy bool) q2spot.Reply {
	off = min(off, len(rows))
	end := min(off+q2spot.MaxRows, len(rows))
	next := ""
	if end < len(rows) {
		next = strconv.Itoa(end)
	}
	if off == 0 && next == "" {
		return live(rows, "", busy)
	}
	r := q2spot.Reply{Rows: rows[off:end], Cursor: next}
	if next != "" && q2.HasCap("pages") {
		r.Message = "pages"
	}
	return r
}
