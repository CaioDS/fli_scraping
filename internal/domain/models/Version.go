package models

type Version struct {
	Version      string
	Darwin_arm64 string
	Darwin_intel string
	Linux_arm64  string
	Linux_x64    string
	Windows      string
}

func (v *Version) ToAttributeObj() map[string]string {
	return map[string]string{
		"version":      v.Version,
		"darwin-arm64": v.Darwin_arm64,
		"darwin-intel": v.Darwin_intel,
		"linux-x64":    v.Linux_x64,
		"linux-arm64":  v.Linux_arm64,
		"windows":      v.Windows,
	}
}