package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"path"
	"regexp"
	"strings"
	"testing"
)

func TestPublishedAssets(t *testing.T) {
	_, files := buildPages(t)
	legacy := make(map[string][]byte)
	for name, data := range files {
		if path.Ext(name) != ".html" {
			legacy[name] = data
		}
	}
	fingerprintAssets(files)
	for name, data := range legacy {
		if !bytes.Equal(files[name], data) {
			t.Errorf("changed compatibility URL %s", name)
		}
	}
	if !bytes.Contains(files["_headers"], []byte("/assets/*\n  Cache-Control: public, max-age=31536000, immutable")) {
		t.Fatal("missing cache policy")
	}

	// Check the URLs in the final HTML and CSS, including font preloads.
	refs := regexp.MustCompile(`(?:src=|href=|url\()"/([^"]+\.(?:css|js|svg|woff2))"`)
	for name, data := range files {
		if path.Ext(name) != ".html" && !(strings.HasPrefix(name, "assets/") && path.Ext(name) == ".css") {
			continue
		}
		for _, match := range refs.FindAllSubmatch(data, -1) {
			key := string(match[1])
			content := files[key]
			hash := sha256.Sum256(content)
			if len(content) == 0 || key != fmt.Sprintf("assets/%x/%s", hash[:12], path.Base(key)) {
				t.Fatalf("%s references missing or unversioned asset %s", name, key)
			}
		}
	}
	if !bytes.Contains(files["index.html"], []byte(`src="/assets/`)) {
		t.Fatal("no versioned scripts")
	}
}

func TestFontChangesInvalidateStylesheet(t *testing.T) {
	build := func(font string) []byte {
		files := map[string][]byte{
			"fonts/face.woff2": []byte(font),
			"styles.css":       []byte(`src:url("/fonts/face.woff2")`),
			"index.html":       []byte(`<link href="/styles.css">`),
		}
		fingerprintAssets(files)
		return files["index.html"]
	}
	if !bytes.Equal(build("A"), build("A")) || bytes.Equal(build("A"), build("B")) {
		t.Fatal("stylesheet URL should change exactly when its dependencies do")
	}
}
