package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectLanguagesFromContentDirectories(t *testing.T) {
	tempDir := t.TempDir()
	for _, dir := range []string{"content/finnish", "content/english", "content/swedish"} {
		if err := os.MkdirAll(filepath.Join(tempDir, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	config := `defaultContentLanguage = "fi"

[languages.en]
label = "English"
contentDir = "content/english"
weight = 2

[languages.fi]
label = "Suomi"
contentDir = "content/finnish"
weight = 1

[languages.sv]
label = "Svenska"
contentDir = "content/swedish"
weight = 3
`
	if err := os.WriteFile(filepath.Join(tempDir, "hugo.toml"), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}

	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(tempDir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })

	languages, err := DetectLanguages()
	if err != nil {
		t.Fatal(err)
	}
	if len(languages) != 3 {
		t.Fatalf("got %d languages, want 3", len(languages))
	}
	if languages[0].Code != "fi" || languages[0].ContentDir != filepath.Clean("content/finnish") || !languages[0].Default {
		t.Fatalf("unexpected first language: %+v", languages[0])
	}
	if languages[1].Code != "en" || languages[2].Code != "sv" {
		t.Fatalf("unexpected language order: %+v", languages)
	}
}

func TestDetectLanguagesFallsBackToSingleContentDirectory(t *testing.T) {
	tempDir := t.TempDir()
	if err := os.Mkdir(filepath.Join(tempDir, "content"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tempDir, "hugo.toml"), []byte(`defaultContentLanguage = "en"`), 0o644); err != nil {
		t.Fatal(err)
	}

	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(tempDir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })

	languages, err := DetectLanguages()
	if err != nil {
		t.Fatal(err)
	}
	if len(languages) != 1 || languages[0].Code != "en" || languages[0].ContentDir != "content" {
		t.Fatalf("unexpected languages: %+v", languages)
	}
}
