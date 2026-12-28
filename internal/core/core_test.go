package core

import (
	"errors"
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

// 평일은 기본값, 토요일은 09:30~13:00에 점심 없이 근무
func saturday() Settings {
	s := Defaults()
	s.Days[6] = Day{On: true, Start: "09:30", End: "13:00"}
	return s
}

func TestPhase(t *testing.T) {
	// 2026-12-28은 월요일, 2027-01-02는 토요일
	for c, want := range map[string]Phase{
		"2026-12-28 00:00:00": OffHours, "2026-12-28 08:59:59": OffHours, "2026-12-28 09:00:00": Work,
		"2026-12-28 11:59:59": Work, "2026-12-28 12:00:00": Lunch, "2026-12-28 12:59:59": Lunch,
		"2026-12-28 13:00:00": Work, "2026-12-28 17:59:59": Work, "2026-12-28 18:00:00": OffHours,
		"2027-01-02 09:29:59": OffHours, "2027-01-02 09:30:00": Work, "2027-01-02 12:30:00": Work,
		"2027-01-02 13:00:00": OffHours, "2027-01-03 10:00:00": OffHours,
	} {
		if got := PhaseAt(at(c), saturday()); got != want {
			t.Errorf("%s: got %v want %v", c, got, want)
		}
	}
}

func TestNextChange(t *testing.T) {
	for now, want := range map[string]string{
		"2026-12-28 08:00:00": "2026-12-28 09:00:00",
		"2026-12-28 09:00:00": "2026-12-28 12:00:00",
		"2026-12-28 12:30:00": "2026-12-28 13:00:00",
		"2026-12-28 13:00:00": "2026-12-28 18:00:00",
		"2027-01-01 18:00:00": "2027-01-02 09:30:00", // 금요일 퇴근 -> 토요일 출근
		"2027-01-02 09:30:00": "2027-01-02 13:00:00", // 점심이 없으면 퇴근까지
		"2027-01-02 13:00:00": "2027-01-04 09:00:00", // 토요일 퇴근 -> 월요일 출근
	} {
		got, ok := NextChange(at(now), saturday())
		if !ok || !got.Equal(at(want)) {
			t.Errorf("%s: got %v want %s", now, got, want)
		}
	}
	var one Settings
	one.Days[1] = Defaults().Days[1]
	if got, ok := NextChange(at("2026-12-28 18:00:00"), one); !ok || !got.Equal(at("2027-01-04 09:00:00")) {
		t.Errorf("주 1일 근무: %v %v", got, ok)
	}
	if _, ok := NextChange(at("2026-12-28 10:00:00"), Settings{}); ok {
		t.Error("근무하는 날이 없으면 전환도 없다")
	}
}

func TestValidate(t *testing.T) {
	for i, f := range []func(*Day){
		func(d *Day) { d.LunchStart = "08:00" },
		func(d *Day) { d.End = d.LunchEnd },
		func(d *Day) { d.Start = "9:00" },
		func(d *Day) { d.Start = "25:00" },
		func(d *Day) { d.Start = "0a:00" },
		func(d *Day) { d.Lunch = false; d.End = d.Start },
	} {
		s := Defaults()
		f(&s.Days[3])
		var p *Problem
		if err := s.Validate(); !errors.As(err, &p) || p.Day != 3 {
			t.Errorf("%d번 잘못된 설정: %v", i, err)
		}
		s.Days[3].On = false
		if err := s.Validate(); err != nil {
			t.Errorf("쉬는 날의 시각은 막지 않는다: %v", err)
		}
	}
}

func TestKeepOn(t *testing.T) {
	for _, c := range []struct {
		p              Phase
		o              OverrideKind
		locked, policy bool
		want           bool
	}{
		{Work, Auto, false, false, true}, {Lunch, Auto, false, false, false}, {OffHours, Auto, false, false, false},
		{OffHours, Awake, false, false, true}, {Work, Holiday, false, false, false},
		{Work, Awake, true, false, false}, {Work, Auto, false, true, false},
	} {
		if got := KeepOn(c.p, c.o, c.locked, c.policy); got != c.want {
			t.Errorf("%+v: got %v", c, got)
		}
	}
	now := at("2026-12-28 10:00:00")
	o := Override{Awake, now.Add(time.Hour)}
	if o.At(now) != Awake || o.At(now.Add(time.Hour)) != Auto {
		t.Error("수동 전환 만료")
	}
}

func TestLoadSave(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "settings.json")
	if s, err := Load(p); err != nil || s != Defaults() {
		t.Fatal(s, err)
	}
	for range 2 { // 덮어쓰기도 확인
		if err := Save(p, saturday()); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := Load(p); err != nil || got != saturday() {
		t.Fatal(got, err)
	}
	_ = os.WriteFile(p, []byte(`{"workStart":"08:30","lunchStart":"12:00","lunchEnd":"13:00","workEnd":"17:30","workDays":[1,6],"idleMinutes":2,"saver":"duck"}`), 0o600)
	if s, err := Load(p); err != nil || !s.Days[1].On || !s.Days[6].On || s.Days[2].On || s.Days[6].Start != "08:30" || s.Days[6].End != "17:30" {
		t.Fatal("첫 버전 설정을 이어받아야 한다", s, err)
	}
	for _, bad := range []string{"{오리", "{}", `{"days":[]}`[:9]} {
		_ = os.WriteFile(p, []byte(bad), 0o600)
		if got, err := Load(p); err == nil || got != Defaults() {
			t.Fatal("손상된 파일은 기본값과 오류를 줘야 한다", bad)
		}
	}
	if _, err := os.Stat(p + ".bad"); err != nil {
		t.Fatal("손상된 파일을 보존해야 한다")
	}
}

func TestThemeUnlock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.json")
	s := Defaults()
	step := func(lang, theme, wantTheme, wantUnlocked string) {
		t.Helper()
		s.Lang, s.Theme = lang, theme
		if err := Save(path, s); err != nil {
			t.Fatal(err)
		}
		var err error
		if s, err = Load(path); err != nil || s.Lang != lang || s.Theme != wantTheme || s.Unlocked != wantUnlocked {
			t.Errorf("%+v %v", s, err)
		}
	}
	step("", "th", "", "") // 고른 적 없는 언어의 테마는 쓸 수 없다
	step("th", "th", "th", "th")
	step("ko", "th", "th", "th,ko") // 다른 언어로 바꿔도 쓸 수 있다
	step("", "", "", "th,ko")
}

func TestNorthKoreanHasNoLunch(t *testing.T) {
	s, noon := Defaults(), at("2026-12-28 12:30:00")
	s.Lang = NorthKorean
	next, _ := NextChange(noon, s)
	if PhaseAt(noon, s) != Work || next.Hour() != 18 {
		t.Error("점심에도 일해야 한다", PhaseAt(noon, s), next)
	}
	s.Lang = "ko"
	if PhaseAt(noon, s) != Lunch {
		t.Error("언어를 바꾸면 점심시간이 돌아와야 한다")
	}
}
