package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCreatePreviewCopiesMediaToContentPaths(t *testing.T) {
	frontend := t.TempDir()
	dist := filepath.Join(frontend, "dist")
	testData := filepath.Join(frontend, "testdaten")
	media := filepath.Join(testData, "media")

	files := map[string]string{
		filepath.Join(dist, "index.html"):                "<html></html>",
		filepath.Join(dist, "programmheft.js"):           "app",
		filepath.Join(dist, "assets", "template.svg"):    "<svg></svg>",
		filepath.Join(testData, "content.json"):          `{"Path":"media/poster.png"}`,
		filepath.Join(media, "poster.png"):               "image",
		filepath.Join(media, "nested", "photo.png"):      "photo",
		filepath.Join(frontend, "vorschau", "stale.txt"): "stale",
	}
	for path, content := range files {
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	if err := createPreview(frontend, dist); err != nil {
		t.Fatal(err)
	}

	for _, relative := range []string{
		"index.html",
		"programmheft.js",
		filepath.Join("assets", "template.svg"),
		"content.json",
		filepath.Join("media", "poster.png"),
		filepath.Join("media", "nested", "photo.png"),
	} {
		if _, err := os.Stat(filepath.Join(frontend, "vorschau", relative)); err != nil {
			t.Errorf("expected preview file %q: %v", relative, err)
		}
	}
	if _, err := os.Stat(filepath.Join(frontend, "vorschau", "stale.txt")); !os.IsNotExist(err) {
		t.Errorf("expected stale preview file to be removed, got error %v", err)
	}
}
