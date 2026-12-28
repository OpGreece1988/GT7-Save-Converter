// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func fixtureZip(t *testing.T, path, entry string, body []byte) {
	t.Helper()
	f, e := os.Create(path)
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	w, e := z.Create(entry)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.Write(body); e != nil {
		t.Fatal(e)
	}
	if e = z.Close(); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
}
func TestAutomaticBackups(t *testing.T) {
	base := t.TempDir()
	pc := filepath.Join(base, "CUSA24769")
	sd := filepath.Join(pc, "_sd")
	tool := filepath.Join(base, "tool")
	out := filepath.Join(base, "output")
	for _, d := range []string{tool, out} {
		if e := os.MkdirAll(d, 0700); e != nil {
			t.Fatal(e)
		}
	}
	files := map[string][]byte{
		"_sd/gt7offline/gt7save.bin":               syntheticOffline(42),
		"_sd/sce_sdmemory/1/memory.dat":            []byte("old career"),
		"_sd/DRFILEIV/sce_sys/param.bin":           []byte("driver metadata"),
		"_sd/LIVERYIV/sce_sys/param.bin":           []byte("livery metadata"),
		"download0/APP_DATA/livery/style/test.dat": []byte("original style"),
	}
	for name, data := range files {
		if e := write(filepath.Join(pc, name), data); e != nil {
			t.Fatal(e)
		}
	}
	paths := []string{filepath.Join(base, "DRFILEIV.zip"), filepath.Join(base, "LIVERYIV.zip"), filepath.Join(base, "sce_sdmemory.zip")}
	fixtureZip(t, paths[0], "DRFILEIV/DRFILEIV.dat", []byte("driver"))
	fixtureZip(t, paths[1], "LIVERYIV/LIVERYIV.dat", []byte("livery"))
	fixtureZip(t, paths[2], "sce_sdmemory/memory.dat", syntheticOnline(essential))
	r := request{Paths: paths, Template: sd, Output: out}
	first, e := convertWithBackup(r, tool)
	if e != nil {
		t.Fatal(e)
	}
	second, e := convertWithBackup(r, tool)
	if e != nil {
		t.Fatal(e)
	}
	if first.Backup == second.Backup || first.Output == second.Output {
		t.Fatal("overwritten run")
	}
	for name, want := range files {
		for _, root := range []string{pc, filepath.Join(first.Backup, "RyGT Original backup"), filepath.Join(second.Backup, "RyGT Original backup")} {
			got, e := os.ReadFile(filepath.Join(root, name))
			if e != nil || !bytes.Equal(got, want) {
				t.Fatalf("missing or changed %s: %v", name, e)
			}
		}
	}
	for _, p := range paths {
		a, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		b, e := os.ReadFile(filepath.Join(first.Backup, "backup Original PS4", filepath.Base(p)))
		if e != nil || !bytes.Equal(a, b) {
			t.Fatal("PS4 backup differs")
		}
	}
	if _, e = os.Stat(filepath.Join(first.Output, "_sd", "gt7offline", "gt7save.bin")); e != nil {
		t.Fatal(e)
	}
	r.Output = sd
	if _, e = convertWithBackup(r, tool); e == nil {
		t.Fatal("output inside source accepted")
	}
	r.Output = out
	if _, e = convertWithBackup(r, pc); e == nil {
		t.Fatal("backup inside original source accepted")
	}
}
