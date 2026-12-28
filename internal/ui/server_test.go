package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Junotic/NoScreenSaver/internal/core"
	"github.com/Junotic/NoScreenSaver/internal/i18n"
	"github.com/Junotic/NoScreenSaver/internal/platform"
)

func TestHandler(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	h := Handler("k", "localhost:1", path, func() {}, func() {})
	do := func(method, host, url, body string) int {
		r := httptest.NewRequest(method, url, strings.NewReader(body))
		r.Host = host
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	const ok = "localhost:1"
	for _, c := range []struct {
		method, host, url, body string
		want                    int
	}{
		{"GET", ok, "/?key=k", "", 200},
		{"GET", ok, "/duck/work?key=k", "", 200},
		{"GET", ok, "/lang/tlh?key=k", "", 200},
		{"GET", ok, "/meal/xx?key=k", "", 404},
		{"GET", ok, "/", "", 403},
		{"GET", ok, "/api/state?key=x", "", 403},
		{"GET", "evil.example", "/?key=k", "", 403},
		{"POST", ok, "/api/save?key=k", `{"settings":{"days":[{"on":true,"start":"19:00","end":"09:00"}]}}`, 400},
		{"POST", ok, "/api/save?key=k", `not json`, 400},
	} {
		if got := do(c.method, c.host, c.url, c.body); got != c.want {
			t.Errorf("%s %s %s: %d, want %d", c.method, c.host, c.url, got, c.want)
		}
	}
	for _, c := range i18n.Codes { // 언어마다 테마 그림이 있어야 한다
		if got := do("GET", ok, "/meal/"+c+"?key=k", ""); got != 200 {
			t.Error("테마 그림 없음:", c)
		}
	}
	if s, err := core.Load(path); err != nil || s != core.Defaults() {
		t.Error("잘못된 요청이 설정을 바꿨다", s, err)
	}
	// 자동 실행 값은 현재 그대로 보내 이 PC의 설정을 건드리지 않는다.
	want := core.Defaults()
	want.Days[6] = core.Day{On: true, Start: "09:30", End: "14:00"}
	body, _ := json.Marshal(map[string]any{"settings": want, "autoStart": platform.AutoStart()})
	if got := do("POST", ok, "/api/save?key=k", string(body)); got != 200 {
		t.Fatal("저장 실패", got)
	}
	if s, err := core.Load(path); err != nil || s != want {
		t.Error("저장한 값이 다르다", s, err)
	}
}

// 실제 서버를 띄워 localhost로 열리는지, 페이지가 닫히면 끝나는지 본다.
func TestRunOnLocalhost(t *testing.T) {
	client := &http.Client{Timeout: 5 * time.Second}
	defer client.CloseIdleConnections()
	err := Run(filepath.Join(t.TempDir(), "settings.json"), func(u string) error {
		if !strings.HasPrefix(u, "http://localhost:") {
			t.Error("주소가 localhost가 아니다:", u)
		}
		go func() {
			for _, c := range []struct {
				url  string
				want int
			}{{u, 200}, {strings.Replace(u, "localhost", "127.0.0.1", 1), 403}} {
				r, err := client.Get(c.url)
				if err != nil {
					t.Error(err)
					continue
				}
				r.Body.Close()
				if r.StatusCode != c.want {
					t.Errorf("%s: %d, want %d", c.url, r.StatusCode, c.want)
				}
			}
			if r, err := client.Post(strings.Replace(u, "/?", "/api/bye?", 1), "", nil); err == nil {
				r.Body.Close()
			}
		}()
		return nil
	})
	if err != nil {
		t.Error(err)
	}
}
