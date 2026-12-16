package main

import (
	"html"
	"net/http"
	"os"
	"time"

	webview "github.com/webview/webview_go"
)

const (
	defaultURL     = "http://127.0.0.1:7788"
	enableDevTools = false
	probeTimeout   = 2 * time.Second
)

func reachable(target string) bool {
	client := http.Client{Timeout: probeTimeout}
	resp, err := client.Get(target)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return true
}

func errorPage(target string) string {
	escaped := html.EscapeString(target)
	return `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>dtc</title>
</head>
<body>
<h1>dtc is not running</h1>
<p>dtc is not running at <code>` + escaped + `</code>.</p>
<p>Start it with <code>bin/appctl start</code>.</p>
<p><a href="` + escaped + `">Retry</a></p>
</body>
</html>
`
}

func main() {
	url := os.Getenv("DTC_URL")
	if url == "" {
		url = defaultURL
	}

	w := webview.New(enableDevTools)
	defer w.Destroy()
	w.SetTitle("dtc")
	w.SetSize(1200, 800, webview.HintNone)
	if reachable(url) {
		w.Navigate(url)
	} else {
		w.SetHtml(errorPage(url))
	}
	w.Run()
}
