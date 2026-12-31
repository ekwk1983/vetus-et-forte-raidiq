package main

import (
	"image"
	"image/png"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"

	"raidiq/internal/companion"
)

func windowText(h uintptr) string {
	buf := make([]uint16, 4096)
	n, _, _ := user32.NewProc("GetWindowTextW").Call(h, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscallString(buf[:n])
}

func syscallString(u []uint16) string {
	r := make([]rune, len(u))
	for i, c := range u {
		r[i] = rune(c)
	}
	return string(r)
}

// The What's new window lists every version and shows the picked one's notes. The window is never shown on
// screen here; with RAIDIQ_SHOT set to a file name it is drawn off screen and saved as a picture.
func TestNotesWindow(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	w := &statusWindow{gold: map[uintptr]bool{}, dim: map[uintptr]bool{}, labels: map[uintptr]string{}, th: newTheme()}
	inst, _, _ := pGetModuleHandle.Call(0)
	font, _, _ := pCreateFont.Call(^uintptr(14), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(utf16("Segoe UI"))))
	w.font = font
	w.createNotes(inst, func(v int) uintptr { return uintptr(v) }, font)
	n := &w.notes
	if n.hwnd == 0 || n.combo == 0 || n.edit == 0 {
		t.Fatalf("window not built: %+v", n)
	}
	defer user32.NewProc("DestroyWindow").Call(n.hwnd)
	sections := []companion.NoteSection{
		{Version: "0.4.4", Text: "- A box to add items on the Upgrades page.\n- A list of the items you added, each with Remove.\n\nWoWSims: no change (e1c20d155a2f)"},
		{Version: "0.4.3", Text: "- Looks for a new version every 15 minutes."},
	}
	w.fillNotes(sections, []string{"RaidIQ 0.4.4 (new)", "RaidIQ 0.4.3 (the version you have)"}, "You have RaidIQ 0.4.3. Press UPDATE NOW in the main window to get 0.4.4.")
	if c, _, _ := pSendMessage.Call(n.combo, 0x0146, 0, 0); c != 2 { // CB_GETCOUNT
		t.Fatalf("the list holds %d versions", c)
	}
	if got := windowText(n.edit); !strings.Contains(got, "A box to add items") || !strings.Contains(got, "Remove.\r\n\r\nWoWSims") {
		t.Errorf("first section: %q", got)
	}
	// Picking the second version shows its notes.
	pSendMessage.Call(n.combo, 0x014E, 1, 0)
	pSendMessage.Call(n.hwnd, wmCommand, uintptr(cmdNotesPick)|1<<16, n.combo)
	if got := windowText(n.edit); got != "- Looks for a new version every 15 minutes." {
		t.Errorf("second section: %q", got)
	}
	if got := windowText(n.info); !strings.Contains(got, "UPDATE NOW") {
		t.Errorf("info line: %q", got)
	}
	if shot := os.Getenv("RAIDIQ_SHOT"); shot != "" {
		pSendMessage.Call(n.combo, 0x014E, 0, 0)
		pSendMessage.Call(n.hwnd, wmCommand, uintptr(cmdNotesPick)|1<<16, n.combo)
		saveWindow(t, n.hwnd, shot)
	}
	// Close hides and never destroys.
	pSendMessage.Call(n.hwnd, wmCommand, uintptr(cmdNotesClose), 0)
	if v, _, _ := user32.NewProc("IsWindowVisible").Call(n.hwnd); v != 0 {
		t.Error("Close left the window on screen")
	}
}

// saveWindow draws a window far off screen, where nobody sees it, and writes what it painted to a PNG.
func saveWindow(t *testing.T, hwnd uintptr, name string) {
	user32.NewProc("SetWindowPos").Call(hwnd, 0, ^uintptr(31999), ^uintptr(31999), 0, 0, 0x1|0x4|0x10) // no size, no z-order, no activate
	pShowWindow.Call(hwnd, swShowNoActivate)
	pRedrawWindow.Call(hwnd, 0, 0, 0x1|0x4|0x80|0x100|0x400)
	for end := time.Now().Add(400 * time.Millisecond); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		var m winMsg
		for {
			if r, _, _ := user32.NewProc("PeekMessageW").Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, 1); r == 0 {
				break
			}
			pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
		}
	}
	var rc [4]int32
	user32.NewProc("GetWindowRect").Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	wd, ht := int(rc[2]-rc[0]), int(rc[3]-rc[1])
	dc, _, _ := user32.NewProc("GetDC").Call(hwnd)
	mem, _, _ := gdi32.NewProc("CreateCompatibleDC").Call(dc)
	bmp, _, _ := gdi32.NewProc("CreateCompatibleBitmap").Call(dc, uintptr(wd), uintptr(ht))
	pSelectObject.Call(mem, bmp)
	user32.NewProc("PrintWindow").Call(hwnd, mem, 2) // PW_RENDERFULLCONTENT
	type bitmapInfoHeader struct {
		Size                         uint32
		Width, Height                int32
		Planes, BitCount             uint16
		Compression, SizeImage       uint32
		XPelsPerMeter, YPelsPerMeter int32
		ClrUsed, ClrImportant        uint32
	}
	bi := bitmapInfoHeader{Width: int32(wd), Height: -int32(ht), Planes: 1, BitCount: 32}
	bi.Size = uint32(unsafe.Sizeof(bi))
	pix := make([]byte, wd*ht*4)
	gdi32.NewProc("GetDIBits").Call(mem, bmp, 0, uintptr(ht), uintptr(unsafe.Pointer(&pix[0])), uintptr(unsafe.Pointer(&bi)), 0)
	img := image.NewRGBA(image.Rect(0, 0, wd, ht))
	for i := 0; i < wd*ht; i++ {
		img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2], img.Pix[i*4+3] = pix[i*4+2], pix[i*4+1], pix[i*4], 255
	}
	f, err := os.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	pShowWindow.Call(hwnd, swHide)
}
