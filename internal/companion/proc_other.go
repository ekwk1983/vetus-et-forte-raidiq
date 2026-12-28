//go:build !windows

package companion

func GameRunning() bool { return false }
func LowerPriority()    {}
