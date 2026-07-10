package app

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestDefaultPaths(t *testing.T) {
	base := t.TempDir()
	original := DefaultBaseDir
	DefaultBaseDir = func() string { return base }
	t.Cleanup(func() { DefaultBaseDir = original })

	tests := map[string]string{
		"chrome-profile": DefaultProfileDir(),
		"downloads":      DefaultDownloadsDir(),
		"screenshots":    DefaultScreenshotsDir(),
		"dumps":          DefaultDumpsDir(),
	}

	for name, got := range tests {
		want := filepath.Join(base, name)
		if got != want {
			t.Errorf("%s path = %q, want %q", name, got, want)
		}
	}
}

func TestEnsureDirs(t *testing.T) {
	base := filepath.Join(t.TempDir(), "ask-cli")
	original := DefaultBaseDir
	DefaultBaseDir = func() string { return base }
	t.Cleanup(func() { DefaultBaseDir = original })

	if err := EnsureDirs(); err != nil {
		t.Fatalf("EnsureDirs() failed: %v", err)
	}

	for _, dir := range []string{
		base,
		DefaultProfileDir(),
		DefaultDownloadsDir(),
		DefaultScreenshotsDir(),
		DefaultDumpsDir(),
	} {
		info, err := os.Stat(dir)
		if err != nil {
			t.Errorf("Stat(%q) failed: %v", dir, err)
			continue
		}
		if !info.IsDir() {
			t.Errorf("%q is not a directory", dir)
		}
	}
}

func TestNormalizePath(t *testing.T) {
	want := filepath.Join("alpha", "gamma")
	got := NormalizePath(filepath.Join("alpha", "beta", "..", "gamma"))
	if got != want {
		t.Fatalf("NormalizePath() = %q, want %q", got, want)
	}
}

func TestPlatformHelpers(t *testing.T) {
	if IsWindows() != (runtime.GOOS == "windows") {
		t.Errorf("IsWindows() mismatch for GOOS=%s", runtime.GOOS)
	}
	if IsMacOS() != (runtime.GOOS == "darwin") {
		t.Errorf("IsMacOS() mismatch for GOOS=%s", runtime.GOOS)
	}
	if IsLinux() != (runtime.GOOS == "linux") {
		t.Errorf("IsLinux() mismatch for GOOS=%s", runtime.GOOS)
	}
}
