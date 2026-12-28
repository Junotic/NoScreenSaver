// Package ui는 설정 창이다. 주소창 없는 창에 페이지를 열고, 창이 닫히면 끝난다.
// 이 PC(localhost)에서만 열리며 매번 새로 만드는 열쇠가 있어야 접근할 수 있다.
package ui

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/Junotic/NoScreenSaver/internal/art"
	"github.com/Junotic/NoScreenSaver/internal/core"
	"github.com/Junotic/NoScreenSaver/internal/i18n"
	"github.com/Junotic/NoScreenSaver/internal/platform"
)

//go:embed index.html
var page []byte

type state struct {
	Settings        core.Settings `json:"settings"`
	AutoStart       bool          `json:"autoStart"`
	Policy          bool          `json:"policy"`
	DisplayOff      int           `json:"displayOff"` // 초. 0은 끄지 않음
	DisplayOffKnown bool          `json:"displayOffKnown"`
	Saver           bool          `json:"saver"`
	SaverKnown      bool          `json:"saverKnown"`
	Warning         string        `json:"warning"` // 언어 파일의 문구 이름
	SystemLang      string        `json:"systemLang"`
	Langs           [][2]string   `json:"langs"` // 코드, 이름
}

// Handler는 시험할 수 있도록 서버와 분리했다. alive는 요청이 올 때마다, bye는 페이지가 닫힐 때 불린다.
func Handler(key, host, path string, alive func(), bye func()) http.Handler {
	mux := http.NewServeMux()
	fail := func(w http.ResponseWriter, err error) {
		// 페이지가 자기 언어로 보여 줄 수 있게 문구 이름과 요일을 준다.
		code, day := "saveFailed", -1
		var p *core.Problem
		if errors.As(err, &p) {
			code, day = p.Code, p.Day
		} else {
			log.Println("설정 저장 실패:", err)
		}
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": code, "day": day})
	}
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	})
	system, langs := i18n.Pick("", platform.Language()), [][2]string{}
	for _, c := range i18n.Codes {
		langs = append(langs, [2]string{c, i18n.Load(c).Name})
	}
	mux.HandleFunc("GET /lang/{code}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write(i18n.Raw(i18n.Pick(r.PathValue("code"), "")))
	})
	for name, s := range map[string]art.Sprite{"work": art.Helmet, "lunch": art.Spoon, "off": art.Tub} {
		b := art.PNG(art.Icon(s, art.None, 4))
		mux.HandleFunc("GET /duck/"+name, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(b)
		})
	}
	mux.HandleFunc("GET /meal/{code}", func(w http.ResponseWriter, r *http.Request) {
		img := art.Meal(r.PathValue("code"), 4)
		if img == nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(art.PNG(img))
	})
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		s, err := core.Load(path)
		off, offKnown := platform.DisplayOff()
		saver, saverKnown := platform.OSSaver()
		st := state{Settings: s, AutoStart: platform.AutoStart(), Policy: platform.PolicyManaged(),
			DisplayOff: int(off.Seconds()), DisplayOffKnown: offKnown, Saver: saver, SaverKnown: saverKnown,
			SystemLang: system, Langs: langs}
		if err != nil {
			log.Println(err)
			st.Warning = "errFile"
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
	mux.HandleFunc("POST /api/ping", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("POST /api/bye", func(w http.ResponseWriter, r *http.Request) { bye() })

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Host 검사는 외부 사이트가 DNS를 바꿔 접근하는 것을 막는다.
		if r.Host != host || subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("key")), []byte(key)) != 1 {
			http.Error(w, "Please open the settings by clicking the duck in the tray.", http.StatusForbidden)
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
func Run(path string, open func(string) error) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	_, port, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		return err
	}
	host := "localhost:" + port
	key := rand.Text()
	var deadline atomic.Int64
	extend := func(d time.Duration) { deadline.Store(time.Now().Add(d).Unix()) }
	extend(3 * time.Minute)
	// 새로고침도 bye를 보내므로 잠깐 기다린다. 다시 열리면 alive가 시간을 늘린다.
	h := Handler(key, host, path, func() { extend(3 * time.Minute) }, func() { extend(4 * time.Second) })
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		for time.Now().Unix() < deadline.Load() {
			time.Sleep(time.Second)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()
	// 브라우저에 따라 localhost를 IPv6로 먼저 찾으므로 같은 포트를 함께 연다. IPv6가 없으면 넘어간다.
	if ln6, err := net.Listen("tcp", "[::1]:"+port); err == nil {
		go srv.Serve(ln6)
	}
	if err := open("http://" + host + "/?key=" + key); err != nil {
		return err
	}
	if err := srv.Serve(ln); err != http.ErrServerClosed {
		return err
	}
	return nil
}
