// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var ps4Kinds = []string{"sce_sdmemory", "DRFILEIV", "LIVERYIV"}

type ps4Archive struct {
	kind    string
	files   map[string][]byte
	title   string
	account []byte
}

func sfoField(b []byte, key string) ([]byte, error) {
	if len(b) < 20 || !bytes.Equal(b[:4], []byte{0, 'P', 'S', 'F'}) {
		return nil, errors.New("invalid PS4 param.sfo")
	}
	ko, do, n := int(u32(b[8:])), int(u32(b[12:])), int(u32(b[16:]))
	if n > 256 || ko < 20 || do < ko || do > len(b) || 20+n*16 > ko {
		return nil, errors.New("invalid PS4 SFO directory")
	}
	for i := 0; i < n; i++ {
		p := 20 + i*16
		k := ko + int(binary.LittleEndian.Uint16(b[p:]))
		size := int(u32(b[p+4:]))
		o := do + int(u32(b[p+12:]))
		if k < ko || k >= do || o < do || o > len(b) || size < 0 || size > len(b)-o {
			return nil, errors.New("invalid PS4 SFO field")
		}
		end := bytes.IndexByte(b[k:do], 0)
		if end < 0 {
			return nil, errors.New("invalid PS4 SFO key")
		}
		if string(b[k:k+end]) == key {
			return b[o : o+size], nil
		}
	}
	return nil, fmt.Errorf("missing PS4 SFO field %s", key)
}

func loadPS4Archive(p string) (ps4Archive, error) {
	a := ps4Archive{files: map[string][]byte{}}
	z, e := zip.OpenReader(p)
	if e != nil {
		return a, e
	}
	defer z.Close()
	var total uint64
	seen := map[string]bool{}
	for _, f := range z.File {
		n := strings.TrimSuffix(f.Name, "/")
		parts := strings.Split(n, "/")
		if len(parts) == 0 || n == "" || strings.ContainsAny(n, "\\:") || len(parts) > 3 {
			return a, errors.New("unsafe Apollo archive path")
		}
		for _, q := range parts {
			if q == "" || q == "." || q == ".." || strings.HasSuffix(q, ".") || strings.HasSuffix(q, " ") {
				return a, errors.New("unsafe Apollo archive path")
			}
		}
		kind := parts[0]
		if kind != "sce_sdmemory" && kind != "DRFILEIV" && kind != "LIVERYIV" && kind != "gt7offline" {
			return a, fmt.Errorf("unexpected Apollo container %s", kind)
		}
		if a.kind != "" && a.kind != kind {
			return a, errors.New("mixed Apollo save containers")
		}
		a.kind = kind
		if f.FileInfo().IsDir() {
			continue
		}
		if !f.Mode().IsRegular() || len(parts) < 2 || len(parts) == 3 && parts[1] != "sce_sys" {
			return a, errors.New("unexpected Apollo file")
		}
		tail := strings.Join(parts[1:], "/")
		fold := strings.ToLower(tail)
		if seen[fold] {
			return a, errors.New("duplicate Apollo archive entry")
		}
		seen[fold] = true
		if f.UncompressedSize64 > 64*1024*1024 || total+f.UncompressedSize64 > maxZipData {
			return a, errors.New("Apollo archive too large")
		}
		total += f.UncompressedSize64
		rr, e := f.Open()
		if e != nil {
			return a, e
		}
		data, e := io.ReadAll(io.LimitReader(rr, int64(f.UncompressedSize64)+1))
		rr.Close()
		if e != nil || uint64(len(data)) != f.UncompressedSize64 {
			return a, errors.New("Apollo ZIP integrity check failed")
		}
		a.files[tail] = data
	}
	sfo := a.files["sce_sys/param.sfo"]
	title, e := sfoField(sfo, "TITLE_ID")
	if e != nil {
		return a, e
	}
	a.title = string(bytes.TrimRight(title, "\x00"))
	if a.title != "CUSA24765" && a.title != "CUSA24767" && a.title != "CUSA24769" && a.title != "CUSA24771" {
		return a, fmt.Errorf("unsupported PS4 Title ID %s", a.title)
	}
	dir, e := sfoField(sfo, "SAVEDATA_DIRECTORY")
	if e != nil {
		return a, e
	}
	if string(bytes.TrimRight(dir, "\x00")) != a.kind {
		return a, errors.New("PS4 SFO save directory does not match ZIP")
	}
	a.account, e = sfoField(sfo, "ACCOUNT_ID")
	if e != nil || len(a.account) != 8 {
		return a, errors.New("missing or invalid PS4 account metadata")
	}
	if blocks, e := sfoField(sfo, "SAVEDATA_BLOCKS"); e != nil || len(blocks) != 8 || binary.LittleEndian.Uint64(blocks) == 0 {
		return a, errors.New("invalid PS4 save block metadata")
	}
	required := a.kind + ".dat"
	if a.kind == "sce_sdmemory" {
		required = "memory.dat"
	} else if a.kind == "gt7offline" {
		required = "gt7save.bin"
	}
	if len(a.files[required]) == 0 {
		return a, fmt.Errorf("missing %s", required)
	}
	return a, nil
}

func reverseArchives(paths []string) (map[string]ps4Archive, error) {
	if len(paths) != 3 && len(paths) != 4 {
		return nil, errors.New("Choose the three required Apollo ZIPs, plus optional gt7offline ZIP for native offline career.")
	}
	m := map[string]ps4Archive{}
	var first ps4Archive
	for _, p := range paths {
		a, e := loadPS4Archive(p)
		if e != nil {
			return nil, e
		}
		if _, ok := m[a.kind]; ok {
			return nil, fmt.Errorf("duplicate %s", a.kind)
		}
		if len(m) == 0 {
			first = a
		} else if a.title != first.title || !bytes.Equal(a.account, first.account) {
			return nil, errors.New("Apollo exports must match the same PS4 title and account")
		}
		m[a.kind] = a
	}
	for _, k := range ps4Kinds {
		if _, ok := m[k]; !ok {
			return nil, fmt.Errorf("missing %s ZIP", k)
		}
	}
	return m, nil
}

func reverseFolder(folder string) ([]string, error) {
	dir, e := canonical(folder)
	if e != nil {
		return nil, e
	}
	entries, e := os.ReadDir(dir)
	if e != nil {
		return nil, e
	}
	var paths []string
	for _, d := range entries {
		if !d.IsDir() && strings.EqualFold(filepath.Ext(d.Name()), ".zip") {
			if !d.Type().IsRegular() {
				return nil, errors.New("ZIP must be a regular file")
			}
			paths = append(paths, filepath.Join(dir, d.Name()))
		}
	}
	_, e = reverseArchives(paths)
	return paths, e
}

func reverseMemory(template []byte, src map[string]rec) ([]byte, []string, error) {
	// Preserve original fixed-capacity size and order, including repeated
	// telemetry and all unmatched native records. Never append an unknown name.
	if _, _, e := online(template); e != nil {
		return nil, nil, e
	}
	var buf bytes.Buffer
	off := 0
	migrated := []string{}
	seen := map[string]bool{}
	for off+4 <= len(template) {
		size := int(u32(template[off:]))
		if size == 0 {
			if bytes.Count(template[off:], []byte{0}) != len(template)-off {
				return nil, nil, errors.New("unexpected nonzero memory.dat padding")
			}
			break
		}
		if size < 6 || size >= maxBody || size > len(template)-off-12 {
			return nil, nil, errors.New("invalid PS4 memory record")
		}
		h := append([]byte(nil), template[off:off+12]...)
		n, e := name(h[4:])
		if e != nil {
			return nil, nil, e
		}
		body := template[off+12 : off+12+size]
		if s, ok := src[n]; ok && s.flag != 0xffffffff {
			if len(s.body) < 6 || !bytes.Equal(body[:4], s.body[:4]) || version(body) != version(s.body) {
				return nil, nil, fmt.Errorf("Incompatible record %s. Use matching PC and PS4 versions.", n)
			}
			body = s.body
			if !seen[n] {
				migrated = append(migrated, n)
				seen[n] = true
			}
		}
		binary.LittleEndian.PutUint32(h, uint32(len(body)))
		buf.Write(h)
		buf.Write(body)
		off += 12 + size
	}
	for _, n := range essential {
		if !seen[n] {
			return nil, nil, fmt.Errorf("Could not migrate essential record %s", n)
		}
	}
	if buf.Len()+4 > len(template) {
		return nil, nil, errors.New("converted data exceeds the PS4 memory.dat capacity")
	}
	out := make([]byte, len(template))
	copy(out, buf.Bytes())
	got, _, e := online(out)
	if e != nil {
		return nil, nil, e
	}
	for _, n := range migrated {
		if !bytes.Equal(got[n].body, src[n].body) {
			return nil, nil, errors.New("reverse memory verification failed")
		}
	}
	return out, migrated, nil
}

func nativeOffline(template []byte, source []rec) ([]byte, error) {
	tgt, e := offline(template)
	if e != nil {
		return nil, e
	}
	if len(tgt) != len(source) {
		return nil, errors.New("native PS4 and PC offline record counts differ; match game versions")
	}
	src := map[string]rec{}
	for _, r := range source {
		src[r.name] = r
	}
	var buf bytes.Buffer
	for _, r := range tgt {
		s, ok := src[r.name]
		if !ok || s.index != r.index || s.flag != r.flag {
			return nil, fmt.Errorf("native offline layout differs at %s", r.name)
		}
		b := r.body
		if r.flag != 0xffffffff {
			if len(b) < 6 || len(s.body) < 6 || !bytes.Equal(b[:6], s.body[:6]) {
				return nil, fmt.Errorf("native offline record version mismatch: %s", r.name)
			}
			b = s.body
		}
		h := append([]byte(nil), r.header...)
		binary.LittleEndian.PutUint32(h[12:], uint32(len(b)))
		buf.Write(h)
		buf.Write(b)
	}
	out := buf.Bytes()
	test, e := offline(out)
	if e != nil {
		return nil, e
	}
	for _, r := range test {
		if !bytes.Equal(r.body, src[r.name].body) {
			return nil, errors.New("native offline record verification failed")
		}
	}
	return out, nil
}

func externalPayload(sd, kind string, a ps4Archive) error {
	dir := filepath.Join(sd, kind)
	entries, e := os.ReadDir(dir)
	if e != nil {
		return e
	}
	for n := range a.files {
		if !strings.HasPrefix(n, "sce_sys/") {
			delete(a.files, n)
		}
	}
	var total int64
	for _, d := range entries {
		n := d.Name()
		if n == "sce_sys" && d.IsDir() {
			continue
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("unexpected %s entry %s", kind, n)
		}
		stem := strings.TrimSuffix(n, ".dat")
		valid := n == kind+".dat"
		if !valid && strings.HasSuffix(n, ".dat") && stem != "" {
			valid = true
			for _, r := range stem {
				if r < '0' || r > '9' {
					valid = false
				}
			}
		}
		if !valid {
			return fmt.Errorf("unexpected %s data filename", kind)
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		if info.Size() > 64*1024*1024 || total+info.Size() > maxZipData {
			return errors.New("external payload too large")
		}
		total += info.Size()
		data, e := os.ReadFile(filepath.Join(dir, n))
		if e != nil {
			return e
		}
		a.files[n] = data
	}
	if len(a.files[kind+".dat"]) == 0 {
		return fmt.Errorf("PC save missing %s.dat", kind)
	}
	return nil
}

func writePS4Zip(path string, a ps4Archive) error {
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	defer f.Close()
	z := zip.NewWriter(f)
	if _, e = z.Create(a.kind + "/"); e != nil {
		return e
	}
	if _, e = z.Create(a.kind + "/sce_sys/"); e != nil {
		return e
	}
	keys := make([]string, 0, len(a.files))
	for k := range a.files {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		w, e := z.Create(a.kind + "/" + k)
		if e != nil {
			return e
		}
		if _, e = w.Write(a.files[k]); e != nil {
			return e
		}
	}
	if e = z.Close(); e != nil {
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	check, e := loadPS4Archive(path)
	if e != nil {
		return e
	}
	if len(check.files) != len(a.files) {
		return errors.New("output archive member verification failed")
	}
	for k, v := range a.files {
		if !bytes.Equal(v, check.files[k]) {
			return fmt.Errorf("output ZIP differs at %s", k)
		}
	}
	return nil
}

func convertReverse(paths []string, pc, output string) (string, report, error) {
	rp := report{SourceGarage: -1}
	a, e := reverseArchives(paths)
	if e != nil {
		return "", rp, e
	}
	_, sd, e := pcRoot(pc)
	if e != nil {
		return "", rp, e
	}
	raw, e := os.ReadFile(filepath.Join(sd, "gt7offline", "gt7save.bin"))
	if e != nil {
		return "", rp, e
	}
	source, e := offline(raw)
	if e != nil {
		return "", rp, e
	}
	src := map[string]rec{}
	for _, r := range source {
		src[r.name] = r
	}
	rp.SourceSHA256 = fmt.Sprintf("%x", sha256.Sum256(raw))
	rp.TemplateRecords = len(source)
	_, rp.OnlineRecords, _ = online(a["sce_sdmemory"].files["memory.dat"])
	g := src["GARAGE"].body
	if len(g) >= 98 && bytes.Equal(g[:6], []byte{0xd0, 6, 0xb5, 0xd7, 0, 4}) {
		cnt := int(binary.BigEndian.Uint16(g[96:98]))
		start := 98 + cnt*2
		if start <= len(g) && bytes.Count(g[start:], []byte{0xd0, 6, 0xb5, 0xd8, 0, 12}) == cnt {
			rp.SourceGarage = cnt
		}
	}
	native, hasNative := a["gt7offline"]
	if hasNative {
		merged, err := nativeOffline(native.files["gt7save.bin"], source)
		if err != nil {
			return "", rp, err
		}
		native.files["gt7save.bin"] = merged
	}
	mem, n, cacheErr := reverseMemory(a["sce_sdmemory"].files["memory.dat"], src)
	if cacheErr != nil {
		if !hasNative {
			return "", rp, cacheErr
		}
		// The actual offline career has passed the native layout check. Do
		// not rewrite a stale/incomplete online cache using guesses.
		rp.VersionWarnings = append(rp.VersionWarnings, "Original PS4 memory.dat cache preserved; native offline career migrated: "+cacheErr.Error())
	} else {
		a["sce_sdmemory"].files["memory.dat"] = mem
		rp.Migrated = n
	}
	if hasNative {
		rp.Migrated = nil
		for _, r := range source {
			if r.flag != 0xffffffff {
				rp.Migrated = append(rp.Migrated, r.name)
			}
		}
	}
	for _, k := range []string{"DRFILEIV", "LIVERYIV"} {
		if e = externalPayload(sd, k, a[k]); e != nil {
			return "", rp, e
		}
	}
	primary := a["sce_sdmemory"].files["memory.dat"]
	if hasNative {
		primary = native.files["gt7save.bin"]
	}
	rp.OutputSHA256 = fmt.Sprintf("%x", sha256.Sum256(primary))
	root, e := os.MkdirTemp(output, "PS4-Converted-GT7-")
	if e != nil {
		return "", rp, e
	}
	done := false
	defer func() {
		if !done {
			os.RemoveAll(root)
		}
	}()
	for _, k := range ps4Kinds {
		if e = writePS4Zip(filepath.Join(root, k+".zip"), a[k]); e != nil {
			return "", rp, e
		}
	}
	msg := "EXPERIMENTAL PC to PS4. Three Apollo archives structurally verified. Actual PS4 import/load not verified.\n"
	if hasNative {
		if e = writePS4Zip(filepath.Join(root, "gt7offline.zip"), native); e != nil {
			return "", rp, e
		}
		msg += "Native gt7offline archive included. Same-version console test required.\n"
		if cacheErr != nil {
			msg += "The original memory.dat cache was retained rather than rewriting incompatible data. See the report.\n"
		}
	} else {
		msg += "IMPORTANT: The three ZIPs alone update the online career cache and external containers, NOT the native offline patch career. Export gt7offline from your matching PS4 first and reconvert before installing on a patched offline game.\n"
	}
	msg += "Keep original saves safe. PS4 metadata retained from destination; complete liveries and decals not supported.\n"
	b, _ := json.MarshalIndent(rp, "", "  ")
	if e = write(filepath.Join(root, "Conversion-Report.txt"), append([]byte(msg), b...)); e != nil {
		return "", rp, e
	}
	done = true
	return root, rp, nil
}
