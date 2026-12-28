// SPDX-License-Identifier: GPL-3.0-only
//go:build !windows

package main

import "errors"

func runNativeWindow(exe string) error {
	return errors.New("The graphical interface is available on Windows. Use the command line on this platform.")
}
func showStartupError(message string) {}
