package mythicsim

import (
	"os/exec"
	"syscall"
)

// hide keeps the engine, a console program, from opening a console window
// each time it is started by a program that has none of its own.
func hide(c *exec.Cmd) *exec.Cmd {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	return c
}
