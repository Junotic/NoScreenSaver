// Package core는 시간표와 동작 규칙만 다룬다. OS 호출과 현재 시각 읽기는 하지 않는다.
package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Day는 하루의 근무 시간이다. 쉬는 날에도 시각을 보관해 다시 켰을 때 되살린다.
type Day struct {
	On         bool   `json:"on"`
	Start      string `json:"start"`
	End        string `json:"end"`
	Lunch      bool   `json:"lunch"`
	LunchStart string `json:"lunchStart"`
	LunchEnd   string `json:"lunchEnd"`
}

type Settings struct {
	Days  [7]Day `json:"days"`            // 0=일 ... 6=토
	Lang  string `json:"lang,omitempty"`  // 비어 있으면 시스템 언어
	Theme string `json:"theme,omitempty"` // 비어 있으면 기본 테마
	// 직접 골라 저장한 적이 있는 언어들(쉼표로 구분). 그 언어의 테마를 어느 언어에서나 쓸 수 있다.
	Unlocked string `json:"unlocked,omitempty"`
}

// NorthKorean을 고르면 점심시간이 없다(이스터에그). 저장한 점심시간은 남아 있어 언어를 바꾸면 되살아난다.
const NorthKorean = "ko-KP"

// day는 실제로 적용되는 그날의 시간표다.
func (s Settings) day(i int) Day {
	d := s.Days[i]
	if s.Lang == NorthKorean {
		d.Lunch = false
	}
	return d
}

// Problem은 사용자에게 보여 줄 오류다. Code는 언어 파일의 문구 이름이다.
type Problem struct {
	Code string
	Day  int // 0=일. 요일과 상관없으면 -1
	Err  error
}

func (p *Problem) Error() string { return fmt.Sprintf("%s (요일 %d): %v", p.Code, p.Day, p.Err) }
func (p *Problem) Unwrap() error { return p.Err }

var (
	errTime  = errors.New("errTime")
	errOrder = errors.New("errOrder")
	errEnd   = errors.New("errEnd")
)

func Defaults() Settings {
	var s Settings
	for i := range s.Days {
		s.Days[i] = Day{On: i >= 1 && i <= 5, Start: "09:00", End: "18:00", Lunch: true, LunchStart: "12:00", LunchEnd: "13:00"}
	}
	s.Days[6].End, s.Days[6].Lunch = "13:00", false // 토요일을 켜면 오전 근무부터 시작
	return s
}

// ParseClock은 "HH:MM"을 자정부터의 분으로 바꾼다.
func ParseClock(s string) (int, error) {
	bad := fmt.Errorf("%w: %q", errTime, s)
	if len(s) != 5 || s[2] != ':' {
		return 0, bad
	}
	for _, i := range []int{0, 1, 3, 4} {
		if s[i] < '0' || s[i] > '9' {
			return 0, bad
		}
	}
	h := int(s[0]-'0')*10 + int(s[1]-'0')
	m := int(s[3]-'0')*10 + int(s[4]-'0')
	if h > 23 || m > 59 {
		return 0, bad
	}
	return h*60 + m, nil
}

// marks는 그날 시간대가 바뀌는 시각이다: 출근, (점심 시작, 점심 끝), 퇴근.
func (d Day) marks() ([]int, error) {
	list := []string{d.Start, d.End}
	if d.Lunch {
		list = []string{d.Start, d.LunchStart, d.LunchEnd, d.End}
	}
	out := make([]int, len(list))
	for i, c := range list {
		m, err := ParseClock(c)
		if err != nil {
			return nil, err
		}
		if i > 0 && m <= out[i-1] {
			if d.Lunch {
				return nil, errOrder
			}
			return nil, errEnd
		}
		out[i] = m
	}
	return out, nil
}

func (s Settings) Validate() error {
	for i := range s.Days {
		d := s.day(i)
		if !d.On {
			continue
		}
		if _, err := d.marks(); err != nil {
			for _, code := range []error{errTime, errOrder, errEnd} {
				if errors.Is(err, code) {
					return &Problem{Code: code.Error(), Day: i, Err: err}
				}
			}
			return err
		}
	}
	return nil
}

// Load는 설정을 읽는다. 파일이 없으면 기본값을 준다.
// 내용이 잘못됐으면 .bad로 보존하고 기본값과 오류를 함께 준다.
func Load(path string) (Settings, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Defaults(), nil
	}
	if err != nil {
		return Defaults(), err
	}
	s, err := parse(b)
	if err == nil {
		err = s.Validate()
	}
	if err != nil {
		_ = os.Rename(path, path+".bad")
		return Defaults(), &Problem{Code: "errFile", Day: -1, Err: err}
	}
	return s, nil
}

func parse(b []byte) (Settings, error) {
	var f struct {
		Days                  *[7]Day `json:"days"`
		Lang, Theme, Unlocked string
		// 첫 버전은 모든 요일이 같은 시간표였다.
		WorkStart, LunchStart, LunchEnd, WorkEnd string
		WorkDays                                 []int
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return Settings{}, err
	}
	if f.Days != nil {
		return Settings{Days: *f.Days, Lang: f.Lang, Theme: f.Theme, Unlocked: f.Unlocked}.unlock(), nil
	}
	if f.WorkStart == "" {
		return Settings{}, errors.New("요일별 시간표가 없습니다")
	}
	var s Settings
	for i := range s.Days {
		s.Days[i] = Day{Start: f.WorkStart, End: f.WorkEnd, Lunch: true, LunchStart: f.LunchStart, LunchEnd: f.LunchEnd}
	}
	for _, d := range f.WorkDays {
		if d >= 0 && d < 7 {
			s.Days[d].On = true
		}
	}
	return s, nil
}

func (s Settings) unlock() Settings {
	list := strings.FieldsFunc(s.Unlocked, func(r rune) bool { return r == ',' })
	if s.Lang != "" && !slices.Contains(list, s.Lang) {
		list = append(list, s.Lang)
	}
	s.Unlocked = strings.Join(list, ",")
	if !slices.Contains(list, s.Theme) {
		s.Theme = ""
	}
	return s
}

// Save는 임시 파일에 쓴 뒤 교체한다.
func Save(path string, s Settings) error {
	if err := s.Validate(); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s.unlock(), "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
