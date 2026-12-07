package main

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestDesktopAssets(t *testing.T) {
	handler := application.AssetFileServerFS(assets)
	index := httptest.NewRecorder()
	handler.ServeHTTP(index, httptest.NewRequest(http.MethodGet, "/", nil))
	if index.Code != http.StatusOK {
		t.Fatalf("index status: %d", index.Code)
	}
	entrypoints := regexp.MustCompile(`(?:href|component-url|renderer-url)="(/_astro/[^\"]+)"`).FindAllStringSubmatch(index.Body.String(), -1)
	if len(entrypoints) < 3 {
		t.Fatalf("expected stylesheet and Astro island modules in index, found %d", len(entrypoints))
	}
	for _, match := range entrypoints {
		asset := httptest.NewRecorder()
		handler.ServeHTTP(asset, httptest.NewRequest(http.MethodGet, match[1], nil))
		if asset.Code != http.StatusOK || strings.Contains(asset.Header().Get("Content-Type"), "text/html") || asset.Body.Len() == 0 {
			t.Errorf("%s: status=%d content-type=%q bytes=%d", match[1], asset.Code, asset.Header().Get("Content-Type"), asset.Body.Len())
		}
	}
}
