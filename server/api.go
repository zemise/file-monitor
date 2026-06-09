package server

import (
	"encoding/json"
	"net/http"
)

type APIHandler struct {
	monitor *Monitor
}

func NewAPIHandler() *APIHandler {
	m := NewMonitor()
	sources, dest := LoadConfig()
	if len(sources) > 0 && dest != "" {
		m.SetPaths(sources, dest)
	}
	return &APIHandler{monitor: m}
}

func (h *APIHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	switch r.URL.Path {
	case "/api/config":
		if r.Method == "POST" {
			h.handleSetConfig(w, r)
		} else {
			h.handleGetConfig(w, r)
		}
	case "/api/monitor/start":
		h.handleStart(w, r)
	case "/api/monitor/stop":
		h.handleStop(w, r)
	case "/api/status":
		h.handleStatus(w, r)
	case "/api/logs":
		h.handleLogs(w, r)
	case "/api/select-file":
		h.handleSelectFile(w, r)
	case "/api/select-files":
		h.handleSelectFiles(w, r)
	case "/api/select-folder":
		h.handleSelectFolder(w, r)
	case "/api/version":
		h.handleVersion(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (h *APIHandler) handleSetConfig(w http.ResponseWriter, r *http.Request) {
	var cfg struct {
		SourcePaths []string `json:"sourcePaths"`
		DestDir     string   `json:"destDir"`
	}
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		writeJSON(w, map[string]string{"error": "无效的请求数据"})
		return
	}
	h.monitor.SetPaths(cfg.SourcePaths, cfg.DestDir)
	SaveConfig(cfg.SourcePaths, cfg.DestDir)
	writeJSON(w, map[string]string{"status": "ok"})
}

func (h *APIHandler) handleGetConfig(w http.ResponseWriter, r *http.Request) {
	sources, dest := h.monitor.GetConfig()
	writeJSON(w, map[string]interface{}{
		"sourcePaths": sources,
		"destDir":     dest,
	})
}

func (h *APIHandler) handleStart(w http.ResponseWriter, r *http.Request) {
	if err := h.monitor.Start(); err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]string{"status": "ok"})
}

func (h *APIHandler) handleStop(w http.ResponseWriter, r *http.Request) {
	h.monitor.Stop()
	writeJSON(w, map[string]string{"status": "ok"})
}

func (h *APIHandler) handleStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, h.monitor.GetStatus())
}

func (h *APIHandler) handleLogs(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, h.monitor.GetLogs())
}

func (h *APIHandler) handleSelectFile(w http.ResponseWriter, r *http.Request) {
	path := openFileDialog()
	writeJSON(w, map[string]string{"path": path})
}

func (h *APIHandler) handleSelectFiles(w http.ResponseWriter, r *http.Request) {
	paths := openFilesDialog()
	if paths == nil {
		paths = []string{}
	}
	writeJSON(w, map[string]interface{}{"paths": paths})
}

func (h *APIHandler) handleSelectFolder(w http.ResponseWriter, r *http.Request) {
	path := openFolderDialog()
	writeJSON(w, map[string]string{"path": path})
}

func (h *APIHandler) handleVersion(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]string{
		"version":   Version,
		"buildTime": BuildTime,
	})
}

func writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
