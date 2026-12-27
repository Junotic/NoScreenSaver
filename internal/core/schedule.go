package core

import "time"

type Phase int

const (
	OffHours Phase = iota
	Lunch
	Work
)

func (p Phase) String() string { return [...]string{"off", "lunch", "work"}[p] }

// PhaseAt은 시각 t가 속한 시간대를 준다. 구간은 시작을 포함하고 끝을 제외한다.
func PhaseAt(t time.Time, s Settings) Phase {
	ws, ls, le, we, err := s.marks()
	if err != nil {
		return OffHours
	}
	workday := false
	for _, d := range s.WorkDays {
		workday = workday || d == int(t.Weekday())
	}
	m := t.Hour()*60 + t.Minute()
	switch {
	case !workday || m < ws || m >= we:
		return OffHours
	case m >= ls && m < le:
		return Lunch
	}
	return Work
}

// NextChange는 시간대가 다음으로 바뀌는 시각을 준다. 바뀔 일이 없으면 false.
func NextChange(t time.Time, s Settings) (time.Time, bool) {
	ws, ls, le, we, err := s.marks()
	if err != nil {
		return time.Time{}, false
	}
	now := PhaseAt(t, s)
	for day := 0; day <= 7; day++ {
		for _, m := range []int{ws, ls, le, we} {
			c := time.Date(t.Year(), t.Month(), t.Day()+day, m/60, m%60, 0, 0, t.Location())
			if c.After(t) && PhaseAt(c, s) != now {
				return c, true
			}
		}
	}
	return time.Time{}, false
}

type Mode int

const (
	Rest  Mode = iota // 잠금 상태나 회사 정책 적용 중: 아무것도 하지 않음
	Allow             // 자리를 비우면 화면보호기
	Block             // 화면 유지
)

func (m Mode) String() string { return [...]string{"rest", "allow", "block"}[m] }

type OverrideKind int

const (
	Auto OverrideKind = iota
	Awake
	Holiday
)

// Override는 사용자가 트레이에서 고른 일시 전환이다.
type Override struct {
	Kind  OverrideKind
	Until time.Time
}

func (o Override) At(t time.Time) OverrideKind {
	if o.Kind == Auto || !t.Before(o.Until) {
		return Auto
	}
	return o.Kind
}

func Midnight(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, t.Location())
}

// Resolve는 우선순위대로 모드를 정한다: 잠금/정책 > 수동 전환 > 시간표.
func Resolve(p Phase, o OverrideKind, locked, policy bool) Mode {
	switch {
	case locked || policy:
		return Rest
	case o == Awake:
		return Block
	case o == Holiday:
		return Allow
	case p == Work:
		return Block
	}
	return Allow
}

// ShouldStart는 화면보호기를 시작할지 정한다. sinceAllow 덕분에
// 점심시간이 되는 순간 갑자기 뜨지 않고 항상 기준 시간만큼 기다린다.
func ShouldStart(m Mode, idle, sinceAllow time.Duration, minutes int, busy bool) bool {
	return m == Allow && !busy && min(idle, sinceAllow) >= time.Duration(minutes)*time.Minute
}
