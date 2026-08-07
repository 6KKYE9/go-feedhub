package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"go-feedhub/internal/feed"
)

func run() error {
	urls := flag.String("urls", "", "RSS 源 URL，逗号分隔")
	flag.Parse()

	if *urls == "" {
		return fmt.Errorf("请用 -urls 指定 RSS 源")
	}

	for _, u := range strings.Split(*urls, ",") {
		u = strings.TrimSpace(u)
		if u == "" {
			continue
		}
		r := feed.Fetch(u, 10*time.Second)
		if r.Error != "" {
			fmt.Printf("%s: 错误 %s\n", u, r.Error)
			continue
		}
		fmt.Printf("=== %s (%d 篇) ===\n", r.Title, len(r.Items))
		for _, item := range r.Items {
			fmt.Printf("  %s\n", item.Title)
			if item.Link != "" {
				fmt.Printf("    %s\n", item.Link)
			}
			if item.PubDate != "" {
				fmt.Printf("    %s\n", item.PubDate)
			}
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}
