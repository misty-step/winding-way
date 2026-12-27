package main

import (
	"crypto/sha256"
	"fmt"
	"path"
	"strings"
)

// Keep published URLs for old pages and bookmarks. Only content-addressed
// copies get the year-long cache policy. Hash styles after resolving fonts.
func fingerprintAssets(files map[string][]byte) {
	var html, fonts []string
	publish := func(name string, data []byte) string {
		digest := sha256.Sum256(data)
		url := fmt.Sprintf("assets/%x/%s", digest[:12], path.Base(name))
		files[url] = data
		for _, attr := range []string{"src", "href"} {
			html = append(html, attr+`="/`+name+`"`, attr+`="/`+url+`"`)
		}
		return url
	}
	for name, data := range files {
		if strings.HasPrefix(name, "fonts/") && path.Ext(name) == ".woff2" {
			url := publish(name, data)
			fonts = append(fonts, `url("/`+name+`")`, `url("/`+url+`")`)
		}
	}
	fontURLs := strings.NewReplacer(fonts...)
	for name, data := range files {
		if strings.Contains(name, "/") {
			continue
		}
		switch path.Ext(name) {
		case ".css":
			publish(name, []byte(fontURLs.Replace(string(data))))
		case ".js", ".svg":
			publish(name, data)
		}
	}
	urls := strings.NewReplacer(html...)
	for name, data := range files {
		if path.Ext(name) == ".html" {
			files[name] = []byte(urls.Replace(string(data)))
		}
	}
}
