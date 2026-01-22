package models

type OsVersionType int

const (
	Unknown OsVersionType = iota
	Windows
	MacOS
	Linux
)

func (o OsVersionType) String() string {
	switch o {
	case Windows:
		return "windows"
	case MacOS:
		return "macos"
	case Linux:
		return "linux"
	default:
		return "unknown"
	}
}