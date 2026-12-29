// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"strings"
	"testing"
)

func TestGuideText(t *testing.T) {
	for _, tc := range []struct {
		raw      string
		required []string
	}{
		{tutorialMarkdown, []string{"GT7 — PS4 to PC", "1. Locate Your PS4 Save", "8. Time to Race!", "Apollo Save Tool", "No FileZilla or FTP connection is required.", "DO NOT DELETE OR REPLACE download0.", "Always keep your original backups private and safe.", "New Platform. Same Career. Same Passion."}},
		{reverseTutorialMarkdown, []string{"GT7 — PC to PS4", "gt7offline", "PS4\\APOLLO", "PC to PS4", "Pending real-console validation"}},
		{designsMarkdown, []string{"Car Designs & Decals", "How to Find Your Saved Designs", "Why Are the Decals Missing?", "10,000 individual decals", "10–20 GB per player", "Complete visual restoration", "Same Garage. Same Passion. New Possibilities."}},
	} {
		doc := guideDoc(tc.raw)
		for _, v := range tc.required {
			if !strings.Contains(doc.Text, v) {
				t.Fatalf("missing guide text %q", v)
			}
		}
		n := utf16Units(doc.Text)
		for _, s := range doc.Spans {
			if s.Start < 0 || s.End > n || s.Start >= s.End {
				t.Fatal("invalid text style range")
			}
		}
	}
	d := guideDoc(tutorialMarkdown)
	found := false
	for _, s := range d.Spans {
		if s.Link == "https://github.com/bucanero/apollo-ps4/releases" {
			found = true
		}
	}
	if !found {
		t.Fatal("Apollo hyperlink was lost")
	}
}
