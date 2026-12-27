package ui

import (
	"fmt"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Junotic/NoScreenSaver/internal/core"
	"github.com/Junotic/NoScreenSaver/internal/platform"
)

func TestHandler(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	h := Handler("k", "127.0.0.1:1", path, func() error { return nil }, func() {}, func() {})
	do := func(method, host, url, body string) int {
		r := httptest.NewRequest(method, url, strings.NewReader(body))
		r.Host = host
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	const ok = "127.0.0.1:1"
	for _, c := range []struct {
		method, host, url, body string
		want                    int
	}{
		{"GET", ok, "/?key=k", "", 200},
		{"GET", ok, "/duck/work?key=k", "", 200},
		{"GET", ok, "/", "", 403},
		{"GET", ok, "/api/state?key=x", "", 403},
		{"GET", "evil.example", "/?key=k", "", 403},
		{"POST", ok, "/api/save?key=k", `{"settings":{"workStart":"19:00"}}`, 400},
		{"POST", ok, "/api/save?key=k", `not json`, 400},
	} {
		if got := do(c.method, c.host, c.url, c.body); got != c.want {
			t.Errorf("%s %s %s: %d, want %d", c.method, c.host, c.url, got, c.want)
		}
	}
	if s, err := core.Load(path); err != nil || s.WorkStart != "09:00" {
		t.Error("잘못된 요청이 설정을 바꿨다", s, err)
	}
	// 자동 실행 값은 현재 그대로 보내 이 PC의 설정을 건드리지 않는다.
	body := fmt.Sprintf(`{"settings":{"workStart":"08:30","lunchStart":"12:00","lunchEnd":"13:00","workEnd":"17:30","workDays":[1,2],"idleMinutes":3,"saver":"duck"},"autoStart":%v}`, platform.AutoStart())
	if got := do("POST", ok, "/api/save?key=k", body); got != 200 {
		t.Fatal("저장 실패", got)
	}
	if s, err := core.Load(path); err != nil || s.WorkStart != "08:30" || s.IdleMinutes != 3 || len(s.WorkDays) != 2 {
		t.Error("저장한 값이 다르다", s, err)
	}
}
