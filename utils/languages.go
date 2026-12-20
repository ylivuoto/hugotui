package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/pelletier/go-toml"
)

// Language describes one Hugo language and the content directory assigned to it.
type Language struct {
	Code       string
	Label      string
	ContentDir string
	Weight     int64
	Default    bool
}

// DetectLanguages reads Hugo's language configuration and only returns
// languages whose content directories exist. Languages are ordered by weight.
func DetectLanguages() ([]Language, error) {
	tree, err := toml.LoadFile("hugo.toml")
	if err != nil {
		return nil, err
	}

	defaultCode, _ := tree.Get("defaultContentLanguage").(string)
	languagesTree, ok := tree.Get("languages").(*toml.Tree)
	if !ok {
		contentDir, _ := tree.Get("contentDir").(string)
		if contentDir == "" {
			contentDir = "content"
		}
		info, statErr := os.Stat(contentDir)
		if statErr != nil || !info.IsDir() {
			return nil, fmt.Errorf("Hugo content directory %q not found", contentDir)
		}
		if defaultCode == "" {
			defaultCode = "default"
		}
		return []Language{{Code: defaultCode, Label: defaultCode, ContentDir: filepath.Clean(contentDir), Default: true}}, nil
	}

	languages := make([]Language, 0, len(languagesTree.Keys()))
	for _, code := range languagesTree.Keys() {
		languageTree, ok := languagesTree.Get(code).(*toml.Tree)
		if !ok {
			continue
		}

		contentDir, _ := languageTree.Get("contentDir").(string)
		if contentDir == "" {
			contentDir = filepath.Join("content", code)
		}
		info, err := os.Stat(contentDir)
		if err != nil || !info.IsDir() {
			continue
		}

		label, _ := languageTree.Get("label").(string)
		if label == "" {
			label = code
		}

		var weight int64
		switch value := languageTree.Get("weight").(type) {
		case int64:
			weight = value
		case int:
			weight = int64(value)
		}

		languages = append(languages, Language{
			Code:       code,
			Label:      label,
			ContentDir: filepath.Clean(contentDir),
			Weight:     weight,
			Default:    code == defaultCode,
		})
	}

	sort.SliceStable(languages, func(i, j int) bool {
		if languages[i].Weight == languages[j].Weight {
			return languages[i].Code < languages[j].Code
		}
		return languages[i].Weight < languages[j].Weight
	})

	if len(languages) == 0 {
		return nil, fmt.Errorf("no configured Hugo language content directories found")
	}
	return languages, nil
}
