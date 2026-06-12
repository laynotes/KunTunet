package version

import "testing"

func TestBuildInfoString(t *testing.T) {
	info := BuildInfo{
		App:     "kuntunet-client",
		Version: "1.2.3",
		Commit:  "abc1234",
		Date:    "2026-06-12T07:00:00Z",
		Go:      "go1.test",
	}

	got := info.String()
	want := "kuntunet-client 1.2.3\ncommit: abc1234\nbuilt: 2026-06-12T07:00:00Z\ngo: go1.test\n"
	if got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

func TestCurrentUsesInjectedPackageValues(t *testing.T) {
	oldVersion, oldCommit, oldDate := Version, Commit, Date
	t.Cleanup(func() {
		Version, Commit, Date = oldVersion, oldCommit, oldDate
	})

	Version = "9.9.9"
	Commit = "deadbee"
	Date = "2026-06-12T08:00:00Z"

	info := Current("kuntunet-server")
	if info.App != "kuntunet-server" {
		t.Fatalf("App = %q, want %q", info.App, "kuntunet-server")
	}
	if info.Version != "9.9.9" {
		t.Fatalf("Version = %q, want %q", info.Version, "9.9.9")
	}
	if info.Commit != "deadbee" {
		t.Fatalf("Commit = %q, want %q", info.Commit, "deadbee")
	}
	if info.Date != "2026-06-12T08:00:00Z" {
		t.Fatalf("Date = %q, want %q", info.Date, "2026-06-12T08:00:00Z")
	}
	if info.Go == "" {
		t.Fatal("Go version is empty")
	}
}
