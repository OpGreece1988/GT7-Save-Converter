// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Choose a single folder rather than individual ZIP files. The existing
// readZips validator still checks the exact three decrypted containers.
func apolloFolder(folder string) ([]string, error) {
	dir, e := canonical(folder)
	if e != nil {
		return nil, e
	}
	entries, e := os.ReadDir(dir)
	if e != nil {
		return nil, e
	}
	paths := []string{}
	for _, d := range entries {
		if d.IsDir() || !strings.EqualFold(filepath.Ext(d.Name()), ".zip") {
			continue
		}
		if !d.Type().IsRegular() {
			return nil, fmt.Errorf("ZIP is not a regular file: %s", d.Name())
		}
		paths = append(paths, filepath.Join(dir, d.Name()))
	}
	if len(paths) != 3 {
		return nil, fmt.Errorf("Expected exactly three Apollo ZIP files, found %d.\n\nChoose a folder containing only the decrypted DRFILEIV, LIVERYIV and sce_sdmemory ZIPs.", len(paths))
	}
	if _, e = readZips(paths); e != nil {
		return nil, e
	}
	return paths, nil
}
