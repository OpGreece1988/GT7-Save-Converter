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
	idForward     = 120
	idReverse     = 121
	idPS5Forward  = 122
	idPS5Reverse  = 123
	idBack        = 124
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
	labelFonts                                                                     map[uintptr]uintptr
	buttons                                                                        map[int]uintptr
	captions                                                                       map[int]string
	smallFont, smallBold, tinyFont, tinyBold                                       uintptr
	mode                                                                           int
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
	if s.mode == 0 {
		s.enabled(idPS5Forward, false)
		s.enabled(idPS5Reverse, false)
		return
	}
	for _, id := range []int{idZip, idPC, idOutput, idBack} {
		s.enabled(id, !s.running)
	}
	valid := len(s.req.Paths) == 3 || s.req.Reverse && len(s.req.Paths) == 4
	s.enabled(idConvert, !s.running && valid && s.req.Template != "" && s.req.Output != "")
	s.enabled(idBackup, !s.running && isDir(filepath.Join(filepath.Dir(s.exe), "backup")))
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
	hwnd, e := s.control("STATIC", t, 0x0000000D, x, y, w, h, 0, f) // SS_OWNERDRAW
	if e == nil {
		s.colors[hwnd] = statusColor{bg, fg}
		s.labelFonts[hwnd] = f
		proc(user32, "InvalidateRect").Call(hwnd, 0, 1)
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
func (s *windowState) switchPage(mode int) error {
	if s.running {
		return nil
	}
	for h := range s.colors {
		proc(user32, "DestroyWindow").Call(h)
	}
	for _, h := range s.buttons {
		proc(user32, "DestroyWindow").Call(h)
	}
	s.colors = map[uintptr]statusColor{}
	s.labelFonts = map[uintptr]uintptr{}
	s.buttons = map[int]uintptr{}
	s.captions = map[int]string{}
	s.mode = mode
	s.req = request{Reverse: mode == 2}
	s.result = outcome{}
	s.numbers = [4]uintptr{}
	s.statuses = [4]uintptr{}
	e := s.init()
	proc(user32, "InvalidateRect").Call(s.hwnd, 0, 1)
	proc(user32, "UpdateWindow").Call(s.hwnd)
	return e
}
func (s *windowState) init() error {
	var err error
	label := func(t string, x, y, w, h int, f, bg, fg uintptr) {
		if err == nil {
			_, err = s.label(t, x, y, w, h, f, bg, fg)
		}
	}
	button := func(id int, t string, x, y, w, h int) {
		if err == nil {
			err = s.button(id, t, x, y, w, h)
		}
	}
	label("GT7  /  SAVE CONVERTER", 24, 15, 440, 40, s.bigFont, dark, white)
	if s.mode == 0 {
		label("Choose your conversion direction  |  Local conversion only", 25, 60, 440, 25, s.smallFont, dark, muted)
		button(idDesign, "PRESS BEFORE START\nVERY IMPORTANT", 472, 12, 610, 58)
		label("CAR DESIGNS — IMPORTANT INFORMATION", 644, 73, 420, 18, s.tinyBold, dark, muted)
		label("CHOOSE CONVERSION DIRECTION", 40, 108, 700, 34, s.titleFont, card, white)
		titles := []string{"PLAYSTATION 4  →  PC", "PC  →  PLAYSTATION 4", "PLAYSTATION 5  →  PC", "PC  →  PLAYSTATION 5"}
		desc := []string{"Transfer your PS4 career and garage to PC.", "Transfer your PC career and garage to PS4.", "Transfer your PS5 career and garage to PC.", "Transfer your PC career and garage to PS5."}
		captions := []string{"PS4 TO PC  ›", "PC TO PS4  ›", "COMING SOON", "COMING SOON"}
		for i, t := range titles {
			y := 155 + i*103
			bg, fg := card, white
			sub := muted
			if i > 1 {
				bg = rgb(16, 19, 24)
				fg = rgb(138, 146, 158)
				sub = fg
			}
			label(t, 42, y+9, 710, 31, s.titleFont, bg, fg)
			label(desc[i], 42, y+43, 459, 22, s.smallFont, bg, sub)
			button(idForward+i, captions[i], 508, y+53, 229, 30)
		}
		label("COMMUNITY HUB", 795, 110, 267, 20, s.smallBold, card, white)
		label("RACE  •  TUNE  •  CONNECT", 830, 271, 230, 20, s.smallBold, card, rgb(147, 183, 241))
		names := []string{"24/7 LIVE SERVER", "CUSTOM EVENTS", "LEADERBOARDS", "TUNING GARAGE", "PLAYER SUPPORT"}
		lines := []string{"Community racing, all year round.", "Weekly Challenges & Seasonal Events", "Compete for your best lap times.", "1,000+ car setups to explore.", "Guides, help and community chat."}
		for i, n := range names {
			y := 299 + i*42
			label(n, 808, y, 252, 18, s.smallBold, card, white)
			label(lines[i], 808, y+18, 252, 19, s.tinyFont, card, muted)
		}
		button(idDiscord, "JOIN OUR DISCORD", 795, 518, 267, 31)
		label("Matching game version & Title ID", 34, 578, 250, 15, s.tinyBold, card, muted)
		label("GoldHEN + Apollo • Automatic backups", 34, 595, 260, 15, s.tinyFont, card, muted)
		label("Local conversion only", 34, 610, 250, 15, s.tinyFont, card, muted)
		label("PLAYSTATION 4", 309, 578, 200, 15, s.tinyBold, card, white)
		for i, tid := range []string{"CUSA24765", "CUSA24767", "CUSA24769", "CUSA24771"} {
			x := 309 + (i%2)*215
			y := 593 + (i/2)*15
			label(tid, x, y, 93, 15, s.tinyBold, card, white)
			label("Supported", x+94, y, 90, 15, s.tinyBold, card, green)
		}
		label("PLAYSTATION 5", 750, 578, 190, 15, s.tinyBold, card, white)
		label("Coming Soon", 943, 578, 130, 15, s.tinyBold, card, rgb(147, 183, 241))
		for i, t := range []string{"PPSA01317", "PPSA01316"} {
			y := 593 + i*15
			label(t, 750, y, 190, 15, s.tinyBold, card, white)
			label("Planned", 943, y, 125, 15, s.tinyFont, card, rgb(147, 183, 241))
		}
	} else {
		direction := "PS4 to PC"
		if s.mode == 2 {
			direction = "PC to PS4"
		}
		label(direction+"  |  Four simple steps", 25, 60, 440, 25, s.smallFont, dark, muted)
		button(idTutorial, "PRESS BEFORE START\nTUTORIAL", 472, 12, 610, 58)
		titles := []string{"Select PlayStation ZIP folder", "Select original PC save", "Select output folder", "Convert & create backups"}
		lines := []string{"Choose the folder containing the three decrypted Apollo ZIPs.", "Choose your existing PC save folder (or its _sd folder).", "Choose where to create a new converted save.", "Close GT7 first. Your original files will not be overwritten."}
		ids := []int{idZip, idPC, idOutput, idConvert}
		if s.mode == 2 {
			titles[0], titles[1] = titles[1], titles[0]
			lines[0] = lines[1]
			lines[1] = "Choose your matching offline PS4 save folder containing the three decrypted Apollo ZIPs."
			lines[2] = "Choose where to export the converted PS4 ZIPs."
			ids[0], ids[1] = ids[1], ids[0]
		}
		for i := range titles {
			y := 94 + i*110
			if err == nil {
				s.numbers[i], err = s.label(fmt.Sprint(i+1), 42, y+12, 45, 43, s.stepFont, card, muted)
			}
			label(titles[i], 94, y+9, 890, 30, s.titleFont, card, white)
			label(lines[i], 95, y+41, 770, 24, s.smallFont, card, muted)
			t := "No folder selected"
			caption := "Browse folder"
			if i == 3 {
				t = "Waiting for steps 1-3."
				caption = "CONVERT"
			}
			if err == nil {
				s.statuses[i], err = s.label(t, 95, y+69, 754, 27, s.smallFont, card, muted)
			}
			button(ids[i], caption, 867, y+53, 185, 36)
		}
		if err == nil {
			s.note, err = s.label("Backups are saved next to this tool, inside backup.", 24, 553, 1052, 25, s.smallFont, dark, muted)
		}
		button(idBack, "‹ Main menu", 22, 589, 155, 36)
		button(idBackup, "Open backups", 189, 589, 137, 36)
		button(idOpen, "Open output", 338, 589, 137, 36)
	}
	if err == nil {
		s.update()
	}
	return err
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
	case idForward, idReverse, idBack:
		mode := 0
		if id == idForward {
			mode = 1
		} else if id == idReverse {
			mode = 2
		}
		if e := s.switchPage(mode); e != nil {
			message(s.hwnd, "Page", e.Error(), 0x10)
		}
		return
	case idPS5Forward, idPS5Reverse:
		return
	case idZip:
		title := "Choose the folder containing the three decrypted Apollo ZIP files."
		index := 0
		if s.mode == 2 {
			title = "Choose the three Apollo ZIP files (optional gt7offline ZIP for native offline career)."
			index = 1
		}
		folder, e := folderPicker(s.hwnd, title)
		if e != nil {
			message(s.hwnd, "Folder selection", e.Error(), 0x10)
			return
		}
		if folder == "" {
			return
		}
		var paths []string
		if s.mode == 2 {
			paths, e = reverseFolder(folder)
		} else {
			paths, e = apolloFolder(folder)
		}
		if e != nil {
			s.req.Paths = nil
			s.setStatus(index, "Invalid Apollo ZIP folder", rgb(250, 128, 114))
			s.update()
			message(s.hwnd, "Invalid Apollo ZIP folder", e.Error(), 0x30)
			return
		}
		s.req.Paths = paths
		s.setStatus(index, fmt.Sprintf("%d valid ZIP files found: %s", len(paths), folder), green)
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
			index := 1
			if s.mode == 2 {
				index = 0
			}
			s.setStatus(index, p, green)
		} else {
			s.req.Output = p
			s.setStatus(2, p, green)
		}
	case idConvert:
		if s.running || (len(s.req.Paths) != 3 && !(s.req.Reverse && len(s.req.Paths) == 4)) || s.req.Output == "" || s.req.Template == "" {
			return
		}
		if s.req.Reverse && len(s.req.Paths) == 3 {
			r, _, _ := proc(user32, "MessageBoxW").Call(s.hwnd, uintptr(unsafe.Pointer(ptr("These three archives are a career cache and external containers. A patched offline PS4 also needs its native gt7offline export. Continue with the experimental three-ZIP output only? Do not install on the offline patch until native save has been converted."))), uintptr(unsafe.Pointer(ptr("Experimental PC to PS4"))), 0x34)
			if r != 6 {
				return
			}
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
	if s.req.Reverse {
		detail := "Experimental PS4 archive output created. Console import/load has not been validated."
		if len(s.req.Paths) == 3 {
			detail += "\r\n\r\nFor the native offline patch, export gt7offline and run conversion again before installing."
		}
		message(s.hwnd, "PS4 output created", detail+"\r\n\r\nNew output: "+r.out.Output+"\r\n\r\nVerified backups: "+r.out.Backup+"\r\nRead Conversion-Report.txt before any console test.", 0x30)
		return
	}
	message(s.hwnd, "Success", "Conversion complete!\r\n\r\nNew save: "+r.out.Output+"\r\n\r\nOriginal backups: "+r.out.Backup+"\r\n\r\nRead Conversion-Report.txt and test in a copy.", 0x40)
}

// Paint static text locally rather than relying on Windows theme brushes.
// Native owner-drawn buttons already use the same path successfully.
func drawStaticLabel(d *drawItem, f uintptr, c statusColor) {
	br, _, _ := pBrush.Call(c.bg)
	pFill.Call(d.DC, uintptr(unsafe.Pointer(&d.Rect)), br)
	proc(gdi32, "DeleteObject").Call(br)
	pColor.Call(d.DC, c.fg)
	proc(gdi32, "SetBkMode").Call(d.DC, 1)
	old, _, _ := proc(gdi32, "SelectObject").Call(d.DC, f)
	n, _, _ := proc(user32, "GetWindowTextLengthW").Call(d.Hwnd)
	if n > 0 && n < 32768 {
		b := make([]uint16, n+1)
		proc(user32, "GetWindowTextW").Call(d.Hwnd, uintptr(unsafe.Pointer(&b[0])), n+1)
		r := d.Rect
		pDraw.Call(d.DC, uintptr(unsafe.Pointer(&b[0])), ^uintptr(0), uintptr(unsafe.Pointer(&r)), 0x0004|0x0020|0x0800|0x8000)
		runtime.KeepAlive(b)
	}
	if old != 0 {
		proc(gdi32, "SelectObject").Call(d.DC, old)
	}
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
	if id == idTutorial || id == idDesign {
		col = rgb(194, 135, 39)
	}
	if id == idBack {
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
	if id == idPS5Forward || id == idPS5Reverse {
		col = rgb(11, 14, 19)
		fg = rgb(138, 146, 158)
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
		proc(gdi32, "SelectObject").Call(d.DC, s.titleFont)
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
	proc(gdi32, "StretchDIBits").Call(dc, 795, 132, 267, 135, 0, 0, uintptr(s.logoWidth), uintptr(s.logoHeight), uintptr(unsafe.Pointer(&s.logoData[0])), uintptr(unsafe.Pointer(&info)), 0, 0x00CC0020)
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
				fill := func(r rect, c uintptr) {
					br, _, _ := pBrush.Call(c)
					pFill.Call(dc, uintptr(unsafe.Pointer(&r)), br)
					proc(gdi32, "DeleteObject").Call(br)
				}
				if s.mode == 0 {
					fill(rect{22, 94, 759, 145}, card)
					fill(rect{777, 94, 1082, 558}, card)
					fill(rect{22, 571, 1082, 625}, card)
					for i := 0; i < 4; i++ {
						y := int32(155 + i*103)
						bg, accent := card, blue
						if i > 1 {
							bg = rgb(16, 19, 24)
							accent = rgb(52, 58, 67)
						}
						fill(rect{22, y, 759, y + 94}, bg)
						fill(rect{22, y, 27, y + 94}, accent)
					}
					for i := 0; i < 5; i++ {
						y := int32(300 + i*42)
						fill(rect{795, y, 798, y + 28}, blue)
					}
					fill(rect{297, 578, 298, 617}, rgb(59, 74, 97))
					fill(rect{735, 578, 736, 617}, rgb(59, 74, 97))
					s.paintLogo(dc)
				} else {
					for i := 0; i < 4; i++ {
						y := int32(94 + i*110)
						fill(rect{22, y, 1076, y + 100}, card)
					}
				}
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
				if d.CtlType == 5 {
					if c, ok := s.colors[d.Hwnd]; ok {
						drawStaticLabel(d, s.labelFonts[d.Hwnd], c)
						return 1
					}
				}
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
	s := &windowState{instance: instance, rootBrush: rootBrush, cardBrush: cardBrush, normalFont: font(-15, 400), titleFont: font(-20, 700), stepFont: font(-31, 700), bigFont: font(-30, 700), colors: map[uintptr]statusColor{}, labelFonts: map[uintptr]uintptr{}, buttons: map[int]uintptr{}, captions: map[int]string{}, exe: exe, done: make(chan finish, 1)}
	s.smallFont = font(-14, 400)
	s.smallBold = font(-14, 700)
	s.tinyFont = font(-12, 400)
	s.tinyBold = font(-12, 700)
	s.logoData, s.logoWidth, s.logoHeight, e = logoPixels()
	if e != nil {
		return fmt.Errorf("Could not read the community logo: %w", e)
	}
	state = s
	defer func() {
		for _, h := range []uintptr{s.rootBrush, s.cardBrush, s.normalFont, s.titleFont, s.stepFont, s.bigFont, s.smallFont, s.smallBold, s.tinyFont, s.tinyBold} {
			if h != 0 {
				proc(gdi32, "DeleteObject").Call(h)
			}
		}
		state = nil
	}()
	class := ptr("GT7SaveConverterNativeVersion4")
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
	hwnd, _, e := pCreate.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(ptr("GT7 Community Save Converter | Version 4"))), style, uintptr(x), uintptr(y), uintptr(width), uintptr(height), 0, 0, instance, 0)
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
	proc(user32, "RedrawWindow").Call(hwnd, 0, 0, 0x1|0x4|0x80|0x100)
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
