// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestApolloFolderValidation(t *testing.T) {
	dir := t.TempDir()
	if _, e := apolloFolder(dir); e == nil || !strings.Contains(e.Error(), "found 0") {
		t.Fatal("empty folder accepted")
	}
	fixtureZip(t, filepath.Join(dir, "Driver.ZIP"), "DRFILEIV/DRFILEIV.dat", []byte("driver"))
	fixtureZip(t, filepath.Join(dir, "Livery.zip"), "LIVERYIV/LIVERYIV.dat", []byte("livery"))
	if _, e := apolloFolder(dir); e == nil || !strings.Contains(e.Error(), "found 2") {
		t.Fatal("two ZIP files accepted")
	}
	memory := filepath.Join(dir, "Career.zip")
	fixtureZip(t, memory, "sce_sdmemory/memory.dat", syntheticOnline(essential))
	if e := os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("not a ZIP"), 0600); e != nil {
		t.Fatal(e)
	}
	if paths, e := apolloFolder(dir); e != nil || len(paths) != 3 {
		t.Fatalf("valid folder refused: %v", e)
	}
	if e := os.WriteFile(filepath.Join(dir, "extra.zip"), []byte("bad"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := apolloFolder(dir); e == nil || !strings.Contains(e.Error(), "found 4") {
		t.Fatal("four ZIP files accepted")
	}
	if e := os.Remove(filepath.Join(dir, "extra.zip")); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(memory, []byte("bad ZIP"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := apolloFolder(dir); e == nil {
		t.Fatal("invalid ZIP accepted")
	}
	fixtureZip(t, memory, "DRFILEIV/DRFILEIV.dat", []byte("duplicate driver"))
	if _, e := apolloFolder(dir); e == nil {
		t.Fatal("duplicate container accepted")
	}
}
func TestCommunityLogo(t *testing.T) {
	b, w, h, e := logoPixels()
	if e != nil || w != 250 || h != 126 || len(b) != w*h*4 {
		t.Fatalf("logo invalid: %v", e)
	}
}
