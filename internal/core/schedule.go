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
	d := s.day(int(t.Weekday()))
	v, err := d.marks()
	m := t.Hour()*60 + t.Minute()
	switch {
	case !d.On || err != nil || m < v[0] || m >= v[len(v)-1]:
		return OffHours
	case d.Lunch && m >= v[1] && m < v[2]:
		return Lunch
	}
	return Work
}

// NextChange는 시간대가 다음으로 바뀌는 시각을 준다. 바뀔 일이 없으면 false.
func NextChange(t time.Time, s Settings) (time.Time, bool) {
	now := PhaseAt(t, s)
	for day := 0; day <= 7; day++ {
		date := time.Date(t.Year(), t.Month(), t.Day()+day, 0, 0, 0, 0, t.Location())
		v, err := s.day(int(date.Weekday())).marks()
		if err != nil {
			continue
		}
		for _, m := range v {
			c := time.Date(date.Year(), date.Month(), date.Day(), m/60, m%60, 0, 0, t.Location())
			if c.After(t) && PhaseAt(c, s) != now {
				return c, true
			}
		}
	}
	return time.Time{}, false
}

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

// KeepOn은 지금 화면을 켜 둘지 정한다. 아니면 모든 것을 시스템 설정에 맡긴다.
// 우선순위: 잠금/회사 정책 > 수동 전환 > 시간표.
func KeepOn(p Phase, o OverrideKind, locked, policy bool) bool {
	switch {
	case locked || policy:
		return false
	case o != Auto:
		return o == Awake
	}
	return p == Work
}
