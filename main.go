package main

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"

	"file-monitor/server"

	"github.com/webview/webview_go"
)

func main() {
	// Find an available port
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Fprintf(os.Stderr, "无法分配端口: %v\n", err)
		os.Exit(1)
	}

	api := server.NewAPIHandler()

	// Serve static files from dist/ directory
	exePath, _ := os.Executable()
	exeDir := filepath.Dir(exePath)
	distDir := ""
	for _, d := range []string{
		filepath.Join(exeDir, "..", "Resources", "dist"), // macOS .app bundle
		filepath.Join(exeDir, "dist"),                     // alongside binary
		"dist",                                             // working directory
	} {
		if info, err := os.Stat(d); err == nil && info.IsDir() {
			distDir = d
			break
		}
	}
	if distDir == "" {
		fmt.Fprintf(os.Stderr, "找不到前端资源目录 dist/\n")
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.Handle("/api/", api)

	fs := http.FileServer(http.Dir(distDir))
	mux.Handle("/", fs)

	go http.Serve(listener, mux)

	url := fmt.Sprintf("http://%s", listener.Addr().String())

	w := webview.New(true)
	defer w.Destroy()
	w.SetTitle(fmt.Sprintf("文件监控工具 v%s", server.Version))
	w.SetSize(900, 620, webview.HintNone)
	w.Navigate(url)
	w.Run()
}
