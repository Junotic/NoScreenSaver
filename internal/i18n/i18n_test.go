package i18n

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestPick(t *testing.T) {
	for _, c := range [][3]string{
		{"", "ko-KR", "ko"}, {"", "pt_BR.UTF-8", "pt"}, {"", "zh-Hant-HK", "zh-TW"}, {"", "zh-TW", "zh-TW"},
		{"", "zh_CN.UTF-8", "zh-CN"}, {"", "zh-Hans-HK", "zh-CN"}, {"", "C", "en"}, {"", "", "en"},
		{"", "sv-SE", "en"}, {"tlh", "ko-KR", "tlh"}, {"zh-TW", "ko-KR", "zh-TW"}, {"xx", "ko-KR", "ko"}, {"ko-KP", "ko-KR", "ko-KP"},
	} {
		if got := Pick(c[0], c[1]); got != c[2] {
			t.Errorf("Pick(%q, %q) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
}

func fields(t *testing.T, code string) map[string]any {
	var m map[string]any
	if err := json.Unmarshal(Raw(code), &m); err != nil {
		t.Fatal(code, err)
	}
	return m
}

func TestLanguagesComplete(t *testing.T) {
	entries, _ := files.ReadDir("lang")
	if len(entries) != len(Codes) {
		t.Errorf("언어 파일 %d개, 목록 %d개", len(entries), len(Codes))
	}
	want := fields(t, "ko")
	for _, code := range Codes {
		if _, err := files.ReadFile("lang/" + code + ".json"); err != nil {
			t.Error(err)
			continue
		}
		got := fields(t, code)
		if len(got) != len(want) {
			t.Errorf("%s: 문구 %d개, want %d", code, len(got), len(want))
		}
		for k, v := range want {
			g, ok := got[k]
			if !ok || g == "" {
				t.Errorf("%s: %s 없음", code, k)
				continue
			}
			if s, ok := v.(string); ok {
				for _, p := range []string{"{time}", "{n}"} {
					if strings.Contains(s, p) && strings.Count(g.(string), p) != 1 {
						t.Errorf("%s: %s에 %s가 없음", code, k, p)
					}
				}
			}
		}
		// Windows 트레이 설명은 127자까지 보인다.
		x := Load(code)
		if len(x.DaysShort) != 7 {
			t.Errorf("%s: 요일 %d개", code, len(x.DaysShort))
		}
		lines := []string{x.StStandby + " - " + x.Policy, x.StProblem + " - " + x.Problem}
		for _, list := range [][]string{x.MoodWork, x.MoodLunch, x.MoodOff} {
			for _, m := range list {
				for _, act := range []string{x.ActKeep, x.ActSystem} {
					lines = append(lines, m+" - "+act+" "+strings.Replace(x.Until, "{time}", x.DaysShort[3]+" 09:00", 1))
				}
			}
		}
		for _, l := range lines {
			if n := len(utf16.Encode([]rune(l))); n > 127 {
				t.Errorf("%s: %d자라 트레이에서 잘림: %s", code, n, l)
			}
		}
	}
}
