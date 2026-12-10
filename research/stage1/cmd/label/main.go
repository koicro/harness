// label は、cases.yaml の例に持ち主の判断を付けるための、手元のブラウザで使う画面を出す。
//
// 変更前と変更後のコードを左右に並べて見せ、キーボードで判断、理由、タグを付ける。
// 判断は付けるたびに cases.yaml に書き戻す。書き戻すのは判断を変えた例の行だけである。
package main

import (
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/koicro/harness/research/stage1/internal/label"
)

//go:embed web
var web embed.FS

type caseView struct {
	label.Item
	Files []label.FileDiff `json:"files"`
	Error string           `json:"error,omitempty"`
}

type state struct {
	Path     string     `json:"path"`
	Verdicts []string   `json:"verdicts"`
	Tags     []string   `json:"tags"`
	Cases    []caseView `json:"cases"`
}

type server struct {
	casesYAML string
	casesDir  string
	mu        sync.Mutex
}

func (s *server) state() (state, error) {
	items, err := label.Load(s.casesYAML)
	if err != nil {
		return state{}, err
	}
	st := state{Path: s.casesYAML, Verdicts: label.Verdicts, Tags: []string{}}
	tags := map[string]bool{}
	for _, it := range items {
		v := caseView{Item: it}
		files, err := label.Sides(filepath.Join(s.casesDir, it.ID))
		if err != nil {
			v.Error = err.Error()
		}
		v.Files = files
		if v.Files == nil {
			v.Files = []label.FileDiff{}
		}
		for _, t := range it.Owner.Tags {
			tags[t] = true
		}
		st.Cases = append(st.Cases, v)
	}
	for t := range tags {
		st.Tags = append(st.Tags, t)
	}
	sort.Strings(st.Tags)
	return st, nil
}

func (s *server) handleState(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.state()
	if err != nil {
		httpError(w, err, http.StatusInternalServerError)
		return
	}
	writeJSON(w, st)
}

func (s *server) handleLabel(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
		label.Label
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		httpError(w, err, http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := label.Save(s.casesYAML, req.ID, req.Label); err != nil {
		httpError(w, err, http.StatusBadRequest)
		return
	}
	st, err := s.state()
	if err != nil {
		httpError(w, err, http.StatusInternalServerError)
		return
	}
	writeJSON(w, st)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(v)
}

func httpError(w http.ResponseWriter, err error, code int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

// localOnly は、別の名前でこの画面を開かせて判断を読み書きする攻撃(DNS rebinding)を防ぐため、
// 手元の名前で開いた要求だけを通す。待ち受けるアドレスに手元でない名前を指定したときは、その名前も通す。
func localOnly(listenHost string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			h = r.Host
		}
		switch h {
		case "localhost", "127.0.0.1", "::1", listenHost:
			next.ServeHTTP(w, r)
		default:
			httpError(w, errors.New("手元の名前で開いてください"), http.StatusForbidden)
		}
	})
}

// sameOrigin は、ほかのサイトのページから判断を書き換えられないように、書き込みの要求の出どころを確かめる。
func sameOrigin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if o := r.Header.Get("Origin"); o != "" && o != "http://"+r.Host {
			httpError(w, errors.New("別の出どころからの要求"), http.StatusForbidden)
			return
		}
		if r.Header.Get("Content-Type") != "application/json" {
			httpError(w, errors.New("Content-Type は application/json にする"), http.StatusUnsupportedMediaType)
			return
		}
		next(w, r)
	}
}

func main() {
	root := flag.String("root", ".", "段階 1 のディレクトリ。cases.yaml と cases/ を置く")
	file := flag.String("cases", "", "判断を付ける YAML のファイル。既定は <root>/cases.yaml")
	addr := flag.String("addr", "127.0.0.1:8765", "待ち受けるアドレス")
	flag.Parse()
	s := &server{casesYAML: *file, casesDir: filepath.Join(*root, "cases")}
	if s.casesYAML == "" {
		s.casesYAML = filepath.Join(*root, "cases.yaml")
	}
	if _, err := label.Load(s.casesYAML); err != nil {
		fmt.Fprintln(os.Stderr, "label:", err)
		os.Exit(1)
	}
	static, _ := fs.Sub(web, "web")
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(static))
	mux.HandleFunc("GET /api/state", s.handleState)
	mux.HandleFunc("POST /api/label", sameOrigin(s.handleLabel))
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "label:", err)
		os.Exit(1)
	}
	fmt.Printf("%s に判断を付けます。ブラウザで http://%s を開いてください。終えるときは Ctrl+C\n", s.casesYAML, ln.Addr())
	host, _, _ := net.SplitHostPort(*addr)
	log.Fatal(http.Serve(ln, localOnly(host, mux)))
}
