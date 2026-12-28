module raidiq

go 1.27.0

require (
	fyne.io/systray v1.12.2
	github.com/wowsims/forever v0.0.0
	github.com/yuin/gopher-lua v1.1.2
	golang.org/x/sys v0.51.0
	google.golang.org/protobuf v1.36.12
)

require github.com/godbus/dbus/v5 v5.1.0 // indirect

replace github.com/wowsims/forever => ./engines/wowsims-forever
