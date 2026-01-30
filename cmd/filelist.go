package cmd

import (
	"log"

	"github.com/jchv/go-webview2"
)

func FileList(ready chan<- struct{}) {
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     true,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  "QQ群文件助手",
			Width:  1000,
			Height: 800,
			IconId: 2,
			Center: true,
		},
	})
	if w == nil {
		log.Fatalln("Failed to load webview.")
		close(ready)
	}
	defer cFileist(w, ready)

	w.SetSize(1000, 800, webview2.HintFixed)
	w.Navigate("http://127.0.0.1:37824/")
	w.Run()
}

func cFileist(w webview2.WebView, ready chan<- struct{}) {
	w.Destroy()
	close(ready)
}
