package ui

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"strings"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
	"github.com/chaosforge/disease-qc-metric-diff/internal/notify"
	"github.com/chaosforge/disease-qc-metric-diff/internal/pipeline"
)

//go:embed web/index.html web/app.css web/tokens.css web/app.js
var webFS embed.FS

// Server 是本地核查工作台服务（只监听 127.0.0.1）。
type Server struct {
	Result  *pipeline.Result
	Metrics notify.Metrics
	RunHook func() error
}

// NewServer 构造服务；result 来自 qcdiff run 的产物。
func NewServer(result *pipeline.Result) *Server {
	if result == nil {
		result = &pipeline.Result{Entries: []model.Entry{}}
	}
	return &Server{Result: result}
}

// Handler 返回 HTTP handler。
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	assets, _ := fs.Sub(webFS, "web")
	mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.FS(assets))))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		raw, err := webFS.ReadFile("web/index.html")
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(raw)
	})
	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]interface{}{
			"entries": s.Result.Entries,
			"summary": s.Result.Summary,
			"metrics": s.Metrics,
		})
	})
	mux.HandleFunc("/api/export", func(w http.ResponseWriter, r *http.Request) {
		f := FilterFromQuery(r.URL.Query())
		entries := f.Apply(s.Result.Entries)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Content-Disposition", "attachment; filename=discrepancies-filtered.json")
		_ = json.NewEncoder(w).Encode(entries)
	})
	mux.HandleFunc("/api/confirm", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", 405)
			return
		}
		if os.Getenv("QC_BASE_URL") == "" || os.Getenv("QC_API_TOKEN") == "" {
			writeJSON(w, map[string]interface{}{"confirmed": false, "error": "QC_BASE_URL / QC_API_TOKEN 未配置，拒绝本地假装确认"})
			return
		}
		writeJSON(w, map[string]interface{}{"confirmed": false, "error": "请通过正式台账接口确认（本端点仅做状态核对）"})
	})
	mux.HandleFunc("/api/run", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", 405)
			return
		}
		if s.RunHook == nil {
			writeJSON(w, map[string]interface{}{"ok": false, "error": "未配置执行钩子"})
			return
		}
		if err := s.RunHook(); err != nil {
			writeJSON(w, map[string]interface{}{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, map[string]interface{}{"ok": true})
	})
	return mux
}

// LoadResult 从 run 产物读取结果。
func LoadResult(path string) (*pipeline.Result, error) {
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("缺少 run 产物路径")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var result pipeline.Result
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}
