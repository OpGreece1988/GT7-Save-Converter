// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

const guideCloseID = 201
const wmNotify = 0x004e
const wmColorEdit = 0x0133
const emSetCharFormat = 0x0444
const emSetBgColor = 0x0443
const emSetEventMask = 0x0445
const emSetSel = 0x00b1
const emScrollCaret = 0x00b7
const enLink = 0x070b

type charFormat struct {
	Size, Mask, Effects uint32
	Height, Offset      int32
	Color               uint32
	Charset, Pitch      byte
	Face                [32]uint16
}
type linkNotification struct {
	From, Id       uintptr
	Code           uint32
	_              uint32 // NMHDR is padded to 24 bytes on Windows x64.
	Message        uint32
	WParam, LParam uintptr
	Min, Max       int32
}
type guideWindow struct {
	hwnd, header, edit uintptr
	subtitle, foot     uintptr
	accent             uintptr
	doc                guideDocument
}

var activeGuide *guideWindow
var guideRegistered bool
var richEditModule uintptr
var guideCallback = syscall.NewCallback(guideProc)

func makeGuideControl(parent uintptr, class, title string, style uintptr, x, y, w, h int, id int, f uintptr) (uintptr, error) {
	hnd, _, e := pCreate.Call(0, uintptr(unsafe.Pointer(ptr(class))), uintptr(unsafe.Pointer(ptr(title))), wsChild|wsVisible|style, uintptr(x), uintptr(y), uintptr(w), uintptr(h), parent, uintptr(id), state.instance, 0)
	if hnd == 0 {
		return 0, fmt.Errorf("could not create guide control: %v", e)
	}
	if f != 0 {
		pSend.Call(hnd, wmFont, f, 1)
	}
	return hnd, nil
}
func guideProc(hwnd uintptr, m uint32, w, l uintptr) uintptr {
	g := activeGuide
	s := state
	if g != nil && s != nil {
		switch m {
		case wmClose:
			proc(user32, "DestroyWindow").Call(hwnd)
			return 0
		case wmDestroy:
			if activeGuide != nil && activeGuide.hwnd == hwnd {
				activeGuide = nil
			}
			return 0
		case wmColorStatic, wmColorEdit:
			if l == g.edit {
				pColor.Call(w, white)
				pBkColor.Call(w, card)
				return s.cardBrush
			}
			color := muted
			if l == g.header {
				color = g.accent
			}
			pColor.Call(w, color)
			pBkColor.Call(w, dark)
			return s.rootBrush
		case wmCommand:
			if int(w&0xffff) == guideCloseID {
				proc(user32, "DestroyWindow").Call(hwnd)
				return 0
			}
		case wmNotify:
			if l != 0 {
				n := (*linkNotification)(unsafe.Pointer(l))
				if n.Code == enLink && n.From == g.edit && n.Message == 0x0202 {
					for _, span := range g.doc.Spans {
						if span.Link != "" && int(n.Min) < span.End && int(n.Max) > span.Start {
							// Only the precise, user-supplied link embedded with the tutorial.
							if span.Link == "https://github.com/bucanero/apollo-ps4/releases" {
								openURL(hwnd, span.Link)
							}
							return 1
						}
					}
				}
			}
		case wmDraw:
			if l != 0 {
				d := (*drawItem)(unsafe.Pointer(l))
				if d.CtlType == 5 {
					f := s.smallFont
					c := muted
					if d.Hwnd == g.header {
						f = s.bigFont
						c = g.accent
					} else if d.Hwnd == g.subtitle {
						f = s.normalFont
					}
					drawStaticLabel(d, f, statusColor{dark, c})
					return 1
				}
				if d.CtlID == guideCloseID {
					br, _, _ := pBrush.Call(rgb(50, 68, 91))
					pFill.Call(d.DC, uintptr(unsafe.Pointer(&d.Rect)), br)
					proc(gdi32, "DeleteObject").Call(br)
					pColor.Call(d.DC, white)
					proc(gdi32, "SetBkMode").Call(d.DC, 1)
					old, _, _ := proc(gdi32, "SelectObject").Call(d.DC, s.smallBold)
					pDraw.Call(d.DC, uintptr(unsafe.Pointer(ptr("CLOSE"))), ^uintptr(0), uintptr(unsafe.Pointer(&d.Rect)), 0x0001|0x0004|0x0020|0x0800)
					if old != 0 {
						proc(gdi32, "SelectObject").Call(d.DC, old)
					}
					return 1
				}
			}
		}
	}
	r, _, _ := pDef.Call(hwnd, uintptr(m), w, l)
	return r
}
func selectFormat(edit uintptr, start, end int, color uintptr, bold bool, height int32, link bool) {
	pSend.Call(edit, emSetSel, uintptr(start), uintptr(end))
	// CFM_COLOR | CFM_SIZE | CFM_BOLD | CFM_LINK
	cf := charFormat{Size: uint32(unsafe.Sizeof(charFormat{})), Mask: 0x40000000 | 0x80000000 | 0x00000001 | 0x00000020, Height: height, Color: uint32(color)}
	if bold {
		cf.Effects |= 1
	}
	if link {
		cf.Effects |= 0x20
	}
	pSend.Call(edit, emSetCharFormat, 1, uintptr(unsafe.Pointer(&cf)))
	runtime.KeepAlive(cf)
}
func styleGuide(g *guideWindow) {
	// First paint every character with the default body style, then apply
	// precisely counted UTF-16 ranges for headings, emphasis and links.
	pSend.Call(g.edit, 0x000b, 0, 0) // WM_SETREDRAW
	pSend.Call(g.edit, emSetBgColor, 0, card)
	selectFormat(g.edit, 0, -1, white, false, 220, false)
	for _, span := range g.doc.Spans {
		color := white
		height := int32(220)
		switch span.Kind {
		case "heading":
			color = g.accent
			height = 290
		case "subheading":
			color = g.accent
			height = 245
		case "warning":
			color = rgb(255, 195, 82)
		case "caution":
			color = rgb(250, 193, 96)
		case "good":
			color = rgb(74, 222, 128)
		case "divider":
			color = rgb(82, 103, 130)
			height = 180
		case "link":
			color = rgb(156, 194, 255)
		}
		selectFormat(g.edit, span.Start, span.End, color, span.Bold, height, span.Link != "")
	}
	pSend.Call(g.edit, emSetEventMask, 0, 0x04000000) // ENM_LINK
	pSend.Call(g.edit, emSetSel, 0, 0)
	pSend.Call(g.edit, emScrollCaret, 0, 0)
	pSend.Call(g.edit, 0x000b, 1, 0)
	proc(user32, "InvalidateRect").Call(g.edit, 0, 1)
}
func showGuide(s *windowState, tutorial bool) error {
	if activeGuide != nil && activeGuide.hwnd != 0 {
		proc(user32, "DestroyWindow").Call(activeGuide.hwnd)
	}
	class := ptr("GT7SaveConverterGuideWindow")
	if !guideRegistered {
		cursor, _, _ := proc(user32, "LoadCursorW").Call(0, 32512)
		wc := wndClass{Size: uint32(unsafe.Sizeof(wndClass{})), Style: 3, WndProc: guideCallback, Instance: s.instance, Cursor: cursor, Background: s.rootBrush, Class: class}
		atom, _, e := proc(user32, "RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc)))
		runtime.KeepAlive(wc)
		if atom == 0 {
			return fmt.Errorf("Could not initialize guide window: %v", e)
		}
		guideRegistered = true
	}
	raw := designsMarkdown
	title := "GT7 Save Converter - Car Designs & Decals"
	header := "CAR DESIGNS — IMPORTANT INFORMATION"
	subtitle := "GT7 Save Converter - Additional Information"
	accent := rgb(147, 197, 253)
	if tutorial {
		raw = tutorialMarkdown
		if s.mode == 2 {
			raw = reverseTutorialMarkdown
		}
		title = "GT7 Save Converter - Tutorial"
		header = "PRESS BEFORE START"
		subtitle = "Complete step-by-step user guide"
		accent = rgb(244, 190, 92)
	}
	g := &guideWindow{accent: accent, doc: guideDoc(raw)}
	activeGuide = g
	style := uintptr(0x00C80000 | 0x02000000)
	// Match the preview while leaving the guide independent of the main window.
	r := rect{0, 0, 844, 690}
	proc(user32, "AdjustWindowRectEx").Call(uintptr(unsafe.Pointer(&r)), style, 0, 0)
	w, h := int(r.Right-r.Left), int(r.Bottom-r.Top)
	sw, _, _ := proc(user32, "GetSystemMetrics").Call(0)
	sh, _, _ := proc(user32, "GetSystemMetrics").Call(1)
	x, y := (int(sw)-w)/2, (int(sh)-h)/2
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	hwnd, _, e := pCreate.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(ptr(title))), style, uintptr(x), uintptr(y), uintptr(w), uintptr(h), s.hwnd, 0, s.instance, 0)
	runtime.KeepAlive(class)
	if hwnd == 0 {
		activeGuide = nil
		return fmt.Errorf("Could not open guide: %v", e)
	}
	g.hwnd = hwnd
	ok := false
	defer func() {
		if !ok {
			proc(user32, "DestroyWindow").Call(hwnd)
		}
	}()
	g.header, e = makeGuideControl(hwnd, "STATIC", header, 0xD, 21, 17, 802, 35, 0, s.bigFont)
	if e != nil {
		return e
	}
	if g.subtitle, e = makeGuideControl(hwnd, "STATIC", subtitle, 0xD, 22, 55, 802, 25, 0, s.normalFont); e != nil {
		return e
	}
	// Use the system RichEdit component, with a standard read-only edit fallback.
	if richEditModule == 0 {
		richEditModule, _, _ = proc(kernel32, "LoadLibraryExW").Call(uintptr(unsafe.Pointer(ptr("Msftedit.dll"))), 0, 0x800)
	}
	editClass := "RICHEDIT50W"
	rich := richEditModule != 0
	if !rich {
		editClass = "EDIT"
	}
	text := g.doc.Text
	// Plain EDIT uses CRLF. RichEdit internally counts paragraph breaks as CR.
	if !rich {
		text = strings.ReplaceAll(text, "\r", "\r\n")
	}
	g.edit, e = makeGuideControl(hwnd, editClass, text, wsTabStop|0x00200000|0x0004|0x0040|0x0800, 20, 91, 804, 550, 0, s.normalFont)
	if e != nil && rich {
		rich = false
		g.edit, e = makeGuideControl(hwnd, "EDIT", strings.ReplaceAll(g.doc.Text, "\r", "\r\n"), wsTabStop|0x00200000|0x0004|0x0040|0x0800, 20, 91, 804, 550, 0, s.normalFont)
	}
	if e != nil {
		return e
	}
	if rich {
		setText(g.edit, g.doc.Text)
		styleGuide(g)
	} else {
		// Plain fallback keeps the complete text and the link address available.
		if tutorial {
			setText(g.edit, strings.ReplaceAll(strings.ReplaceAll(g.doc.Text, "Apollo Save Tool", "Apollo Save Tool (https://github.com/bucanero/apollo-ps4/releases)"), "\r", "\r\n"))
		}
	}
	if g.foot, e = makeGuideControl(hwnd, "STATIC", "Scroll down to read the complete guide.", 0xD, 23, 657, 590, 25, 0, s.smallFont); e != nil {
		return e
	}
	if _, e = makeGuideControl(hwnd, "BUTTON", "CLOSE", wsTabStop|0xb, 700, 649, 124, 32, guideCloseID, s.smallBold); e != nil {
		return e
	}
	proc(user32, "ShowWindow").Call(hwnd, 5)
	proc(user32, "UpdateWindow").Call(hwnd)
	proc(user32, "SetFocus").Call(g.edit)
	ok = true
	return nil
}

var _ [92 - int(unsafe.Sizeof(charFormat{}))]byte
var _ [int(unsafe.Sizeof(charFormat{})) - 92]byte

var _ [56 - int(unsafe.Sizeof(linkNotification{}))]byte
var _ [int(unsafe.Sizeof(linkNotification{})) - 56]byte
