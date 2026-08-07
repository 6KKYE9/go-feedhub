package feed

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Item 表示一篇 RSS 条目。
type Item struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

// Channel 表示 RSS channel。
type Channel struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	Items       []Item `xml:"item"`
}

// RSS 是 RSS 2.0 根元素。
type RSS struct {
	XMLName xml.Name `xml:"rss"`
	Version string   `xml:"version,attr"`
	Channel Channel  `xml:"channel"`
}

// Feed 是 Atom feed 根元素。
type FeedAtom struct {
	XMLName xml.Name `xml:"feed"`
	Title   string   `xml:"title"`
	Entries []Entry  `xml:"entry"`
}

type Entry struct {
	Title   string `xml:"title"`
	Link    Link   `xml:"link"`
	Summary string `xml:"summary"`
	Updated string `xml:"updated"`
}

type Link struct {
	Href string `xml:"href,attr"`
}

// FetchResult 是抓取后的通用结果。
type FetchResult struct {
	Source  string    `json:"source"`
	Title   string    `json:"title"`
	Items   []Item    `json:"items"`
	Fetched time.Time `json:"fetched"`
	Error   string    `json:"error,omitempty"`
}

// Fetch 抓取一个 RSS/Atom 源。
func Fetch(url string, timeout time.Duration) FetchResult {
	r := FetchResult{Source: url, Fetched: time.Now()}
	client := &http.Client{Timeout: timeout}
	resp, err := client.Get(url)
	if err != nil {
		r.Error = err.Error()
		return r
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		r.Error = err.Error()
		return r
	}

	// 先试 RSS
	var rss RSS
	if err := xml.Unmarshal(data, &rss); err == nil && rss.Channel.Title != "" {
		r.Title = rss.Channel.Title
		r.Items = rss.Channel.Items
		return r
	}

	// 再试 Atom
	var atom FeedAtom
	if err := xml.Unmarshal(data, &atom); err == nil && atom.Title != "" {
		r.Title = atom.Title
		for _, e := range atom.Entries {
			r.Items = append(r.Items, Item{
				Title:       e.Title,
				Link:        e.Link.Href,
				Description: e.Summary,
				PubDate:     e.Updated,
			})
		}
		return r
	}

	r.Error = "无法解析为 RSS 或 Atom"
	return r
}

var _ = fmt.Println
