// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

func run() error {
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	if len(os.Args) == 1 && runtime.GOOS == "windows" {
		return runNativeWindow(exe)
	}
	var r request
	var manifest, folder string
	flag.StringVar(&r.Template, "template", "", "PC CUSA save directory (or _sd)")
	flag.StringVar(&r.Output, "output", "", "existing destination directory")
	flag.StringVar(&folder, "apollo-folder", "", "folder containing the three decrypted Apollo ZIPs")
	flag.StringVar(&manifest, "request", "", "internal wizard request JSON")
	flag.BoolVar(&r.Reverse, "reverse", false, "experimental PC to PS4 conversion")
	flag.Parse()
	r.Paths = flag.Args()
	if folder != "" {
		if len(r.Paths) != 0 || manifest != "" {
			return fmt.Errorf("Use either -apollo-folder or individual ZIP paths, not both.")
		}
		if r.Reverse {
			r.Paths, e = reverseFolder(folder)
		} else {
			r.Paths, e = apolloFolder(folder)
		}
		if e != nil {
			return e
		}
	}
	if manifest != "" {
		b, e := os.ReadFile(manifest)
		if e != nil {
			return e
		}
		if e = json.Unmarshal(b, &r); e != nil {
			return e
		}
	}
	result, e := convertWithBackup(r, filepath.Dir(exe))
	if e != nil {
		return e
	}
	if manifest != "" {
		return json.NewEncoder(os.Stdout).Encode(result)
	}
	fmt.Printf("Conversion complete. %d records migrated.\nNew output: %s\nVerified backups: %s\nOriginal saves untouched.\n", result.Migrated, result.Output, result.Backup)
	return nil
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, "Conversion stopped:", e)
		if len(os.Args) == 1 && runtime.GOOS == "windows" {
			showStartupError(e.Error())
		}
		os.Exit(1)
	}
}
