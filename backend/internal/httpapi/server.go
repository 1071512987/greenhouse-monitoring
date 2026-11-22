package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"greenhouse-monitoring/internal/agent"
	"greenhouse-monitoring/internal/domain"
	"greenhouse-monitoring/internal/store"
)

type server struct {
	store       *store.Store
	engine      agent.Engine
	frontendDir string
}

func NewServer(frontendDir string, st *store.Store) http.Handler {
	s := &server{store: st, engine: agent.NewRuleEngine(), frontendDir: frontendDir}
	assistantURL := os.Getenv("ASSISTANT_API_URL")
	if assistantURL == "" {
		assistantURL = "http://211.69.141.64:8089/api/v1"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/phenotype/predict", newPhenotypeHandler())
	mux.HandleFunc("GET /api/health", s.health)
	mux.HandleFunc("GET /api/dashboard", s.dashboard)
	mux.HandleFunc("GET /api/sensors", s.sensors)
	mux.HandleFunc("GET /api/sensors/{id}/measurements", s.sensorMeasurements)
	mux.HandleFunc("GET /api/sensors/{id}/export", s.exportSensor)
	mux.HandleFunc("GET /api/agent/runs", s.agentRuns)
	mux.HandleFunc("POST /api/agent/runs", s.createAgentRun)
	mux.Handle("/api/assistant/", newAssistantProxy(assistantURL, os.Getenv("ASSISTANT_API_KEY")))
	mux.HandleFunc("/", s.frontend)
	return cors(mux)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (s *server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "greenhouse-api"})
}
func (s *server) dashboard(w http.ResponseWriter, r *http.Request) {
	result, err := s.store.LiveDashboard(r.URL.Query().Get("device"))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "读取真实看板数据失败"})
		return
	}
	writeJSON(w, http.StatusOK, result)
}
func (s *server) sensors(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Sensors())
}

func (s *server) sensorMeasurements(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	page := atoiDefault(r.URL.Query().Get("page"), 1)
	pageSize := atoiDefault(r.URL.Query().Get("pageSize"), 288)
	start, end := r.URL.Query().Get("start"), r.URL.Query().Get("end")
	for _, v := range []string{start, end} {
		if v != "" {
			if _, err := time.Parse("2006-01-02 15:04:05", v); err != nil {
				writeJSON(w, 400, map[string]string{"error": "时间格式无效"})
				return
			}
		}
	}
	if start != "" && end != "" && start > end {
		writeJSON(w, 400, map[string]string{"error": "开始时间不能晚于结束时间"})
		return
	}
	result, err := s.store.MeasurementPoints(id, r.URL.Query().Get("metric"), page, pageSize, start, end)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "读取测量数据失败"})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func atoiDefault(value string, fallback int) int {
	if n, err := strconv.Atoi(value); err == nil {
		return n
	}
	return fallback
}
func (s *server) agentRuns(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Runs())
}

func (s *server) createAgentRun(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var req domain.AgentRunRequest
	decoder := json.NewDecoder(io.LimitReader(r.Body, 4<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求数据格式无效"})
		return
	}
	if strings.TrimSpace(req.SourceName) == "" {
		req.SourceName = "在线数据"
	}
	if len(req.Observations) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "至少需要一条温室观测记录"})
		return
	}
	if len(req.Observations) > 5000 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "单次最多导入 5000 条记录"})
		return
	}
	run := s.engine.Execute(req)
	s.store.SaveRun(run)
	writeJSON(w, http.StatusCreated, run)
}

func (s *server) frontend(w http.ResponseWriter, r *http.Request) {
	if s.frontendDir == "" {
		http.NotFound(w, r)
		return
	}
	clean := filepath.Clean(strings.TrimPrefix(r.URL.Path, "/"))
	if clean == "." {
		clean = "index.html"
	}
	path := filepath.Join(s.frontendDir, clean)
	if info, err := os.Stat(path); err != nil || info.IsDir() {
		path = filepath.Join(s.frontendDir, "index.html")
	}
	http.ServeFile(w, r, path)
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
