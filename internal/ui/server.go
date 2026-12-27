// Package ui는 설정 창이다. 기본 브라우저에 페이지를 열고, 페이지가 닫히면 끝난다.
// 이 PC(127.0.0.1)에서만 열리며 매번 새로 만드는 열쇠가 있어야 접근할 수 있다.
package ui

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"net"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/Junotic/NoScreenSaver/internal/art"
	"github.com/Junotic/NoScreenSaver/internal/core"
	"github.com/Junotic/NoScreenSaver/internal/platform"
)

//go:embed index.html
var page []byte

type state struct {
	Settings   core.Settings `json:"settings"`
	AutoStart  bool          `json:"autoStart"`
	Savers     []string      `json:"savers"`
	DuckSaver  bool          `json:"duckSaver"`
	CanLock    bool          `json:"canLock"`
	Policy     bool          `json:"policy"`
	IdleKnown  bool          `json:"idleKnown"`
	DisplayOff int           `json:"displayOff"` // 초
	Warning    string        `json:"warning"`
}

// Handler는 시험할 수 있도록 서버와 분리했다. alive는 요청이 올 때마다, bye는 페이지가 닫힐 때 불린다.
func Handler(key, host, path string, preview func() error, alive func(), bye func()) http.Handler {
	mux := http.NewServeMux()
	fail := func(w http.ResponseWriter, err error) {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
	}
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	})
	for name, s := range map[string]art.Sprite{"work": art.Helmet, "lunch": art.Spoon, "off": art.Tub} {
		b := art.PNG(art.Icon(s, art.None, 4))
		mux.HandleFunc("GET /duck/"+name, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(b)
		})
	}
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		s, err := core.Load(path)
		_, known := platform.Idle()
		st := state{Settings: s, AutoStart: platform.AutoStart(), Savers: platform.SystemSavers(),
			DuckSaver: platform.DuckSaver, CanLock: platform.CanLock, Policy: platform.PolicyManaged(),
			IdleKnown: known, DisplayOff: int(platform.DisplayOff().Seconds())}
		if err != nil {
			st.Warning = err.Error()
		}
		_ = json.NewEncoder(w).Encode(st)
	})
	mux.HandleFunc("POST /api/save", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Settings  core.Settings `json:"settings"`
			AutoStart bool          `json:"autoStart"`
		}
		err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&in)
		if err == nil {
			err = core.Save(path, in.Settings)
		}
		if err == nil && in.AutoStart != platform.AutoStart() {
			err = platform.SetAutoStart(in.AutoStart)
		}
		if err != nil {
			fail(w, err)
			return
		}
		_, _ = w.Write([]byte("{}"))
	})
	mux.HandleFunc("POST /api/preview", func(w http.ResponseWriter, r *http.Request) {
		if err := preview(); err != nil {
			fail(w, err)
			return
		}
		_, _ = w.Write([]byte("{}"))
	})
	mux.HandleFunc("POST /api/ping", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("POST /api/bye", func(w http.ResponseWriter, r *http.Request) { bye() })

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Host 검사는 외부 사이트가 DNS를 바꿔 접근하는 것을 막는다.
		if r.Host != host || subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("key")), []byte(key)) != 1 {
			http.Error(w, "이 주소로는 열 수 없습니다. 트레이의 오리를 눌러 설정을 열어 주세요.", http.StatusForbidden)
			return
		}
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; frame-ancestors 'none'")
		alive()
		mux.ServeHTTP(w, r)
	})
}

// Run은 페이지가 닫힐 때까지 돌아오지 않는다.
func Run(path string, preview func() error, open func(string) error) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	key := rand.Text()
	var deadline atomic.Int64
	extend := func(d time.Duration) { deadline.Store(time.Now().Add(d).Unix()) }
	extend(3 * time.Minute)
	// 새로고침도 bye를 보내므로 잠깐 기다린다. 다시 열리면 alive가 시간을 늘린다.
	h := Handler(key, ln.Addr().String(), path, preview, func() { extend(3 * time.Minute) }, func() { extend(4 * time.Second) })
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		for time.Now().Unix() < deadline.Load() {
			time.Sleep(time.Second)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()
	if err := open("http://" + ln.Addr().String() + "/?key=" + key); err != nil {
		return err
	}
	if err := srv.Serve(ln); err != http.ErrServerClosed {
		return err
	}
	return nil
}
