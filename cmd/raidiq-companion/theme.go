package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// The look of the companion: a dark panel with gold labels, in the spirit
// of the simulators' own sites. Colours and drawing only; no artwork or
// layout is taken from anyone.
type theme struct {
	back, field, button, pressed, frame uintptr // brushes
	backC, fieldC                       uintptr
	text, goldText, dimText             uintptr
}

var (
	pFrameRect      = user32.NewProc("FrameRect")
	pSetWindowTheme = windows.NewLazySystemDLL("uxtheme.dll").NewProc("SetWindowTheme")
	pDwmSetAttr     = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
)

func newTheme() *theme {
	t := &theme{backC: rgb(24, 26, 33), fieldC: rgb(14, 15, 20),
		text: rgb(232, 234, 240), goldText: rgb(236, 196, 100), dimText: rgb(176, 181, 194)}
	brush := func(c uintptr) uintptr { b, _, _ := pCreateSolidBr.Call(c); return b }
	t.back, t.field = brush(t.backC), brush(t.fieldC)
	t.button, t.pressed, t.frame = brush(rgb(48, 52, 66)), brush(rgb(34, 37, 48)), brush(rgb(128, 112, 66))
	return t
}

// static colours a text control and returns the brush for its background.
func (t *theme) static(dc, color uintptr) uintptr {
	pSetTextColor.Call(dc, color)
	pSetBkColor.Call(dc, t.backC)
	return t.back
}

// edit colours a text field.
func (t *theme) edit(dc uintptr) uintptr {
	pSetTextColor.Call(dc, t.text)
	pSetBkColor.Call(dc, t.fieldC)
	return t.field
}

// drawButton paints an ordinary button: a dark plate with a thin bronze edge.
func (t *theme) drawButton(d *drawItem, font uintptr, label string) {
	fill := t.button
	if d.ItemState&1 != 0 { // ODS_SELECTED
		fill = t.pressed
	}
	pFillRect.Call(d.HDC, uintptr(unsafe.Pointer(&d.Rc)), fill)
	pFrameRect.Call(d.HDC, uintptr(unsafe.Pointer(&d.Rc)), t.frame)
	pSelectObject.Call(d.HDC, font)
	pSetBkMode.Call(d.HDC, 1)
	color := t.text
	if d.ItemState&4 != 0 { // ODS_DISABLED
		color = t.dimText
	}
	pSetTextColor.Call(d.HDC, color)
	pDrawText.Call(d.HDC, uintptr(unsafe.Pointer(utf16(label))), ^uintptr(0), uintptr(unsafe.Pointer(&d.Rc)), 0x1|0x4|0x20)
}

// themeProgress gives the progress bar the theme's colours; the system's
// own style has to be switched off for the bar to take them.
func themeProgress(bar uintptr, t *theme) {
	empty := utf16("")
	pSetWindowTheme.Call(bar, uintptr(unsafe.Pointer(empty)), uintptr(unsafe.Pointer(empty)))
	pSendMessage.Call(bar, 0x0409, 0, rgb(255, 204, 56)) // PBM_SETBARCOLOR
	pSendMessage.Call(bar, 0x2001, 0, rgb(44, 47, 58))   // PBM_SETBKCOLOR
}

// darkTitleBar asks Windows for a dark caption, where it has one.
func darkTitleBar(hwnd uintptr) {
	if pDwmSetAttr.Find() != nil {
		return
	}
	on := uint32(1)
	pDwmSetAttr.Call(hwnd, 20, uintptr(unsafe.Pointer(&on)), 4) // DWMWA_USE_IMMERSIVE_DARK_MODE
}
