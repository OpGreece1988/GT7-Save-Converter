// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type request struct {
	Reverse  bool     `json:"reverse,omitempty"`
	Paths    []string `json:"paths"`
	Template string   `json:"template"`
	Output   string   `json:"output"`
}
type outcome struct {
	Output   string `json:"output"`
	Backup   string `json:"backup"`
	Migrated int    `json:"migrated"`
}

func canonical(p string) (string, error) {
	a, e := filepath.Abs(p)
	if e != nil {
		return "", e
	}
	return filepath.EvalSymlinks(a)
}
func within(parent, child string) bool {
	rel, e := filepath.Rel(parent, child)
	return e == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))
}
func pcRoot(template string) (root, sd string, err error) {
	p, e := canonical(template)
	if e != nil {
		return "", "", e
	}
	if isDir(filepath.Join(p, "_sd")) {
		root = p
		sd = filepath.Join(p, "_sd")
	} else if strings.EqualFold(filepath.Base(p), "_sd") {
		root = filepath.Dir(p)
		sd = p
	} else {
		return "", "", errors.New("Select your PC CUSA... save folder or its _sd folder.")
	}
	for _, d := range []string{"gt7offline", "DRFILEIV", "LIVERYIV", "sce_sdmemory"} {
		if !isDir(filepath.Join(sd, d)) {
			return "", "", fmt.Errorf("PC save is missing _sd/%s", d)
		}
	}
	return root, sd, nil
}
func copyVerified(src, dst string) error {
	info, e := os.Lstat(src)
	if e != nil {
		return e
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("Not a regular file: %s", src)
	}
	f, e := os.Open(src)
	if e != nil {
		return e
	}
	defer f.Close()
	if e = os.MkdirAll(filepath.Dir(dst), 0700); e != nil {
		return e
	}
	g, e := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	h := sha256.New()
	n, e := io.Copy(io.MultiWriter(g, h), f)
	ce := g.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	after, e := os.Stat(src)
	if e != nil {
		return e
	}
	if n != info.Size() || after.Size() != info.Size() || !after.ModTime().Equal(info.ModTime()) {
		return fmt.Errorf("Source changed during backup; close GT7 and retry: %s", src)
	}
	verify, e := os.Open(dst)
	if e != nil {
		return e
	}
	defer verify.Close()
	hash := sha256.New()
	if _, e = io.Copy(hash, verify); e != nil {
		return e
	}
	if !bytes.Equal(h.Sum(nil), hash.Sum(nil)) {
		return fmt.Errorf("Backup verification failed: %s", src)
	}
	return nil
}
func backupTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("Links are not supported in backups: %s", p)
		}
		rel, e := filepath.Rel(src, p)
		if e != nil {
			return e
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0700)
		}
		return copyVerified(p, target)
	})
}
func convertWithBackup(r request, toolDir string) (outcome, error) {
	var result outcome
	if (len(r.Paths) != 3 && !(r.Reverse && len(r.Paths) == 4)) || r.Template == "" || r.Output == "" {
		return result, errors.New("Choose all three Apollo ZIP files, the PC save, and the output folder.")
	}
	root, _, e := pcRoot(r.Template)
	if e != nil {
		return result, e
	}
	output, e := canonical(r.Output)
	if e != nil || !isDir(output) {
		return result, errors.New("Choose an existing output folder.")
	}
	if within(root, output) {
		return result, errors.New("Choose output outside the original PC save.")
	}
	tool, e := canonical(toolDir)
	if e != nil {
		return result, e
	}
	backupBase := filepath.Join(tool, "backup")
	if within(root, backupBase) {
		return result, errors.New("Move the converter outside your original PC save before running it.")
	}
	if st, e := os.Lstat(backupBase); e == nil && (!st.IsDir() || st.Mode()&os.ModeSymlink != 0) {
		return result, errors.New("The backup path must be a normal folder.")
	}
	paths := []string{}
	seen := map[string]bool{}
	for _, p := range r.Paths {
		path, e := canonical(p)
		if e != nil {
			return result, e
		}
		n := strings.ToLower(filepath.Base(path))
		if seen[n] {
			return result, errors.New("Choose three distinct ZIP filenames.")
		}
		seen[n] = true
		paths = append(paths, path)
	}
	// Validate the Apollo exports before taking a potentially large PC backup.
	if r.Reverse {
		if _, e = reverseArchives(paths); e != nil {
			return result, e
		}
	} else if _, e = readZips(paths); e != nil {
		return result, e
	}
	if e = os.MkdirAll(backupBase, 0700); e != nil {
		return result, fmt.Errorf("Cannot create backup beside the tool: %w", e)
	}
	session, e := os.MkdirTemp(backupBase, time.Now().Format("2006-01-02_15-04-05")+"-")
	if e != nil {
		return result, e
	}
	complete := false
	defer func() {
		if !complete {
			_ = os.RemoveAll(session)
		}
	}()
	ps := filepath.Join(session, "backup Original PS4")
	pc := filepath.Join(session, "PC Original backup")
	copied := []string{}
	for _, p := range paths {
		dest := filepath.Join(ps, filepath.Base(p))
		if e = copyVerified(p, dest); e != nil {
			return result, e
		}
		copied = append(copied, dest)
	}
	if e = backupTree(root, pc); e != nil {
		return result, e
	}
	complete = true
	result.Backup = session
	// Convert from the verified backups, never the active source.
	var out string
	var rp report
	if r.Reverse {
		out, rp, e = convertReverse(copied, pc, output)
	} else {
		out, rp, e = convert(copied, pc, output)
	}
	if e != nil {
		return result, fmt.Errorf("%w\nBackups preserved at: %s", e, session)
	}
	result.Output = out
	result.Migrated = len(rp.Migrated)
	return result, nil
}
