// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"image/png"
)

//go:embed community-logo.png
var communityLogo []byte

// The embedded community logo is composited onto the approved sidebar color.
// Convert PNG to the native top-down BGRX pixels used by Windows GDI.
func logoPixels() ([]byte, int, int, error) {
	img, e := png.Decode(bytes.NewReader(communityLogo))
	if e != nil {
		return nil, 0, 0, e
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w != 250 || h != 126 {
		return nil, 0, 0, fmt.Errorf("Unexpected logo dimensions")
	}
	data := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, bl, _ := img.At(x+b.Min.X, y+b.Min.Y).RGBA()
			o := (y*w + x) * 4
			data[o] = byte(bl >> 8)
			data[o+1] = byte(g >> 8)
			data[o+2] = byte(r >> 8)
		}
	}
	return data, w, h, nil
}
