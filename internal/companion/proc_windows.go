package companion

import (
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var gameExes = map[string]bool{"wow.exe": true, "wowclassic.exe": true, "wowt.exe": true, "wowb.exe": true}

// GameRunning looks for a World of Warcraft client in the process list by
// name. It reads the list only and never opens a process.
func GameRunning() bool {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(snap)
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		if gameExes[strings.ToLower(windows.UTF16ToString(e.ExeFile[:]))] {
			return true
		}
	}
	return false
}

// LowerPriority makes this program, and the engine processes it starts, yield to everything else.
func LowerPriority() {
	_ = windows.SetPriorityClass(windows.CurrentProcess(), windows.BELOW_NORMAL_PRIORITY_CLASS)
}
