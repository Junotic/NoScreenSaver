// Package i18n은 화면에 보이는 문구를 언어별로 준다. 문구는 lang/*.json에 있다.
package i18n

import (
	"embed"
	"encoding/json"
	"strings"
)

//go:embed lang/*.json
var files embed.FS

// Codes는 설정 화면에 보이는 순서다.
var Codes = []string{"ko", "en", "ja", "zh-CN", "zh-TW", "es", "fr", "de", "it", "pt", "ru", "uk", "pl", "nl", "tr", "vi", "id", "th", "hi", "ar", "tlh", "ko-KP"}

const fallback = "en"

// Text는 트레이가 쓰는 문구다. 설정 화면은 같은 파일을 통째로 받는다.
type Text struct {
	Name, Starting, Auto, Overtime, Holiday, Settings, Login, Quit string

	MoodWork, MoodLunch, MoodOff                []string
	StOvertime, StHoliday, StStandby, StProblem string
	ActKeep, ActSystem, Until, Policy, Problem  string
	DaysShort                                   []string
}

// Raw는 언어 파일 내용이다. 없는 언어면 영어를 준다.
func Raw(code string) []byte {
	b, err := files.ReadFile("lang/" + code + ".json")
	if err != nil {
		b, _ = files.ReadFile("lang/" + fallback + ".json")
	}
	return b
}

func Load(code string) (t Text) {
	_ = json.Unmarshal(Raw(code), &t) // 모든 파일은 테스트에서 확인한다
	return t
}

// Pick은 고른 언어를, 고르지 않았으면 시스템 언어에 맞는 언어를 준다.
func Pick(chosen, system string) string {
	for _, want := range []string{chosen, system} {
		if c := match(want); c != "" {
			return c
		}
	}
	return fallback
}

// match는 "ko-KR", "pt_BR.UTF-8", "zh-Hant-HK" 같은 표기를 받는다.
func match(tag string) string {
	tag, _, _ = strings.Cut(strings.ToLower(strings.ReplaceAll(tag, "_", "-")), ".")
	base, rest, _ := strings.Cut(tag, "-")
	if base == "zh" {
		for _, p := range strings.Split(rest, "-") {
			switch p {
			case "hans":
				return "zh-CN"
			case "hant", "tw", "hk", "mo":
				return "zh-TW"
			}
		}
		return "zh-CN"
	}
	if tag == "ko-kp" {
		return "ko-KP"
	}
	for _, c := range Codes {
		if c == base {
			return c
		}
	}
	return ""
}
