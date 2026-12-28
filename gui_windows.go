// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")
)

func proc(dll *syscall.LazyDLL, n string) *syscall.LazyProc { return dll.NewProc(n) }

var (
	pCreate    = proc(user32, "CreateWindowExW")
	pDef       = proc(user32, "DefWindowProcW")
	pText      = proc(user32, "SetWindowTextW")
	pSend      = proc(user32, "SendMessageW")
	pEnable    = proc(user32, "EnableWindow")
	pBrush     = proc(gdi32, "CreateSolidBrush")
	pColor     = proc(gdi32, "SetTextColor")
	pBkColor   = proc(gdi32, "SetBkColor")
	pFill      = proc(user32, "FillRect")
	pDraw      = proc(user32, "DrawTextW")
	pGetDC     = proc(user32, "GetDC")
	pReleaseDC = proc(user32, "ReleaseDC")
)

func ptr(s string) *uint16       { p, _ := syscall.UTF16PtrFromString(s); return p }
func rgb(r, g, b uint32) uintptr { return uintptr(r | g<<8 | b<<16) }

var (
	dark  = rgb(17, 24, 39)
	card  = rgb(30, 41, 59)
	white = rgb(241, 245, 249)
	muted = rgb(167, 183, 204)
	green = rgb(34, 197, 94)
	blue  = rgb(37, 99, 235)
)

const (
	wmDestroy     = 0x0002
	wmClose       = 0x0010
	wmCommand     = 0x0111
	wmFont        = 0x0030
	wmColorStatic = 0x0138
	wmDraw        = 0x002B
	wmDone        = 0x8001
	wmPaint       = 0x000F
	idZip         = 101
	idPC          = 102
	idOutput      = 103
	idConvert     = 104
	idBackup      = 105
	idOpen        = 106
	idDiscord     = 107
	idTutorial    = 111
	idDesign      = 112
	wsChild       = 0x40000000
	wsVisible     = 0x10000000
	wsTabStop     = 0x00010000
)

type rect struct{ Left, Top, Right, Bottom int32 }
type point struct{ X, Y int32 }
type msg struct {
	HWnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             point
	Private        uint32
}
type wndClass struct {
	Size, Style                        uint32
	WndProc                            uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Class                        *uint16
	IconSm                             uintptr
}
type paintStruct struct {
	DC                 uintptr
	Erase              int32
	Paint              rect
	Restore, IncUpdate int32
	Reserved           [32]byte
}
type drawItem struct {
	CtlType, CtlID, ItemID, ItemAction, ItemState uint32
	Hwnd, DC                                      uintptr
	Rect                                          rect
	Data                                          uintptr
}
type browseInfo struct {
	Owner, Root        uintptr
	DisplayName, Title *uint16
	Flags              uint32
	Callback, Data     uintptr
	Image              int32
}
type statusColor struct{ bg, fg uintptr }
type finish struct {
	out outcome
	err error
}
type windowState struct {
	hwnd, instance, rootBrush, cardBrush, normalFont, titleFont, stepFont, bigFont uintptr
	colors                                                                         map[uintptr]statusColor
	buttons                                                                        map[int]uintptr
	captions                                                                       map[int]string
	smallFont, smallBold                                                           uintptr
	logoData                                                                       []byte
	logoWidth, logoHeight                                                          int
	numbers, statuses                                                              [4]uintptr
	note                                                                           uintptr
	exe                                                                            string
	req                                                                            request
	result                                                                         outcome
	running                                                                        bool
	done                                                                           chan finish
}

var state *windowState
var callback = syscall.NewCallback(windowProc)

func message(hwnd uintptr, title, text string, flags uintptr) {
	proc(user32, "MessageBoxW").Call(hwnd, uintptr(unsafe.Pointer(ptr(text))), uintptr(unsafe.Pointer(ptr(title))), flags)
}
func showStartupError(s string)         { message(0, "GT7 Save Converter - startup error", s, 0x10) }
func setText(hwnd uintptr, text string) { pText.Call(hwnd, uintptr(unsafe.Pointer(ptr(text)))) }
func (s *windowState) setStatus(n int, text string, col uintptr) {
	s.colors[s.statuses[n]] = statusColor{card, col}
	setText(s.statuses[n], text)
	s.colors[s.numbers[n]] = statusColor{card, col}
	proc(user32, "InvalidateRect").Call(s.statuses[n], 0, 1)
	proc(user32, "InvalidateRect").Call(s.numbers[n], 0, 1)
}
func (s *windowState) enabled(id int, on bool) {
	v := uintptr(0)
	if on {
		v = 1
	}
	pEnable.Call(s.buttons[id], v)
	proc(user32, "InvalidateRect").Call(s.buttons[id], 0, 1)
}
func (s *windowState) update() {
	for _, id := range []int{idZip, idPC, idOutput} {
		s.enabled(id, !s.running)
	}
	s.enabled(idConvert, !s.running && len(s.req.Paths) == 3 && s.req.Template != "" && s.req.Output != "")
	s.enabled(idBackup, isDir(filepath.Join(filepath.Dir(s.exe), "backup")))
	s.enabled(idOpen, !s.running && s.result.Output != "")
}
func font(height, weight int32) uintptr {
	h, _, _ := proc(gdi32, "CreateFontW").Call(uintptr(height), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(ptr("Segoe UI"))))
	return h
}
func (s *windowState) control(class, caption string, style uintptr, x, y, w, h int, id int, font uintptr) (uintptr, error) {
	hwnd, _, e := pCreate.Call(0, uintptr(unsafe.Pointer(ptr(class))), uintptr(unsafe.Pointer(ptr(caption))), wsChild|wsVisible|style, uintptr(x), uintptr(y), uintptr(w), uintptr(h), s.hwnd, uintptr(id), s.instance, 0)
	if hwnd == 0 {
		return 0, fmt.Errorf("could not create %s control: %v", class, e)
	}
	if font != 0 {
		pSend.Call(hwnd, wmFont, font, 1)
	}
	return hwnd, nil
}
func (s *windowState) label(t string, x, y, w, h int, f, bg, fg uintptr) (uintptr, error) {
	hwnd, e := s.control("STATIC", t, 0x00004000, x, y, w, h, 0, f) // SS_ENDELLIPSIS
	if e == nil {
		s.colors[hwnd] = statusColor{bg, fg}
	}
	return hwnd, e
}
func (s *windowState) button(id int, t string, x, y, w, h int) error {
	hwnd, e := s.control("BUTTON", t, wsTabStop|0xB, x, y, w, h, id, s.normalFont) // BS_OWNERDRAW
	if e == nil {
		s.buttons[id] = hwnd
		s.captions[id] = t
	}
	return e
}
func (s *windowState) init() error {
	label := func(t string, x, y, w, h int, f, bg, fg uintptr) error {
		_, e := s.label(t, x, y, w, h, f, bg, fg)
		return e
	}
	if e := label("GT7  /  SAVE CONVERTER", 24, 15, 450, 40, s.bigFont, dark, white); e != nil {
		return e
	}
	if e := label("PS4 to PC  |  Four simple steps  |  Local conversion only", 25, 60, 440, 25, s.smallFont, dark, muted); e != nil {
		return e
	}
	if e := s.button(idTutorial, "PRESS BEFORE START\nTUTORIAL", 465, 19, 271, 57); e != nil {
		return e
	}
	if e := s.button(idDesign, "DESIGN OF YOUR CARS\nLiveries, Paints & Decals", 750, 19, 332, 57); e != nil {
		return e
	}
	titles := []string{"Select PlayStation ZIP folder", "Select original PC save", "Select output folder", "Convert & create backups"}
	lines := []string{"Choose the folder containing the three decrypted Apollo ZIPs.", "Choose your existing PC CUSA save folder (or its _sd folder).", "Choose where to create a new converted save.", "Close GT7 first. Your original files will not be overwritten."}
	buttons := []string{"Browse folder", "Browse folder", "Browse folder", "CONVERT"}
	for i := range titles {
		y := 94 + i*110
		h, e := s.label(fmt.Sprint(i+1), 39, y+12, 45, 43, s.stepFont, card, muted)
		if e != nil {
			return e
		}
		s.numbers[i] = h
		if e = label(titles[i], 91, y+9, 620, 31, s.titleFont, card, white); e != nil {
			return e
		}
		if e = label(lines[i], 92, y+41, 648, 24, s.smallFont, card, muted); e != nil {
			return e
		}
		t := "No folder selected"
		if i == 3 {
			t = "Waiting for steps 1-3."
		}
		h, e = s.label(t, 92, y+69, 494, 27, s.smallFont, card, muted)
		if e != nil {
			return e
		}
		s.statuses[i] = h
		if e = s.button(idZip+i, buttons[i], 600, y+58, 139, 32); e != nil {
			return e
		}
	}
	h, e := s.label("Backups are saved next to this tool, inside backup.", 24, 558, 345, 25, s.smallFont, dark, muted)
	if e != nil {
		return e
	}
	s.note = h
	if e = s.button(idBackup, "Open backups", 24, 589, 158, 36); e != nil {
		return e
	}
	if e = s.button(idOpen, "Open output", 192, 589, 158, 36); e != nil {
		return e
	}
	// Test status, not a title-ID restriction.
	if e = label("TITLE ID  /  CONVERTER TEST STATUS", 382, 559, 370, 19, s.smallBold, card, muted); e != nil {
		return e
	}
	for _, v := range []struct {
		id, status string
		x, y       int
		tested     bool
	}{
		{"CUSA24765", "Not tested", 382, 579, false}, {"CUSA24767", "Tested", 571, 579, true},
		{"CUSA24769", "Tested", 382, 601, true}, {"CUSA24771", "Not tested", 571, 601, false},
	} {
		c := rgb(251, 146, 60)
		if v.tested {
			c = rgb(74, 222, 128)
		}
		if e = label(v.id, v.x, v.y, 86, 20, s.smallBold, card, white); e != nil {
			return e
		}
		if e = label(v.status, v.x+89, v.y, 90, 20, s.smallBold, card, c); e != nil {
			return e
		}
	}

	// Right column: community hub and PS5 roadmap panels.
	x := 798
	if e = label("COMMUNITY HUB", x, 111, 270, 20, s.smallBold, card, muted); e != nil {
		return e
	}
	if e = label("24/7 Live Server • Custom Events", x, 263, 270, 22, s.smallFont, card, white); e != nil {
		return e
	}
	if e = label("1,000+ Car Setups • Player Support", x, 282, 270, 21, s.smallFont, card, white); e != nil {
		return e
	}
	if e = s.button(idDiscord, "JOIN OUR DISCORD", x, 307, 267, 32); e != nil {
		return e
	}
	// The PS5 roadmap is informational only: this build accepts PS4 exports.
	if e = label("NEXT PLATFORM", x, 389, 270, 20, s.smallBold, card, rgb(147, 183, 241)); e != nil {
		return e
	}
	center := func(t string, x, y, w, h int, f, bg, fg uintptr) error {
		hwnd, err := s.control("STATIC", t, 0x0001|0x0200|0x4000, x, y, w, h, 0, f)
		if err == nil {
			s.colors[hwnd] = statusColor{bg, fg}
		}
		return err
	}
	if e = center("PLAYSTATION 5", x, 414, 267, 32, s.titleFont, card, white); e != nil {
		return e
	}
	if e = center("COMING SOON", x+19, 453, 229, 35, s.normalFont, rgb(37, 63, 101), rgb(169, 208, 255)); e != nil {
		return e
	}
	if e = label("Planned GT7 Title IDs", x, 503, 267, 20, s.smallBold, card, muted); e != nil {
		return e
	}
	for i, tid := range []string{"PPSA01317", "PPSA01316"} {
		y := 524 + i*31
		bg := rgb(24, 37, 57)
		if e = label(tid, x, y, 167, 26, s.smallBold, bg, white); e != nil {
			return e
		}
		if e = center("Planned", x+167, y, 100, 26, s.smallFont, bg, rgb(147, 183, 241)); e != nil {
			return e
		}
	}
	if e = center("PS5 conversion not available yet.", x, 588, 267, 24, s.smallFont, card, muted); e != nil {
		return e
	}
	s.update()
	return nil
}
func folderPicker(hwnd uintptr, title string) (string, error) {
	display := make([]uint16, 260)
	bi := browseInfo{Owner: hwnd, DisplayName: &display[0], Title: ptr(title), Flags: 0x0001 | 0x0040}
	pidl, _, _ := proc(shell32, "SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&bi)))
	runtime.KeepAlive(bi)
	runtime.KeepAlive(display)
	if pidl == 0 {
		return "", nil
	}
	defer proc(ole32, "CoTaskMemFree").Call(pidl)
	path := make([]uint16, 260)
	ok, _, _ := proc(shell32, "SHGetPathFromIDListW").Call(pidl, uintptr(unsafe.Pointer(&path[0])))
	if ok == 0 {
		return "", fmt.Errorf("Select a local filesystem folder.")
	}
	v := syscall.UTF16ToString(path)
	runtime.KeepAlive(path)
	return v, nil
}
func (s *windowState) command(id int) {
	switch id {
	case idZip:
		folder, e := folderPicker(s.hwnd, "Choose the folder containing the three decrypted Apollo ZIP files.")
		if e != nil {
			message(s.hwnd, "Folder selection", e.Error(), 0x10)
			return
		}
		if folder == "" {
			return
		}
		paths, e := apolloFolder(folder)
		if e != nil {
			s.req.Paths = nil
			s.setStatus(0, "Invalid Apollo ZIP folder", rgb(250, 128, 114))
			s.update()
			message(s.hwnd, "Invalid Apollo ZIP folder", e.Error(), 0x30)
			return
		}
		s.req.Paths = paths
		s.setStatus(0, "3 valid ZIP files found: "+folder, green)
	case idPC, idOutput:
		desc := "Select your existing PC CUSA save folder or _sd"
		if id == idOutput {
			desc = "Choose a separate output folder (e.g. Desktop)"
		}
		p, e := folderPicker(s.hwnd, desc)
		if e != nil {
			message(s.hwnd, "Folder selection", e.Error(), 0x10)
			return
		}
		if p == "" {
			return
		}
		if id == idPC {
			s.req.Template = p
			s.setStatus(1, p, green)
		} else {
			s.req.Output = p
			s.setStatus(2, p, green)
		}
	case idConvert:
		if s.running || len(s.req.Paths) != 3 || s.req.Output == "" || s.req.Template == "" {
			return
		}
		s.running = true
		s.result = outcome{}
		s.setStatus(3, "Verifying inputs, copying backups and converting...", muted)
		setText(s.note, "Please wait. Large PC backups can take a little time.")
		s.update()
		r := s.req
		hwnd := s.hwnd
		go func() {
			o, e := convertWithBackup(r, filepath.Dir(s.exe))
			s.done <- finish{o, e}
			proc(user32, "PostMessageW").Call(hwnd, wmDone, 0, 0)
		}()
	case idTutorial, idDesign:
		if e := showGuide(s, id == idTutorial); e != nil {
			message(s.hwnd, "Guide", e.Error(), 0x10)
		}
	case idDiscord:
		openURL(s.hwnd, "https://discord.gg/6UVw7KBqUM")
	case idBackup:
		_ = exec.Command("explorer.exe", filepath.Join(filepath.Dir(s.exe), "backup")).Start()
	case idOpen:
		if s.result.Output != "" {
			_ = exec.Command("explorer.exe", s.result.Output).Start()
		}
	}
	s.update()
}
func openURL(hwnd uintptr, url string) {
	code, _, _ := proc(shell32, "ShellExecuteW").Call(hwnd, uintptr(unsafe.Pointer(ptr("open"))), uintptr(unsafe.Pointer(ptr(url))), 0, 0, 1)
	if code <= 32 {
		message(hwnd, "Could not open link", "Open this address in your browser:\r\n"+url, 0x30)
	}
}
func (s *windowState) complete() {
	r := <-s.done
	s.running = false
	s.result = r.out
	if r.err != nil {
		s.setStatus(3, "Conversion stopped - see the details.", rgb(250, 128, 114))
		setText(s.note, "No original save was overwritten.")
		s.update()
		message(s.hwnd, "Conversion stopped", r.err.Error(), 0x10)
		return
	}
	s.setStatus(3, fmt.Sprintf("Success! %d records migrated.", r.out.Migrated), green)
	setText(s.note, "Conversion complete. Verified original backups saved.")
	s.update()
	message(s.hwnd, "Success", "Conversion complete!\r\n\r\nNew save: "+r.out.Output+"\r\n\r\nOriginal backups: "+r.out.Backup+"\r\n\r\nRead Conversion-Report.txt and test in a copy.", 0x40)
}
func drawButton(s *windowState, d *drawItem) {
	id := int(d.CtlID)
	caption := s.captions[id]
	col := blue
	if id == idConvert {
		col = green
	}
	if id == idDiscord {
		col = rgb(88, 101, 242)
	}
	if id == idTutorial {
		col = rgb(194, 135, 39)
	}
	if id == idDesign {
		col = rgb(39, 59, 89)
	}
	if id == idOpen || id == idBackup {
		col = card
	}
	fg := white
	if d.ItemState&4 != 0 {
		col = rgb(53, 66, 79)
		fg = muted
	}
	if id == idConvert && d.ItemState&4 == 0 {
		fg = rgb(9, 40, 25)
	}
	if d.ItemState&1 != 0 {
		col = rgb(70, 98, 130)
	}
	brush, _, _ := pBrush.Call(col)
	pFill.Call(d.DC, uintptr(unsafe.Pointer(&d.Rect)), brush)
	proc(gdi32, "DeleteObject").Call(brush)
	pColor.Call(d.DC, fg)
	proc(gdi32, "SetBkMode").Call(d.DC, 1)
	old, _, _ := proc(gdi32, "SelectObject").Call(d.DC, s.normalFont)
	if id == idTutorial || id == idDesign {
		upper, lower, _ := strings.Cut(caption, "\n")
		r1, r2 := d.Rect, d.Rect
		r1.Top += 4
		r1.Bottom = r1.Top + 25
		r2.Top += 29
		r2.Bottom -= 4
		proc(gdi32, "SelectObject").Call(d.DC, s.smallBold)
		pDraw.Call(d.DC, uintptr(unsafe.Pointer(ptr(upper))), ^uintptr(0), uintptr(unsafe.Pointer(&r1)), 0x0001|0x0004|0x0020|0x0800)
		proc(gdi32, "SelectObject").Call(d.DC, s.smallFont)
		pDraw.Call(d.DC, uintptr(unsafe.Pointer(ptr(lower))), ^uintptr(0), uintptr(unsafe.Pointer(&r2)), 0x0001|0x0004|0x0020|0x0800)
	} else {
		pDraw.Call(d.DC, uintptr(unsafe.Pointer(ptr(caption))), ^uintptr(0), uintptr(unsafe.Pointer(&d.Rect)), 0x0001|0x0004|0x0020|0x0800)
	}
	if old != 0 {
		proc(gdi32, "SelectObject").Call(d.DC, old)
	}
	if d.ItemState&0x10 != 0 {
		r := d.Rect
		r.Left += 3
		r.Top += 3
		r.Right -= 3
		r.Bottom -= 3
		proc(user32, "DrawFocusRect").Call(d.DC, uintptr(unsafe.Pointer(&r)))
	}
}

type bitmapInfoHeader struct {
	Size                   uint32
	Width, Height          int32
	Planes, Bits           uint16
	Compression, SizeImage uint32
	XPels, YPels           int32
	ClrUsed, ClrImportant  uint32
}

func (s *windowState) paintLogo(dc uintptr) {
	if len(s.logoData) == 0 {
		return
	}
	info := bitmapInfoHeader{Size: uint32(unsafe.Sizeof(bitmapInfoHeader{})), Width: int32(s.logoWidth), Height: -int32(s.logoHeight), Planes: 1, Bits: 32}
	proc(gdi32, "StretchDIBits").Call(dc, 806, 132, uintptr(s.logoWidth), uintptr(s.logoHeight), 0, 0, uintptr(s.logoWidth), uintptr(s.logoHeight), uintptr(unsafe.Pointer(&s.logoData[0])), uintptr(unsafe.Pointer(&info)), 0, 0x00CC0020)
	runtime.KeepAlive(s.logoData)
	runtime.KeepAlive(info)
}
func windowProc(hwnd uintptr, m uint32, w, l uintptr) uintptr {
	s := state
	if s != nil {
		switch m {
		case wmPaint:
			var p paintStruct
			dc, _, _ := proc(user32, "BeginPaint").Call(hwnd, uintptr(unsafe.Pointer(&p)))
			if dc != 0 {
				for i := 0; i < 4; i++ {
					y := int32(94 + i*110)
					r := rect{24, y, 761, y + 100}
					pFill.Call(dc, uintptr(unsafe.Pointer(&r)), s.cardBrush)
				}
				for _, r := range []rect{{779, 94, 1084, 362}, {779, 373, 1084, 625}, {369, 553, 758, 625}} {
					pFill.Call(dc, uintptr(unsafe.Pointer(&r)), s.cardBrush)
				}
				s.paintLogo(dc)
			}
			proc(user32, "EndPaint").Call(hwnd, uintptr(unsafe.Pointer(&p)))
			return 0
		case wmColorStatic:
			c, ok := s.colors[l]
			if ok {
				pColor.Call(w, c.fg)
				pBkColor.Call(w, c.bg)
				if c.bg == card {
					return s.cardBrush
				}
				if c.bg == dark {
					return s.rootBrush
				}
				proc(gdi32, "SetDCBrushColor").Call(w, c.bg)
				brush, _, _ := proc(gdi32, "GetStockObject").Call(18) // DC_BRUSH
				return brush
			}
		case wmDraw:
			if l != 0 {
				d := (*drawItem)(unsafe.Pointer(l))
				if d.CtlType == 4 {
					drawButton(s, d)
					return 1
				}
			}
		case wmCommand:
			if w>>16&0xffff == 0 {
				s.command(int(w & 0xffff))
				return 0
			}
		case wmDone:
			s.complete()
			return 0
		case wmClose:
			if s.running {
				message(hwnd, "Conversion in progress", "Please wait until backup and conversion finish.", 0x30)
				return 0
			}
		case wmDestroy:
			proc(user32, "PostQuitMessage").Call(0)
			return 0
		}
	}
	r, _, _ := pDef.Call(hwnd, uintptr(m), w, l)
	return r
}
func runNativeWindow(exe string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// Initialize COM in STA for the Windows folder-selection dialog.
	hr, _, _ := proc(ole32, "OleInitialize").Call(0)
	if int32(hr) < 0 {
		return fmt.Errorf("Windows COM initialization failed (0x%08X)", uint32(hr))
	}
	defer proc(ole32, "OleUninitialize").Call()
	instance, _, e := proc(kernel32, "GetModuleHandleW").Call(0)
	if instance == 0 {
		return fmt.Errorf("GetModuleHandle: %v", e)
	}
	rootBrush, _, _ := pBrush.Call(dark)
	cardBrush, _, _ := pBrush.Call(card)
	if rootBrush == 0 || cardBrush == 0 {
		return fmt.Errorf("Windows could not create UI brushes")
	}
	s := &windowState{instance: instance, rootBrush: rootBrush, cardBrush: cardBrush, normalFont: font(-15, 400), titleFont: font(-20, 700), stepFont: font(-31, 700), bigFont: font(-30, 700), colors: map[uintptr]statusColor{}, buttons: map[int]uintptr{}, captions: map[int]string{}, exe: exe, done: make(chan finish, 1)}
	s.smallFont = font(-14, 400)
	s.smallBold = font(-14, 700)
	s.logoData, s.logoWidth, s.logoHeight, e = logoPixels()
	if e != nil {
		return fmt.Errorf("Could not read the community logo: %w", e)
	}
	state = s
	defer func() {
		for _, h := range []uintptr{s.rootBrush, s.cardBrush, s.normalFont, s.titleFont, s.stepFont, s.bigFont, s.smallFont, s.smallBold} {
			if h != 0 {
				proc(gdi32, "DeleteObject").Call(h)
			}
		}
		state = nil
	}()
	class := ptr("GT7SaveConverterNativeVersion3")
	cursor, _, _ := proc(user32, "LoadCursorW").Call(0, 32512)
	icon, _, _ := proc(user32, "LoadIconW").Call(0, 32512)
	wc := wndClass{Size: uint32(unsafe.Sizeof(wndClass{})), Style: 3, WndProc: callback, Instance: instance, Cursor: cursor, Icon: icon, IconSm: icon, Background: rootBrush, Class: class}
	atom, _, e := proc(user32, "RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 {
		return fmt.Errorf("RegisterClassExW: %v", e)
	}
	style := uintptr(0x00C80000 | 0x00020000 | 0x02000000) // caption, sysmenu, minimize, clip children
	r := rect{0, 0, 1104, 640}
	proc(user32, "AdjustWindowRectEx").Call(uintptr(unsafe.Pointer(&r)), style, 0, 0)
	width, height := int(r.Right-r.Left), int(r.Bottom-r.Top)
	sw, _, _ := proc(user32, "GetSystemMetrics").Call(0)
	sh, _, _ := proc(user32, "GetSystemMetrics").Call(1)
	x, y := (int(sw)-width)/2, (int(sh)-height)/2
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	hwnd, _, e := pCreate.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(ptr("GT7 Community Save Converter | Version 3"))), style, uintptr(x), uintptr(y), uintptr(width), uintptr(height), 0, 0, instance, 0)
	runtime.KeepAlive(wc)
	runtime.KeepAlive(class)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowExW: %v", e)
	}
	s.hwnd = hwnd
	if e = s.init(); e != nil {
		proc(user32, "DestroyWindow").Call(hwnd)
		return e
	}
	proc(user32, "ShowWindow").Call(hwnd, 5)
	proc(user32, "UpdateWindow").Call(hwnd)
	var m msg
	for {
		value, _, err := proc(user32, "GetMessageW").Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(value) == -1 {
			return fmt.Errorf("Windows message loop: %v", err)
		}
		if value == 0 {
			break
		}
		target := hwnd
		if activeGuide != nil && activeGuide.hwnd != 0 {
			gh := activeGuide.hwnd
			child, _, _ := proc(user32, "IsChild").Call(gh, m.HWnd)
			if m.HWnd == gh || child != 0 {
				target = gh
			}
		}
		handled, _, _ := proc(user32, "IsDialogMessageW").Call(target, uintptr(unsafe.Pointer(&m)))
		if handled != 0 {
			continue
		}
		proc(user32, "TranslateMessage").Call(uintptr(unsafe.Pointer(&m)))
		proc(user32, "DispatchMessageW").Call(uintptr(unsafe.Pointer(&m)))
	}
	return nil
}

// Compile-time ABI checks for the Windows x64 structures.
var _ [80 - int(unsafe.Sizeof(wndClass{}))]byte
var _ [int(unsafe.Sizeof(wndClass{})) - 80]byte
var _ [64 - int(unsafe.Sizeof(browseInfo{}))]byte
var _ [int(unsafe.Sizeof(browseInfo{})) - 64]byte
var _ [64 - int(unsafe.Sizeof(drawItem{}))]byte
var _ [int(unsafe.Sizeof(drawItem{})) - 64]byte
var _ [48 - int(unsafe.Sizeof(msg{}))]byte
var _ [int(unsafe.Sizeof(msg{})) - 48]byte
