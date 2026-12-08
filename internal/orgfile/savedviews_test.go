package orgfile

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSavedViewsRoundTrip(t *testing.T) {
	dir := t.TempDir()
	// epicorgConfigDir() uses os.UserConfigDir(), which honors $XDG_CONFIG_HOME
	// ahead of $HOME on Linux — overriding only HOME would still hit the
	// real ~/.config/epicorg if XDG_CONFIG_HOME happens to be set (it is in
	// this project's own dev environment), so both must be overridden to
	// keep this test from touching real user config.
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, ".config"))

	views, err := LoadSavedViews()
	if err != nil {
		t.Fatalf("LoadSavedViews: %v", err)
	}
	if len(views) != 0 {
		t.Fatalf("expected no saved views initially, got %v", views)
	}

	want := []SavedView{
		{Name: "Research", PrimaryFile: "a.org", SplitOpen: true, SecondFile: "b.org", SplitRatio: 0.6},
		{Name: "Single file", PrimaryFile: "c.org"},
	}
	if err := SaveSavedViews(want); err != nil {
		t.Fatalf("SaveSavedViews: %v", err)
	}

	got, err := LoadSavedViews()
	if err != nil {
		t.Fatalf("LoadSavedViews: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}

	path, err := savedViewsPath()
	if err != nil {
		t.Fatalf("savedViewsPath: %v", err)
	}
	if _, err := os.Stat(filepath.Dir(path)); err != nil {
		t.Fatalf("expected config dir to exist: %v", err)
	}
}

func TestLoadSavedViewsToleratesCorruptFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, ".config"))

	path, err := savedViewsPath()
	if err != nil {
		t.Fatalf("savedViewsPath: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(path, []byte("not json"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	views, err := LoadSavedViews()
	if err != nil {
		t.Fatalf("LoadSavedViews: %v", err)
	}
	if len(views) != 0 {
		t.Fatalf("expected empty list for corrupt file, got %v", views)
	}
}
