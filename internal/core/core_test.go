package core

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func at(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04:05", s, time.Local)
	if err != nil {
		panic(err)
	}
	return t
}

func TestPhaseBoundaries(t *testing.T) {
	// 2026-12-28은 월요일
	for c, want := range map[string]Phase{
		"00:00:00": OffHours, "08:59:59": OffHours, "09:00:00": Work, "11:59:59": Work,
		"12:00:00": Lunch, "12:59:59": Lunch, "13:00:00": Work, "17:59:59": Work, "18:00:00": OffHours,
	} {
		if got := PhaseAt(at("2026-12-28 "+c), Defaults()); got != want {
			t.Errorf("%s: got %v want %v", c, got, want)
		}
	}
	if PhaseAt(at("2026-12-27 10:00:00"), Defaults()) != OffHours {
		t.Error("일요일은 휴무여야 한다")
	}
}

func TestNextChange(t *testing.T) {
	for now, want := range map[string]string{
		"2026-12-28 08:00:00": "2026-12-28 09:00:00",
		"2026-12-28 09:00:00": "2026-12-28 12:00:00",
		"2026-12-28 12:30:00": "2026-12-28 13:00:00",
		"2026-12-28 13:00:00": "2026-12-28 18:00:00",
		"2027-01-01 18:00:00": "2027-01-04 09:00:00", // 금요일 퇴근 -> 월요일 출근
	} {
		got, ok := NextChange(at(now), Defaults())
		if !ok || !got.Equal(at(want)) {
			t.Errorf("%s: got %v want %s", now, got, want)
		}
	}
	one := Defaults()
	one.WorkDays = []int{1}
	if got, ok := NextChange(at("2026-12-28 18:00:00"), one); !ok || !got.Equal(at("2027-01-04 09:00:00")) {
		t.Errorf("주 1일 근무: %v %v", got, ok)
	}
	none := Defaults()
	none.WorkDays = nil
	if _, ok := NextChange(at("2026-12-28 10:00:00"), none); ok {
		t.Error("근무 요일이 없으면 전환도 없다")
	}
}

func TestValidate(t *testing.T) {
	bad := []func(*Settings){
		func(s *Settings) { s.LunchStart = "08:00" },
		func(s *Settings) { s.WorkEnd = s.LunchEnd },
		func(s *Settings) { s.WorkStart = "9:00" },
		func(s *Settings) { s.WorkStart = "25:00" },
		func(s *Settings) { s.WorkStart = "0a:00" },
		func(s *Settings) { s.IdleMinutes = 0 },
		func(s *Settings) { s.WorkDays = []int{1, 1} },
		func(s *Settings) { s.WorkDays = []int{7} },
		func(s *Settings) { s.Saver = `..\evil.scr` },
	}
	for i, f := range bad {
		s := Defaults()
		f(&s)
		if s.Validate() == nil {
			t.Errorf("%d번 잘못된 설정이 통과했다", i)
		}
	}
	if err := Defaults().Validate(); err != nil {
		t.Error(err)
	}
}

func TestResolve(t *testing.T) {
	cases := []struct {
		p              Phase
		o              OverrideKind
		locked, policy bool
		want           Mode
	}{
		{Work, Auto, false, false, Block}, {Lunch, Auto, false, false, Allow}, {OffHours, Auto, false, false, Allow},
		{OffHours, Awake, false, false, Block}, {Work, Holiday, false, false, Allow},
		{Work, Awake, true, false, Rest}, {Work, Auto, false, true, Rest},
	}
	for _, c := range cases {
		if got := Resolve(c.p, c.o, c.locked, c.policy); got != c.want {
			t.Errorf("%+v: got %v", c, got)
		}
	}
	now := at("2026-12-28 10:00:00")
	o := Override{Awake, now.Add(time.Hour)}
	if o.At(now) != Awake || o.At(now.Add(time.Hour)) != Auto {
		t.Error("수동 전환 만료")
	}
}

func TestShouldStart(t *testing.T) {
	m := time.Minute
	if ShouldStart(Allow, 40*m, 1*m, 2, false) {
		t.Error("점심 진입 직후에는 뜨지 않아야 한다")
	}
	if !ShouldStart(Allow, 40*m, 2*m, 2, false) {
		t.Error("기준 시간이 지나면 떠야 한다")
	}
	if ShouldStart(Allow, 40*m, 40*m, 2, true) || ShouldStart(Block, 40*m, 40*m, 2, false) || ShouldStart(Rest, 40*m, 40*m, 2, false) {
		t.Error("동영상, 업무, 잠금 중에는 뜨지 않아야 한다")
	}
}

func TestLoadSave(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "settings.json")
	if s, err := Load(p); err != nil || s.WorkStart != "09:00" {
		t.Fatal(s, err)
	}
	s := Defaults()
	s.WorkStart = "08:30"
	for range 2 { // 덮어쓰기도 확인
		if err := Save(p, s); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := Load(p); err != nil || got.WorkStart != "08:30" {
		t.Fatal(got, err)
	}
	_ = os.WriteFile(p, []byte("{오리"), 0o600)
	if got, err := Load(p); err == nil || got.WorkStart != "09:00" {
		t.Fatal("손상된 파일은 기본값과 오류를 줘야 한다")
	}
	if _, err := os.Stat(p + ".bad"); err != nil {
		t.Fatal("손상된 파일을 보존해야 한다")
	}
}
