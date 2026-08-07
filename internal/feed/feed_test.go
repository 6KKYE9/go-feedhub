package feed

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFetchRSS(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		w.Write([]byte(`<?xml version="1.0"?>
<rss version="2.0"><channel>
<title>Test Blog</title>
<link>https://example.com</link>
<description>Test</description>
<item><title>Post 1</title><link>https://example.com/1</link><description>desc</description><pubDate>Mon, 01 Jan 2024</pubDate></item>
</channel></rss>`))
	}))
	defer srv.Close()

	r := Fetch(srv.URL, 5*time.Second)
	if r.Error != "" {
		t.Fatal(r.Error)
	}
	if r.Title != "Test Blog" {
		t.Fatalf("标题应为 Test Blog，实际 %s", r.Title)
	}
	if len(r.Items) != 1 || r.Items[0].Title != "Post 1" {
		t.Fatalf("应有 1 篇 Post 1")
	}
}

func TestFetchError(t *testing.T) {
	r := Fetch("http://127.0.0.1:19999", 500*time.Millisecond)
	if r.Error == "" {
		t.Fatal("连不上应报错")
	}
}
