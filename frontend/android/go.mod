module github.com/ivanizag/izmac/frontend/android

go 1.26.0

// The emulator is the one of this repository
replace github.com/ivanizag/izmac => ../..

tool (
	golang.org/x/mobile/cmd/gobind
	golang.org/x/mobile/cmd/gomobile
)

require (
	github.com/ivanizag/izmac v0.0.0-00010101000000-000000000000
	golang.org/x/mobile v0.0.0-20261210021432-8278c22f72ca
)

require (
	github.com/ivanizag/iz68000 v1.0.1 // indirect
	github.com/sfiera/multitalk v0.2.0 // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
)
