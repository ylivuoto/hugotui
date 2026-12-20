// Package commands: implements 'hugo list' commands
package commands

import (
	"encoding/csv"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"hugotui/utils"
)

type Post struct {
	Path    string
	Slug    string
	Title   string
	Date    string
	Content string
	Tags    []string
}

// ListHugoPosts implement 'hugo list all' and parse CSV output
func ListHugoPosts(contentDir string) ([]Post, error) {
	// Run Hugo command
	cmd := exec.Command("hugo", "list", "all")
	out, err := cmd.Output()
	if err != nil {
		fmt.Println("Error executing hugo list in: ", cmd.Dir)
		return nil, err
	}

	// Read CSV
	reader := csv.NewReader(strings.NewReader(string(out)))
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	if len(records) < 2 {
		return nil, nil // no data
	}

	// Parse each record and keep only the selected language directory.
	posts := make([]Post, 0, len(records)-1)
	cleanContentDir := filepath.Clean(contentDir)
	for _, row := range records[1:] {
		if len(row) < 4 {
			continue
		}
		cleanPath := filepath.Clean(row[0])
		if contentDir != "" && cleanPath != cleanContentDir && !strings.HasPrefix(cleanPath, cleanContentDir+string(filepath.Separator)) {
			continue
		}

		p := Post{}
		content, _ := utils.ReadFileAsString(cleanPath)
		matter, body := utils.ParseFrontMatter(content)
		p.Tags = append([]string(nil), matter.Tags...)
		p.Content = body
		p.Path = cleanPath
		p.Slug = row[1]
		p.Title = strings.Trim(row[2], `"`)
		p.Date = row[3]
		posts = append(posts, p)
	}

	return posts, nil
}
