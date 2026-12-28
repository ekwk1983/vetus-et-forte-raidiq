//go:build !windows

package mythicsim

import "os/exec"

func hide(c *exec.Cmd) *exec.Cmd { return c }
