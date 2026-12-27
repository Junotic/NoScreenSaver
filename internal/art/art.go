// Package art는 오리 픽셀 그림과 트레이 아이콘을 만든다.
package art

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
)

const Size = 16

type Sprite [Size]string

var palette = map[byte]uint32{
	'Y': 0xFFD23F, 'D': 0xE5A50A, 'O': 0xFF7A1A, 'K': 0x17343D, 'W': 0xFFFFFF,
	'R': 0xE4432D, 'P': 0xFF9C8A, 'S': 0xC9D6DB, 'T': 0xF3FAFB, 'B': 0x8CCBDD, 'G': 0x5AA9C0,
}

var Plain = Sprite{
	"................",
	"................",
	"................",
	"......YYYYY.....",
	".....YYYYYYY....",
	".....YYYYKWY....",
	".....YYYYKKYOOO.",
	".....YYYYYYYOO..",
	"Y.....YYYYYY....",
	"YY..YYYYYYYY....",
	"YYYYYYYYYYYYY...",
	"YYYYDDDDYYYYY...",
	"YYYYYDDDDYYYY...",
	".YYYYYYYYYYY....",
	"..YYYYYYYYY.....",
	"................",
}

var Helmet = overlay(Plain, map[int]string{
	0: ".......RRR......",
	1: ".....RRPRRR.....",
	2: "....RRPRRRRR....",
	3: "....RRRRRRRRRR..",
})

var Spoon = overlay(Plain, map[int]string{
	0: ".............SS.",
	1: "............SWSS",
	2: "............SSSS",
	3: ".............SS.",
	4: ".............S..",
	5: ".............S..",
})

var Tub = Sprite{
	".............B..",
	"......YYYYY.BTB.",
	".....YYYYYYY.B..",
	".....YYYYKWY....",
	".....YYYYKKYOOO.",
	".....YYYYYYYOO..",
	".T....YYYYYY.T..",
	"TTTT.TYYYYYTTTT.",
	"TTTTTTTTTTTTTTTT",
	"GGGGGGGGGGGGGGGG",
	".BTTTTTTTTTTTTB.",
	".BTTTTTTTTTTTTB.",
	"..BTTTTTTTTTTB..",
	"..BBBBBBBBBBBB..",
	"...KK......KK...",
	"................",
}

func overlay(s Sprite, rows map[int]string) Sprite {
	for y, r := range rows {
		b := []byte(s[y])
		for x := range b {
			if r[x] != '.' {
				b[x] = r[x]
			}
		}
		s[y] = string(b)
	}
	return s
}

// At은 (x, y)의 색을 준다. 빈 칸이면 false.
func (s *Sprite) At(x, y int) (uint32, bool) {
	if x < 0 || y < 0 || x >= Size || y >= Size {
		return 0, false
	}
	c, ok := palette[s[y][x]]
	return c, ok
}

type Badge int

const (
	None  Badge = iota
	Pin         // 수동 전환 중
	Alert       // 확인할 일이 있음
)

// Icon은 어두운 작업표시줄과 밝은 작업표시줄 모두에서 보이도록 외곽선을 두른 아이콘이다.
func Icon(s Sprite, b Badge, scale int) *image.NRGBA {
	n := Size * scale
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	rgb := func(c uint32) color.NRGBA {
		return color.NRGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255}
	}
	for y := range n {
		for x := range n {
			if c, ok := s.At(x/scale, y/scale); ok {
				img.SetNRGBA(x, y, rgb(c))
			}
		}
	}
	var edge []image.Point
	for y := range n {
		for x := range n {
			if img.NRGBAAt(x, y).A != 0 {
				continue
			}
			for _, d := range []image.Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				if img.NRGBAAt(x+d.X, y+d.Y).A != 0 {
					edge = append(edge, image.Pt(x, y))
					break
				}
			}
		}
	}
	for _, p := range edge {
		img.SetNRGBA(p.X, p.Y, rgb(palette['K']))
	}
	mark := map[Badge][]string{
		Pin:   {"KKKKK", "KRRRK", "KRWRK", "KRRRK", "KKKKK"},
		Alert: {"KKKKK", "KRWRK", "KRWRK", "KRRRK", "KRWRK", "KKKKK"},
	}[b]
	for y := range len(mark) * scale {
		for x := range 5 * scale {
			img.SetNRGBA(x, y, rgb(palette[mark[y/scale][x/scale]]))
		}
	}
	return img
}

func PNG(img image.Image) []byte {
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

// ICO는 32비트 BMP 한 장이 든 .ico를 만든다.
func ICO(img *image.NRGBA) []byte {
	n := img.Rect.Dx()
	mask := (n + 31) / 32 * 4 * n
	size := 40 + n*n*4 + mask
	var b bytes.Buffer
	w := func(v ...any) {
		for _, x := range v {
			_ = binary.Write(&b, binary.LittleEndian, x)
		}
	}
	w(uint16(0), uint16(1), uint16(1), uint8(n), uint8(n), uint8(0), uint8(0), uint16(1), uint16(32), uint32(size), uint32(22))
	w(uint32(40), int32(n), int32(n*2), uint16(1), uint16(32), uint32(0), uint32(n*n*4), int32(0), int32(0), uint32(0), uint32(0))
	for y := n - 1; y >= 0; y-- {
		for x := range n {
			c := img.NRGBAAt(x, y)
			b.Write([]byte{c.B, c.G, c.R, c.A})
		}
	}
	b.Write(make([]byte, mask))
	return b.Bytes()
}
