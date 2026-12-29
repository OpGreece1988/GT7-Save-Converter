// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func mockSFO(kind, title string, account byte) []byte {
	keys := []string{"TITLE_ID", "SAVEDATA_DIRECTORY", "ACCOUNT_ID", "SAVEDATA_BLOCKS"}
	vals := [][]byte{[]byte(title + "\x00"), []byte(kind + "\x00"), {account, 0, 0, 0, 0, 0, 0, 0}, {0x00, 0x10, 0, 0, 0, 0, 0, 0}}
	b := make([]byte, 20+16*len(keys))
	copy(b, []byte{0, 'P', 'S', 'F'})
	ko := len(b)
	for _, k := range keys {
		b = append(b, []byte(k+"\x00")...)
	}
	do := len(b)
	binary.LittleEndian.PutUint32(b[8:], uint32(ko))
	binary.LittleEndian.PutUint32(b[12:], uint32(do))
	binary.LittleEndian.PutUint32(b[16:], uint32(len(keys)))
	kOff, dOff := 0, 0
	for i, k := range keys {
		p := 20 + 16*i
		binary.LittleEndian.PutUint16(b[p:], uint16(kOff))
		binary.LittleEndian.PutUint32(b[p+4:], uint32(len(vals[i])))
		binary.LittleEndian.PutUint32(b[p+8:], uint32(len(vals[i])))
		binary.LittleEndian.PutUint32(b[p+12:], uint32(dOff))
		b = append(b, vals[i]...)
		kOff += len(k) + 1
		dOff += len(vals[i])
	}
	return b
}
func mockArchive(t *testing.T, dir, kind, title string, account byte, payload string, data []byte) string {
	t.Helper()
	p := filepath.Join(dir, kind+".zip")
	a := ps4Archive{kind: kind, files: map[string][]byte{"sce_sys/param.sfo": mockSFO(kind, title, account), "sce_sys/icon0.png": {1, 2, 3}, payload: data}}
	if e := writePS4Zip(p, a); e != nil {
		t.Fatal(e)
	}
	return p
}
func TestReverseMemoryAndNative(t *testing.T) {
	raw := syntheticOffline(42)
	src, e := offline(raw)
	if e != nil {
		t.Fatal(e)
	}
	tm := append(syntheticOnline(append(append([]string{}, essential...), "BATCHQUE", "BATCHQUE")), make([]byte, 1024)...)
	// Unit fixture has versions 1 vs 2; reject first, then test matching body versions.
	m := map[string]rec{}
	for _, r := range src {
		m[r.name] = r
	}
	if _, _, e = reverseMemory(tm, m); e == nil {
		t.Fatal("mismatched memory record version accepted")
	}
	for _, r := range src {
		r.body[5] = 1
		m[r.name] = r
	}
	got, ns, e := reverseMemory(tm, m)
	if e != nil {
		t.Fatal(e)
	}
	if len(ns) != len(essential) || len(got) != len(tm) {
		t.Fatal("wrong capacity or migration count")
	}
	records, count, e := online(got)
	if e != nil || count != len(essential)+2 {
		t.Fatal("record count or repeated entries changed")
	}
	for _, k := range essential {
		if !bytes.Equal(records[k].body, m[k].body) {
			t.Fatal("body not migrated")
		}
	}
	orig, _, _ := online(tm)
	if !bytes.Equal(orig["BATCHQUE"].body, records["BATCHQUE"].body) {
		t.Fatal("unmatched record modified")
	}
	target := append([]byte(nil), raw...)
	target[56+6] = 1
	n, e := nativeOffline(target, src)
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(n, raw) {
		t.Fatal("native source body mismatch")
	}
}
func TestReverseBackupsAndArchives(t *testing.T) {
	base := t.TempDir()
	pc := filepath.Join(base, "PC")
	sd := filepath.Join(pc, "_sd")
	tool := filepath.Join(base, "tool")
	out := filepath.Join(base, "out")
	ps := filepath.Join(base, "ps")
	for _, d := range []string{tool, out, ps} {
		if e := os.MkdirAll(d, 0700); e != nil {
			t.Fatal(e)
		}
	}
	raw := syntheticOffline(42)
	src, e := offline(raw)
	if e != nil {
		t.Fatal(e)
	}
	for _, r := range src {
		r.body[5] = 1
	}
	for p, b := range map[string][]byte{"gt7offline/gt7save.bin": raw, "sce_sdmemory/1/memory.dat": {0}, "DRFILEIV/DRFILEIV.dat": {3, 5, 7}, "LIVERYIV/LIVERYIV.dat": {1, 3, 5}, "LIVERYIV/0.dat": {5, 6, 7}} {
		if e = write(filepath.Join(sd, p), b); e != nil {
			t.Fatal(e)
		}
	}
	mem := append(syntheticOnline(essential), make([]byte, 512)...)
	paths := []string{mockArchive(t, ps, "sce_sdmemory", "CUSA24767", 7, "memory.dat", mem), mockArchive(t, ps, "DRFILEIV", "CUSA24767", 7, "DRFILEIV.dat", []byte{2}), mockArchive(t, ps, "LIVERYIV", "CUSA24767", 7, "LIVERYIV.dat", []byte{4}), mockArchive(t, ps, "gt7offline", "CUSA24767", 7, "gt7save.bin", raw)}
	r := request{Reverse: true, Paths: paths, Template: pc, Output: out}
	got, e := convertWithBackup(r, tool)
	if e != nil {
		t.Fatal(e)
	}
	for _, p := range paths {
		v, _ := os.ReadFile(p)
		b, _ := os.ReadFile(filepath.Join(got.Backup, "backup Original PS4", filepath.Base(p)))
		if !bytes.Equal(v, b) {
			t.Fatal("PS4 source backup differs")
		}
	}
	a, e := loadPS4Archive(filepath.Join(got.Output, "LIVERYIV.zip"))
	if e != nil || !bytes.Equal(a.files["0.dat"], []byte{5, 6, 7}) || !bytes.Equal(a.files["sce_sys/param.sfo"], mockSFO("LIVERYIV", "CUSA24767", 7)) {
		t.Fatal("external or PS4 metadata differs")
	}
	native, e := loadPS4Archive(filepath.Join(got.Output, "gt7offline.zip"))
	if e != nil || !bytes.Equal(native.files["gt7save.bin"], raw) {
		t.Fatal("native archive differs")
	}
	second := r
	second.Paths = paths[:3]
	o, e := convertWithBackup(second, tool)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(filepath.Join(o.Output, "gt7offline.zip")); !os.IsNotExist(e) {
		t.Fatal("three-only conversion unexpectedly created native save")
	}
	if got.Backup == o.Backup {
		t.Fatal("original backup overwritten")
	}
	wrong := filepath.Join(base, "wrong")
	os.Mkdir(wrong, 0700)
	bad := mockArchive(t, wrong, "LIVERYIV", "CUSA24769", 7, "LIVERYIV.dat", []byte{1})
	if _, e = reverseArchives([]string{paths[0], paths[1], bad}); e == nil {
		t.Fatal("mixed title accepted")
	}
}
