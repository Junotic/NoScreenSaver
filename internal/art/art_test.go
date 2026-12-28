package art

import "testing"

func TestFoods(t *testing.T) {
	for code, food := range Foods {
		for y, r := range food {
			if len(r) != 12 {
				t.Errorf("%s %d번째 줄: %d칸", code, y, len(r))
			}
			for _, c := range []byte(r) {
				if _, ok := palette[c]; c != '.' && !ok {
					t.Errorf("%s: 없는 색 %c", code, c)
				}
			}
		}
	}
}
