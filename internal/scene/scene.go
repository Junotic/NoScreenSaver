// Package scene은 화면보호기 그림을 작은 버퍼에 그린다. 창과 확대는 saver가 맡는다.
package scene

import (
	"math"
	"math/rand/v2"
	"time"

	"github.com/Junotic/NoScreenSaver/internal/art"
)

const (
	FPS  = 12
	tile = 10 // 타일 한 장. 줄눈 1픽셀 포함
)

var glyphs = [10][7]string{
	{"01110", "10001", "10001", "10001", "10001", "10001", "01110"},
	{"00100", "01100", "00100", "00100", "00100", "00100", "01110"},
	{"01110", "10001", "00001", "00010", "00100", "01000", "11111"},
	{"11110", "00001", "00001", "01110", "00001", "00001", "11110"},
	{"00010", "00110", "01010", "10010", "11111", "00010", "00010"},
	{"11111", "10000", "11110", "00001", "00001", "10001", "01110"},
	{"01110", "10000", "10000", "11110", "10001", "10001", "01110"},
	{"11111", "00001", "00010", "00100", "00100", "01000", "01000"},
	{"01110", "10001", "10001", "01110", "10001", "10001", "01110"},
	{"01110", "10001", "10001", "01111", "00001", "00001", "01110"},
}

// 숫자마다 다른 유약. 하늘색과 분홍색은 옛날 욕실 타일의 색이다.
var glaze = [4]uint32{0x8CCBDD, 0x8CCBDD, 0xF2A7B5, 0xF2A7B5}

type cell struct {
	color uint32
	born  int // 붙기 시작하는 프레임
}

type falling struct {
	x, y, vx, vy float64
	color        uint32
}

type bubble struct{ x, y, v float64 }

type Scene struct {
	W, H  int
	Pix   []uint32 // 0x00RRGGBB, 위에서 아래로
	wall  []uint32
	cells map[[2]int]cell
	fall  []falling
	bub   []bubble
	frame int
	key   string
	rng   *rand.Rand
	duck  art.Sprite
	dx    float64 // 오리 위치
	dir   float64
	hop   float64 // 물 위로 뛴 높이
	hopV  float64
}

// Scale은 화면 크기에 맞는 확대 배율이다. 숫자가 가로로 다 들어가도록 정한다.
func Scale(w, h int) int { return max(1, min(w/400, h/225)) }

func New(w, h int, seed uint64, lunch bool) *Scene {
	s := &Scene{W: w, H: h, Pix: make([]uint32, w*h), wall: make([]uint32, w*h),
		cells: map[[2]int]cell{}, rng: rand.New(rand.NewPCG(seed, 7)), duck: art.Plain, dir: 1}
	if lunch {
		s.duck = art.Spoon
	}
	s.dx = float64(w) * (0.15 + 0.5*s.rng.Float64())
	shade := make([]int, (w/tile+1)*(h/tile+1))
	for i := range shade {
		shade[i] = s.rng.IntN(9) - 4
	}
	for y := range h {
		for x := range w {
			c := uint32(0x0E2830) // 줄눈
			if x%tile != 0 && y%tile != 0 {
				c = add(0x163C47, shade[y/tile*(w/tile+1)+x/tile])
				if y%tile == 1 {
					c = add(c, 7)
				}
			}
			s.wall[y*w+x] = c
		}
	}
	return s
}

func add(c uint32, d int) uint32 {
	f := func(v uint32) uint32 { return uint32(min(255, max(0, int(v&255)+d))) }
	return f(c>>16)<<16 | f(c>>8)<<8 | f(c)
}

func mix(a, b uint32, t float64) uint32 {
	f := func(sh uint) uint32 {
		x, y := float64(a>>sh&255), float64(b>>sh&255)
		return uint32(x+(y-x)*t) << sh
	}
	return f(16) | f(8) | f(0)
}

func (s *Scene) water() int { return s.H - s.H/5 }

// retile은 분이 바뀌면 달라진 타일만 떼고 붙인다.
func (s *Scene) retile(now time.Time) {
	key := now.Format("15:04")
	if key == s.key {
		return
	}
	first := s.key == ""
	s.key = key
	cols, rows := s.W/tile, s.water()/tile
	// 번인을 막으려고 매분 자리를 옮긴다.
	m := now.Hour()*60 + now.Minute()
	ox := (cols-25)/2 + []int{0, 2, 4, 2, 0, -2, -4, -2}[m%8]
	oy := max(1, (rows-7)/2+[]int{0, 1, 0, -1}[m/8%4])
	want := map[[2]int]uint32{}
	x := ox
	for i, d := range []byte{key[0], key[1], key[3], key[4]} {
		if i == 2 {
			want[[2]int{x, oy + 2}], want[[2]int{x, oy + 4}] = 0xFFD23F, 0xFFD23F
			x += 2
		}
		for gy, row := range glyphs[d-'0'] {
			for gx := range row {
				if row[gx] == '1' {
					want[[2]int{x + gx, oy + gy}] = glaze[i]
				}
			}
		}
		x += 6
	}
	for p, c := range s.cells {
		if want[p] != c.color {
			delete(s.cells, p)
			s.fall = append(s.fall, falling{float64(p[0] * tile), float64(p[1] * tile),
				s.rng.Float64()*2 - 1, -s.rng.Float64() * 2, c.color})
		}
	}
	for p, c := range want {
		if _, ok := s.cells[p]; !ok {
			s.cells[p] = cell{c, s.frame + 4 + s.rng.IntN(FPS)}
		}
	}
	if !first {
		s.hopV = -3.2 // 타일이 떨어지면 오리가 놀란다
	}
}

// Step은 한 프레임을 진행하고 Pix에 그린다.
func (s *Scene) Step(now time.Time) {
	s.frame++
	s.retile(now)
	copy(s.Pix, s.wall)

	for p, c := range s.cells {
		if age := s.frame - c.born; age >= 0 {
			// 작게 시작해 살짝 커졌다가 제 크기로 붙는다.
			size := [...]int{3, 6, 10, 11}[min(age, 3)]
			if age > 3 {
				size = tile - 1
			}
			off := (tile - 1 - size) / 2
			s.tile(p[0]*tile+1+off, p[1]*tile+1+off, size, c.color)
		}
	}

	wl := float64(s.water())
	keep := s.fall[:0]
	for _, f := range s.fall {
		f.vy += 0.55
		f.x, f.y = f.x+f.vx, f.y+f.vy
		if f.y > wl+4 {
			for range 3 {
				s.bub = append(s.bub, bubble{f.x + s.rng.Float64()*tile, wl + 12 + s.rng.Float64()*10, 0.4 + s.rng.Float64()*0.6})
			}
			continue
		}
		s.tile(int(f.x)+1, int(f.y)+1, tile-1, f.color)
		keep = append(keep, f)
	}
	s.fall = keep

	s.moveDuck()
	t := float64(s.frame) / FPS
	wave := func(x int) int {
		return int(wl + 2*math.Sin(float64(x)/17+t*1.3) + 1.2*math.Sin(float64(x)/7-t*2.1))
	}
	s.drawDuck(wave(int(s.dx)+art.Size) - 24 - int(s.hop))
	for x := range s.W {
		top := wave(x)
		for y := max(0, top); y < s.H; y++ {
			i := y*s.W + x
			if y == top {
				s.Pix[i] = 0xBFE6EF
				continue
			}
			depth := float64(y-top) / float64(s.H-top)
			s.Pix[i] = mix(s.Pix[i], mix(0x3B8EA6, 0x123F50, depth), 0.62+0.3*depth)
		}
	}

	if s.rng.IntN(FPS*2) == 0 {
		s.bub = append(s.bub, bubble{s.rng.Float64() * float64(s.W), float64(s.H), 0.3 + s.rng.Float64()*0.6})
	}
	live := s.bub[:0]
	for _, b := range s.bub {
		b.y -= b.v
		b.x += 0.3 * math.Sin(t*2+b.y/5)
		if int(b.y) <= wave(int(b.x)) {
			continue
		}
		x, y := int(b.x), int(b.y)
		for _, d := range [][2]int{{0, -1}, {-1, 0}, {1, 0}, {0, 1}} {
			s.set(x+d[0], y+d[1], 0xA9DCE8)
		}
		live = append(live, b)
	}
	s.bub = live
}

func (s *Scene) moveDuck() {
	s.dx += s.dir * 0.45
	if s.dx > float64(s.W-art.Size*2-8) {
		s.dir = -1
	} else if s.dx < 8 {
		s.dir = 1
	}
	if s.hopV != 0 || s.hop > 0 {
		s.hop -= s.hopV
		s.hopV += 0.45
		if s.hop <= 0 {
			s.hop, s.hopV = 0, 0
		}
	} else if s.rng.IntN(FPS*45) == 0 {
		s.hopV = -2.4 // 가끔 이유 없이 뛴다. 오리니까
	}
}

func (s *Scene) drawDuck(top int) {
	blink := s.frame%(FPS*5) < 2
	for y := range art.Size * 2 {
		for x := range art.Size * 2 {
			sx, sy := x/2, y/2
			if s.dir < 0 {
				sx = art.Size - 1 - sx
			}
			c, ok := s.duck.At(sx, sy)
			if !ok {
				continue
			}
			if blink && sx >= 9 && sx <= 10 && sy == 5 {
				c = 0xFFD23F
			}
			s.set(int(s.dx)+x, top+y, c)
		}
	}
}

func (s *Scene) tile(x, y, size int, c uint32) {
	for j := range size {
		for i := range size {
			p := c
			switch {
			case j == size-1 || i == size-1:
				p = add(c, -45)
			case j == 0 || i == 0:
				p = add(c, 28)
			case size >= 8 && j == 2 && i >= 2 && i <= 4:
				p = 0xFFFFFF // 유약 반사광
			}
			s.set(x+i, y+j, p)
		}
	}
}

func (s *Scene) set(x, y int, c uint32) {
	if x >= 0 && y >= 0 && x < s.W && y < s.H {
		s.Pix[y*s.W+x] = c
	}
}
