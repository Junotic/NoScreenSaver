// Package core는 시간표와 동작 규칙만 다룬다. OS 호출과 현재 시각 읽기는 하지 않는다.
package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// SaverDuck은 내장 화면보호기의 이름이다. 그 밖의 값은 OS가 제공하는 보호기 파일 이름이다.
const SaverDuck = "duck"

type Settings struct {
	WorkStart    string `json:"workStart"`
	LunchStart   string `json:"lunchStart"`
	LunchEnd     string `json:"lunchEnd"`
	WorkEnd      string `json:"workEnd"`
	WorkDays     []int  `json:"workDays"` // 0=일 ... 6=토
	IdleMinutes  int    `json:"idleMinutes"`
	Saver        string `json:"saver"`
	LockOnResume bool   `json:"lockOnResume"`
}

func Defaults() Settings {
	return Settings{
		WorkStart: "09:00", LunchStart: "12:00", LunchEnd: "13:00", WorkEnd: "18:00",
		WorkDays: []int{1, 2, 3, 4, 5}, IdleMinutes: 2, Saver: SaverDuck,
	}
}

// ParseClock은 "HH:MM"을 자정부터의 분으로 바꾼다.
func ParseClock(s string) (int, error) {
	if len(s) != 5 || s[2] != ':' {
		return 0, fmt.Errorf("시각은 09:00처럼 적어 주세요: %q", s)
	}
	for _, i := range []int{0, 1, 3, 4} {
		if s[i] < '0' || s[i] > '9' {
			return 0, fmt.Errorf("시각은 09:00처럼 적어 주세요: %q", s)
		}
	}
	h := int(s[0]-'0')*10 + int(s[1]-'0')
	m := int(s[3]-'0')*10 + int(s[4]-'0')
	if h > 23 || m > 59 {
		return 0, fmt.Errorf("없는 시각입니다: %q", s)
	}
	return h*60 + m, nil
}

func (s Settings) marks() (ws, ls, le, we int, err error) {
	var v [4]int
	for i, c := range []string{s.WorkStart, s.LunchStart, s.LunchEnd, s.WorkEnd} {
		if v[i], err = ParseClock(c); err != nil {
			return
		}
	}
	return v[0], v[1], v[2], v[3], nil
}

func (s Settings) Validate() error {
	ws, ls, le, we, err := s.marks()
	if err != nil {
		return err
	}
	if !(ws < ls && ls < le && le < we) {
		return errors.New("출근, 점심 시작, 점심 끝, 퇴근 순서로 시각을 맞춰 주세요")
	}
	seen := map[int]bool{}
	for _, d := range s.WorkDays {
		if d < 0 || d > 6 || seen[d] {
			return errors.New("근무 요일이 올바르지 않습니다")
		}
		seen[d] = true
	}
	if s.IdleMinutes < 1 || s.IdleMinutes > 60 {
		return errors.New("자리 비움 기준은 1분에서 60분 사이로 정해 주세요")
	}
	if s.Saver == "" || strings.ContainsAny(s.Saver, `/\:`) {
		return errors.New("화면보호기 이름이 올바르지 않습니다")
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
	s := Defaults()
	if err = json.Unmarshal(b, &s); err == nil {
		err = s.Validate()
	}
	if err != nil {
		_ = os.Rename(path, path+".bad")
		return Defaults(), fmt.Errorf("설정 파일을 읽지 못해 기본값을 씁니다: %w", err)
	}
	return s, nil
}

// Save는 임시 파일에 쓴 뒤 교체한다.
func Save(path string, s Settings) error {
	if err := s.Validate(); err != nil {
		return err
	}
	s.WorkDays = append([]int{}, s.WorkDays...)
	sort.Ints(s.WorkDays)
	b, err := json.MarshalIndent(s, "", "  ")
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
