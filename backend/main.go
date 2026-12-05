package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"strings"

	"grandstand/sightline"
)

//go:embed all:web
var webFS embed.FS

type apiResponse struct {
	Data *sightline.Result `json:"data,omitempty"`
	Err  string            `json:"error,omitempty"`
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func handleCalculate(w http.ResponseWriter, r *http.Request) {
	var in sightline.Input
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{Err: "请求体不是合法 JSON: " + err.Error()})
		return
	}
	res, err := sightline.Calculate(in)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{Err: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, apiResponse{Data: res})
}

func handlePresets(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"data": sightline.Presets})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/calculate", handleCalculate)
	mux.HandleFunc("GET /api/presets", handlePresets)

	// 嵌入式前端静态资源（生产模式），开发模式由 Vite 代理接管。
	dist, err := fs.Sub(webFS, "web")
	if err != nil {
		log.Fatal(err)
	}
	fileServer := http.FileServer(http.FS(dist))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		// SPA 回退
		if _, err := fs.Stat(dist, strings.TrimPrefix(r.URL.Path, "/")); err != nil {
			r.URL.Path = "/"
		}
		fileServer.ServeHTTP(w, r)
	})

	addr := ":8080"
	log.Printf("看台剖面视线设计工具监听 http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
