package scene

import (
	"fmt"
	"testing"
	"time"
)

func TestEveryMinuteFits(t *testing.T) {
	for _, sz := range [][2]int{{2560, 1440}, {1920, 1080}, {1440, 2560}, {1366, 768}, {800, 600}, {3440, 1440}, {320, 200}} {
		t.Run(fmt.Sprintf("%dx%d", sz[0], sz[1]), func(t *testing.T) {
			t.Parallel()
			k := Scale(sz[0], sz[1])
			s := New(sz[0]/k, sz[1]/k, 1, false)
			now := time.Date(2026, 12, 28, 0, 0, 0, 0, time.Local)
			for m := range 24 * 60 {
				s.Step(now.Add(time.Duration(m) * time.Minute))
				if s.W < 330 {
					continue // 아주 작은 화면은 죽지 않는지만 본다
				}
				for p := range s.cells {
					if p[0] < 0 || (p[0]+1)*tile > s.W || p[1] < 0 || (p[1]+1)*tile > s.water() {
						t.Fatalf("%s: 타일이 벽 밖에 있다 %v", s.key, p)
					}
				}
			}
		})
	}
}

func BenchmarkStep(b *testing.B) {
	s := New(426, 240, 1, false)
	now := time.Now()
	for b.Loop() {
		s.Step(now)
	}
}
