package buildinfo

// These values are overridden at build time with -ldflags -X. The defaults
// apply to `go run` and test binaries that do not pass release metadata.
var (
	Version   = "dev"
	Commit    = "none"
	BuildDate = "unknown"
)

// Info is the local build identity exposed to the UI. It is intentionally
// display-only: rpgdeck does not check for updates or contact a version service.
type Info struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildDate string `json:"buildDate"`
}

func Current() Info {
	return Info{
		Version:   Version,
		Commit:    Commit,
		BuildDate: BuildDate,
	}
}
