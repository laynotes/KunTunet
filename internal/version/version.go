package version

import (
	"fmt"
	"io"
	"runtime"
)

var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

type BuildInfo struct {
	App     string
	Version string
	Commit  string
	Date    string
	Go      string
}

func Current(app string) BuildInfo {
	return BuildInfo{
		App:     app,
		Version: Version,
		Commit:  Commit,
		Date:    Date,
		Go:      runtime.Version(),
	}
}

func (i BuildInfo) String() string {
	return fmt.Sprintf("%s %s\ncommit: %s\nbuilt: %s\ngo: %s\n", i.App, i.Version, i.Commit, i.Date, i.Go)
}

func Print(w io.Writer, app string) error {
	_, err := io.WriteString(w, Current(app).String())
	return err
}
