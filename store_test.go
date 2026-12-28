package store

import (
	"os"
	"testing"
)

type Cat struct {
	Name string
	Big  bool
}

type Settings struct {
	Age          int
	Cats         []Cat
	RandomString string
}

func equal(a, b Settings) bool {
	if a.Age != b.Age {
		return false
	}

	if a.RandomString != b.RandomString {
		return false
	}

	if len(a.Cats) != len(b.Cats) {
		return false
	}

	for i, cat := range a.Cats {
		if cat != b.Cats[i] {
			return false
		}
	}

	return true
}

func TestSaveLoad(t *testing.T) {
	Init("store_test")

	settings := Settings{
		Age: 42,
		Cats: []Cat{
			Cat{"Rudolph", true},
			Cat{"Patrick", false},
			Cat{"Jeremy", true},
		},
		RandomString: "gophers are gonna conquer the world",
	}

	settingsFile := "path/to/preferences.toml"

	err := Save(settingsFile, &settings)
	if err != nil {
		t.Fatalf("failed to save preferences: %s\n", err)
		return
	}

	defer os.Remove(buildPlatformPath(settingsFile))

	var newSettings Settings

	err = Load(settingsFile, &newSettings)
	if err != nil {
		t.Fatalf("failed to load preferences: %s\n", err)
		return
	}

	if !equal(settings, newSettings) {
		t.Fatalf("broken")
	}
}

func TestLoadMissingFile(t *testing.T) {
	previous := applicationName
	defer Init(previous)
	Init("store_test")
	for _, ext := range []string{"toml", "yaml", "json"} {
		t.Run(ext, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("XDG_CONFIG_HOME", dir)
			t.Setenv("APPDATA", dir)
			name := "missing." + ext
			settings := Settings{Age: 42}
			if err := Load(name, &settings); err != nil {
				t.Fatal(err)
			}
			if !equal(settings, Settings{}) {
				t.Errorf("expected empty settings, got %+v", settings)
			}
			if _, err := os.Stat(buildPlatformPath(name)); err != nil {
				t.Fatal(err)
			}
			var saved Settings
			if err := Load(name, &saved); err != nil {
				t.Fatal(err)
			}
			if !equal(saved, Settings{}) {
				t.Errorf("unexpected saved settings: %+v", saved)
			}
		})
	}
}

func TestLoadMissingFileInvalidDestination(t *testing.T) {
	previous := applicationName
	defer Init(previous)
	Init("store_test")
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	for _, dst := range []interface{}{nil, (*Settings)(nil), Settings{}} {
		if err := Load("invalid.toml", dst); err == nil {
			t.Errorf("expected an error for %T", dst)
		}
	}
}
