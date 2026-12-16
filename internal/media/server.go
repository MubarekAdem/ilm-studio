package media

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

var baseURL string
var listener net.Listener

func StartServer() (string, error) {
	if baseURL != "" {
		return baseURL, nil
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	listener = ln
	baseURL = fmt.Sprintf("http://%s", ln.Addr().String())

	mux := http.NewServeMux()
	mux.HandleFunc("/stream", handleStream)

	srv := &http.Server{Handler: mux}
	go func() {
		_ = srv.Serve(ln)
	}()
	return baseURL, nil
}

func StopServer() {
	if listener != nil {
		_ = listener.Close()
		listener = nil
		baseURL = ""
	}
}

func GetBaseURL() string {
	return baseURL
}

func handleStream(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Range, Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	rawPath := r.URL.Query().Get("path")
	if rawPath == "" {
		http.Error(w, "Missing path parameter", http.StatusBadRequest)
		return
	}

	f, err := os.Open(rawPath)
	if err != nil {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}
	defer f.Close()

	st, err := f.Stat()
	if err != nil || st.IsDir() {
		http.Error(w, "Invalid file", http.StatusNotFound)
		return
	}

	ext := strings.ToLower(filepath.Ext(rawPath))
	mime := "application/octet-stream"
	switch ext {
	case ".mp3":
		mime = "audio/mpeg"
	case ".wav":
		mime = "audio/wav"
	case ".ogg":
		mime = "audio/ogg"
	case ".m4a", ".aac":
		mime = "audio/mp4"
	case ".flac":
		mime = "audio/flac"
	case ".pdf":
		mime = "application/pdf"
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Accept-Ranges", "bytes")

	http.ServeContent(w, r, filepath.Base(rawPath), st.ModTime(), f)
}
