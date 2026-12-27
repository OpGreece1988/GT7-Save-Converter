// SPDX-License-Identifier: GPL-3.0-only
// GT7 career record format and merge approach documented by lowbit's
// GT7 Enhanced Edition, src/career.h and src/career.c (commit d8fa4dc).
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
	"unicode/utf16"
)

const maxBody = 16 * 1024 * 1024
const maxZipData = 256 * 1024 * 1024

var essential = []string{"GARAGE", "PROGRESS", "QUEST", "GAMECTX", "GMSTATS", "EVTRECIV", "STGDBK"}

type rec struct {
	name         string
	header, body []byte
	index, flag  uint32
}

func name(b []byte) (string, error) {
	n := bytes.IndexByte(b, 0)
	if n < 0 {
		n = len(b)
	}
	if n == 0 {
		return "", errors.New("empty record name")
	}
	for _, c := range b[:n] {
		if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_') {
			return "", errors.New("invalid record name")
		}
	}
	for _, c := range b[n:] {
		if c != 0 {
			return "", errors.New("nonzero record name padding")
		}
	}
	return string(b[:n]), nil
}
func u32(b []byte) uint32 { return binary.LittleEndian.Uint32(b) }
func version(b []byte) int {
	if len(b) < 6 {
		return -1
	}
	return int(binary.BigEndian.Uint16(b[4:6]))
}
func online(b []byte) (map[string]rec, int, error) {
	records := map[string]rec{}
	count := 0
	offset := 0
	ended := false
	for offset+4 <= len(b) {
		size := int(u32(b[offset:]))
		if size == 0 {
			ended = true
			break
		}
		if size < 6 || size >= maxBody || offset+12 > len(b) || size > len(b)-offset-12 {
			return nil, 0, fmt.Errorf("online record truncated or invalid at offset %d", offset)
		}
		n, e := name(b[offset+4 : offset+12])
		if e != nil {
			return nil, 0, e
		}
		if _, ok := records[n]; !ok {
			records[n] = rec{name: n, body: b[offset+12 : offset+12+size]}
		} else {
			for _, k := range essential {
				if n == k {
					return nil, 0, fmt.Errorf("duplicate essential record %s", n)
				}
			}
		}
		offset += 12 + size
		count++
		if count > 4096 {
			return nil, 0, errors.New("too many online records")
		}
	}
	if !ended {
		return nil, 0, errors.New("online save has no valid end marker")
	}
	for _, n := range essential {
		if _, ok := records[n]; !ok {
			return nil, 0, fmt.Errorf("source career missing %s", n)
		}
	}
	return records, count, nil
}
func offline(b []byte) ([]rec, error) {
	var records []rec
	seen := map[string]bool{}
	indexes := map[uint32]bool{}
	off := 0
	for off < len(b) {
		if len(b)-off < 56 {
			if bytes.Count(b[off:], []byte{0}) == len(b)-off {
				break
			}
			return nil, errors.New("incomplete offline header")
		}
		h := b[off : off+56]
		if bytes.Count(h, []byte{0}) == 56 {
			if bytes.Count(b[off:], []byte{0}) != len(b)-off {
				return nil, errors.New("nonzero trailing data")
			}
			break
		}
		n, e := name(h[24:56])
		if e != nil {
			return nil, e
		}
		size := int(u32(h[12:16]))
		i, f := u32(h), u32(h[8:12])
		if size >= maxBody || size > len(b)-off-56 || i > 255 || seen[n] || indexes[i] || f == 0xffffffff && size != 0 {
			return nil, fmt.Errorf("invalid offline record %s", n)
		}
		seen[n] = true
		indexes[i] = true
		records = append(records, rec{n, h, b[off+56 : off+56+size], i, f})
		off += 56 + size
		if len(records) > 128 {
			return nil, errors.New("too many template records")
		}
	}
	for _, n := range essential {
		if !seen[n] {
			return nil, fmt.Errorf("PC template missing %s", n)
		}
	}
	if len(records) != 38 && len(records) != 42 {
		return nil, fmt.Errorf("unsupported template layout (%d records); expected 38 or 42", len(records))
	}
	return records, nil
}

type report struct {
	OnlineRecords                                        int
	TemplateRecords                                      int
	SourceGarage                                         int
	Migrated, Kept, External, VersionWarnings, NotMapped []string
	SourceSHA256, OutputSHA256                           string
}

func merge(src map[string]rec, tgt []rec, n int) ([]byte, report, error) {
	var out bytes.Buffer
	rp := report{OnlineRecords: n, TemplateRecords: len(tgt), SourceGarage: -1}
	seen := map[string]bool{}
	for _, t := range tgt {
		body := t.body
		s, found := src[t.name]
		seen[t.name] = true
		if t.flag == 0xffffffff {
			rp.External = append(rp.External, t.name)
		} else if found {
			if len(body) < 6 || len(s.body) < 6 || !bytes.Equal(body[:4], s.body[:4]) {
				return nil, rp, fmt.Errorf("record magic mismatch: %s", t.name)
			}
			if version(s.body) > version(body) {
				return nil, rp, fmt.Errorf("PS4 record %s (version %d) is newer than PC template (%d). Use a compatible newer PC save.", t.name, version(s.body), version(body))
			}
			if version(s.body) != version(body) {
				rp.VersionWarnings = append(rp.VersionWarnings, fmt.Sprintf("%s: %d -> template %d", t.name, version(s.body), version(body)))
			}
			body = s.body
			rp.Migrated = append(rp.Migrated, t.name)
		} else {
			rp.Kept = append(rp.Kept, t.name)
		}
		h := append([]byte(nil), t.header...)
		binary.LittleEndian.PutUint32(h[12:16], uint32(len(body)))
		out.Write(h)
		out.Write(body)
	}
	for k := range src {
		if !seen[k] {
			rp.NotMapped = append(rp.NotMapped, k)
		}
	}
	sort.Strings(rp.NotMapped)
	check, e := offline(out.Bytes())
	if e != nil || len(check) != len(tgt) {
		return nil, rp, errors.New("converted record validation failed")
	}
	for j, r := range check {
		t := tgt[j]
		b := t.body
		if s, ok := src[r.name]; ok && r.flag != 0xffffffff {
			b = s.body
		}
		if r.name != t.name || r.flag != t.flag || r.index != t.index || !bytes.Equal(r.body, b) {
			return nil, rp, errors.New("converted record differs from intended data")
		}
	}
	g := src["GARAGE"].body
	if len(g) >= 98 && bytes.Equal(g[:6], []byte{0xd0, 6, 0xb5, 0xd7, 0, 4}) {
		cnt := int(binary.BigEndian.Uint16(g[96:98]))
		start := 98 + cnt*2
		if start <= len(g) && bytes.Count(g[start:], []byte{0xd0, 6, 0xb5, 0xd8, 0, 12}) == cnt {
			rp.SourceGarage = cnt
		}
	}
	return out.Bytes(), rp, nil
}

type input struct {
	memory []byte
	files  map[string]map[string][]byte
}

func readZips(paths []string) (input, error) {
	in := input{files: map[string]map[string][]byte{}}
	var total uint64
	if len(paths) != 3 {
		return in, errors.New("select exactly three Apollo ZIP files")
	}
	for _, p := range paths {
		z, e := zip.OpenReader(p)
		if e != nil {
			return in, e
		}
		kind := ""
		payload := map[string][]byte{}
		for _, f := range z.File {
			s := strings.ReplaceAll(f.Name, "\\", "/")
			parts := strings.Split(s, "/")
			if strings.HasPrefix(s, "/") || strings.Contains(s, ":") {
				z.Close()
				return in, errors.New("unsafe archive path")
			}
			for _, v := range parts {
				if v == ".." || v == "." {
					z.Close()
					return in, errors.New("unsafe archive path")
				}
			}
			if f.FileInfo().IsDir() {
				continue
			}
			if !f.Mode().IsRegular() {
				z.Close()
				return in, errors.New("unsupported archive entry type")
			}
			for i, v := range parts {
				if v != "DRFILEIV" && v != "LIVERYIV" && v != "sce_sdmemory" {
					continue
				}
				if i+1 >= len(parts) {
					break
				}
				if kind != "" && kind != v {
					z.Close()
					return in, errors.New("ZIP contains more than one save container")
				}
				kind = v
				tail := parts[i+1:]
				if tail[0] == "sce_sys" {
					break
				} // Never import PS4 ownership metadata or keystone
				if len(tail) != 1 || tail[0] == "" {
					z.Close()
					return in, fmt.Errorf("unexpected payload path: %s", s)
				}
				if f.UncompressedSize64 > 64*1024*1024 || total+f.UncompressedSize64 > maxZipData {
					z.Close()
					return in, errors.New("archive payload too large")
				}
				total += f.UncompressedSize64
				k := tail[0]
				// Only known GT7 payload names can become output files. This
				// also avoids Windows device names, ADS, and path aliases.
				valid := k == v+".dat" && v != "sce_sdmemory" || v == "sce_sdmemory" && k == "memory.dat"
				if v != "sce_sdmemory" && strings.HasSuffix(k, ".dat") {
					stem := strings.TrimSuffix(k, ".dat")
					numeric := len(stem) > 0
					for _, c := range stem {
						if c < '0' || c > '9' {
							numeric = false
						}
					}
					valid = valid || numeric
				}
				if !valid {
					z.Close()
					return in, fmt.Errorf("unexpected GT7 data filename: %s", k)
				}
				if _, ok := payload[k]; ok {
					z.Close()
					return in, errors.New("duplicate ZIP payload file")
				}
				rr, e := f.Open()
				if e != nil {
					z.Close()
					return in, e
				}
				b, e := io.ReadAll(io.LimitReader(rr, int64(f.UncompressedSize64)+1))
				rr.Close()
				if e != nil || uint64(len(b)) != f.UncompressedSize64 {
					z.Close()
					return in, errors.New("ZIP integrity check failed")
				}
				payload[k] = b
				break
			}
		}
		z.Close()
		if kind == "" {
			return in, fmt.Errorf("not a recognized Apollo GT7 export: %s", filepath.Base(p))
		}
		if _, ok := in.files[kind]; ok {
			return in, fmt.Errorf("duplicate container %s", kind)
		}
		in.files[kind] = payload
	}
	for _, k := range []string{"DRFILEIV", "LIVERYIV", "sce_sdmemory"} {
		if _, ok := in.files[k]; !ok {
			return in, fmt.Errorf("missing %s ZIP", k)
		}
	}
	in.memory = in.files["sce_sdmemory"]["memory.dat"]
	if len(in.memory) == 0 {
		return in, errors.New("memory.dat missing or empty")
	}
	for _, k := range []string{"DRFILEIV", "LIVERYIV"} {
		if len(in.files[k][k+".dat"]) == 0 {
			return in, fmt.Errorf("%s.dat missing", k)
		}
	}
	return in, nil
}
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(src, p)
		if e != nil {
			return e
		}
		target := filepath.Join(dst, rel)
		if d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("symlink not supported in template: %s", p)
		}
		if d.IsDir() {
			return os.MkdirAll(target, 0700)
		}
		if !d.Type().IsRegular() {
			return errors.New("non-regular template file")
		}
		data, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		return os.WriteFile(target, data, 0600)
	})
}
func isDir(p string) bool { s, e := os.Stat(p); return e == nil && s.IsDir() }
func write(p string, b []byte) error {
	if e := os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		return e
	}
	return os.WriteFile(p, b, 0600)
}
func convert(paths []string, template, output string) (string, report, error) {
	var rp report
	in, e := readZips(paths)
	if e != nil {
		return "", rp, e
	}
	sd := template
	if isDir(filepath.Join(template, "_sd")) {
		sd = filepath.Join(template, "_sd")
	}
	for _, d := range []string{"gt7offline", "DRFILEIV", "LIVERYIV", "sce_sdmemory"} {
		if !isDir(filepath.Join(sd, d)) {
			return "", rp, fmt.Errorf("template needs _sd/%s", d)
		}
	}
	// Output must never reside inside the existing save directory.
	a, _ := filepath.Abs(filepath.Dir(sd))
	b, _ := filepath.Abs(output)
	rel, e := filepath.Rel(a, b)
	if e == nil && (rel == "." || rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))) {
		return "", rp, errors.New("choose output outside the existing PC save folder")
	}
	raw, e := os.ReadFile(filepath.Join(sd, "gt7offline", "gt7save.bin"))
	if e != nil {
		return "", rp, e
	}
	o, n, e := online(in.memory)
	if e != nil {
		return "", rp, e
	}
	t, e := offline(raw)
	if e != nil {
		return "", rp, e
	}
	merged, rp, e := merge(o, t, n)
	if e != nil {
		return "", rp, e
	}
	rp.SourceSHA256 = fmt.Sprintf("%x", sha256.Sum256(in.memory))
	rp.OutputSHA256 = fmt.Sprintf("%x", sha256.Sum256(merged))
	var memoryPaths []string
	e = filepath.WalkDir(filepath.Join(sd, "sce_sdmemory"), func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Type()&os.ModeSymlink != 0 {
			return errors.New("symlink in template")
		}
		if !d.IsDir() && d.Name() == "memory.dat" {
			memoryPaths = append(memoryPaths, p)
		}
		return nil
	})
	if e != nil {
		return "", rp, e
	}
	if len(memoryPaths) != 1 {
		return "", rp, errors.New("expected exactly one memory.dat in PC template")
	}
	mrel, e := filepath.Rel(sd, memoryPaths[0])
	if e != nil {
		return "", rp, e
	}
	if !isDir(output) {
		return "", rp, errors.New("select an existing output directory")
	}
	root, e := os.MkdirTemp(output, "GT7-Converted-")
	if e != nil {
		return "", rp, e
	}
	success := false
	defer func() {
		if !success {
			os.RemoveAll(root)
		}
	}()
	dest := filepath.Join(root, "_sd")
	for _, d := range []string{"gt7offline", "sce_sdmemory"} {
		if e = copyTree(filepath.Join(sd, d), filepath.Join(dest, d)); e != nil {
			return "", rp, e
		}
	}
	for _, d := range []string{"DRFILEIV", "LIVERYIV"} {
		meta := filepath.Join(sd, d, "sce_sys")
		if !isDir(meta) {
			return "", rp, fmt.Errorf("PC template has no %s/sce_sys", d)
		}
		if e = copyTree(meta, filepath.Join(dest, d, "sce_sys")); e != nil {
			return "", rp, e
		}
		for n, b := range in.files[d] {
			if e = write(filepath.Join(dest, d, n), b); e != nil {
				return "", rp, e
			}
		}
	}
	if e = write(filepath.Join(dest, "gt7offline", "gt7save.bin"), merged); e != nil {
		return "", rp, e
	}
	if e = write(filepath.Join(dest, mrel), in.memory); e != nil {
		return "", rp, e
	}
	if e = os.MkdirAll(filepath.Join(dest, "local-data"), 0700); e != nil {
		return "", rp, e
	}
	rb, _ := json.MarshalIndent(rp, "", "  ")
	info := "GT7 PS4 to RyGT career conversion\nOriginal saves untouched. No network used.\nTest in a copy of your PC save. Replace the entire _sd directory, not individual files. Keep download0.\nCustom liveries/decals may be missing; original APP_DATA is not migrated. Earlier record versions are copied as-is, not upgraded. Game compatibility must be confirmed.\n"
	if e = write(filepath.Join(root, "Conversion-Report.txt"), append([]byte(info), rb...)); e != nil {
		return "", rp, e
	}
	success = true
	return root, rp, nil
}
func powershell(script string) (string, error) {
	u := utf16.Encode([]rune(script))
	b := make([]byte, len(u)*2)
	for i, v := range u {
		binary.LittleEndian.PutUint16(b[i*2:], v)
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-STA", "-EncodedCommand", base64.StdEncoding.EncodeToString(b))
	raw, e := cmd.Output()
	return strings.TrimSpace(string(raw)), e
}
func picker(kind string) ([]string, error) {
	common := "[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false); Add-Type -AssemblyName System.Windows.Forms; [System.Windows.Forms.Application]::EnableVisualStyles(); "
	var script string
	switch kind {
	case "zip":
		script = common + "$d=New-Object Windows.Forms.OpenFileDialog; $d.Title='Select the THREE Apollo ZIP files'; $d.Filter='ZIP files (*.zip)|*.zip'; $d.Multiselect=$true; if ($d.ShowDialog() -eq 'OK') { ConvertTo-Json -Compress -InputObject @($d.FileNames) }"
	case "template":
		script = common + "$d=New-Object Windows.Forms.FolderBrowserDialog; $d.Description='Select your existing CUSA24769 save folder (or _sd)'; $d.ShowNewFolderButton=$false; if ($d.ShowDialog() -eq 'OK') { ConvertTo-Json -Compress -InputObject @($d.SelectedPath) }"
	default:
		script = common + "$d=New-Object Windows.Forms.FolderBrowserDialog; $d.Description='Select a folder for the NEW converted save (not the existing save)'; if ($d.ShowDialog() -eq 'OK') { ConvertTo-Json -Compress -InputObject @($d.SelectedPath) }"
	}
	s, e := powershell(script)
	if e != nil {
		return nil, e
	}
	if s == "" {
		return nil, errors.New("cancelled")
	}
	var p []string
	e = json.Unmarshal([]byte(s), &p)
	return p, e
}
func dialog(message string) {
	if runtime.GOOS != "windows" {
		return
	}
	quoted := strings.ReplaceAll(message, "'", "''")
	_, _ = powershell("Add-Type -AssemblyName System.Windows.Forms; [void][System.Windows.Forms.MessageBox]::Show('" + quoted + "','GT7 Save Converter')")
}
func run() error {
	var pc, output string
	flag.StringVar(&pc, "template", "", "PC CUSA24769 save directory (or _sd)")
	flag.StringVar(&output, "output", "", "existing destination directory")
	flag.Parse()
	paths := flag.Args()
	interactive := len(os.Args) == 1 && runtime.GOOS == "windows"
	if interactive {
		fmt.Println("GT7 Save Converter v0.1.0 | Choose 3 Apollo ZIPs, PC save, then output folder.")
		var e error
		paths, e = picker("zip")
		if e != nil {
			return e
		}
		v, e := picker("template")
		if e != nil || len(v) != 1 {
			return errors.New("PC template selection cancelled or failed")
		}
		pc = v[0]
		v, e = picker("output")
		if e != nil || len(v) != 1 {
			return errors.New("output selection cancelled or failed")
		}
		output = v[0]
	}
	if len(paths) != 3 || pc == "" || output == "" {
		return errors.New("usage: GT7-Save-Converter -template <PC-save-folder> -output <output-folder> <DRFILEIV.zip> <LIVERYIV.zip> <sce_sdmemory.zip>")
	}
	root, r, e := convert(paths, pc, output)
	if e != nil {
		return e
	}
	msg := fmt.Sprintf("Conversion complete.\n%d records migrated. Garage: ", len(r.Migrated))
	if r.SourceGarage >= 0 {
		msg += fmt.Sprint(r.SourceGarage)
	} else {
		msg += "unknown version"
	}
	msg += "\nNew output: " + root + "\nOriginal files untouched. Read Conversion-Report.txt and test in a copy."
	fmt.Println(msg)
	if interactive {
		dialog(msg)
		_ = exec.Command("explorer.exe", root).Start()
	}
	return nil
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, "Conversion stopped:", e)
		if len(os.Args) == 1 {
			dialog("Conversion stopped: " + e.Error())
			time.Sleep(time.Second)
		}
		os.Exit(1)
	}
}
