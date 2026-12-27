// shots는 문서용 그림(docs/)과 실행 파일 아이콘을 만든다.
package main

import (
	"image"
	"image/color"
	"image/gif"
	"os"
	"time"

	"github.com/Junotic/NoScreenSaver/internal/art"
	"github.com/Junotic/NoScreenSaver/internal/scene"
)

func write(p string, b []byte) {
	if err := os.WriteFile(p, b, 0o644); err != nil {
		panic(err)
	}
}

func main() {
	for n, s := range map[string]art.Sprite{"work": art.Helmet, "lunch": art.Spoon, "off": art.Tub} {
		write("docs/duck-"+n+".png", art.PNG(art.Icon(s, art.None, 6)))
	}
	write("docs/icon.png", art.PNG(art.Icon(art.Helmet, art.None, 16)))

	const w, h, zoom = 426, 240, 2
	s := scene.New(w, h, 3, true)
	now := time.Date(2026, 12, 28, 12, 29, 56, 0, time.Local)
	g := &gif.GIF{}
	for f := range scene.FPS * 11 {
		s.Step(now.Add(time.Duration(f) * time.Second / scene.FPS))
		if f < scene.FPS*3 || f%2 == 1 {
			continue
		}
		seen := map[uint32]uint8{}
		pal := color.Palette{}
		img := image.NewPaletted(image.Rect(0, 0, w*zoom, h*zoom), nil)
		for y := range h {
			for x := range w {
				c := s.Pix[y*w+x] & 0xF8F8F8
				i, ok := seen[c]
				if !ok {
					rgba := color.RGBA{uint8(c>>16) | 4, uint8(c>>8) | 4, uint8(c) | 4, 255}
					if len(pal) < 256 {
						i = uint8(len(pal))
						pal = append(pal, rgba)
					} else {
						i = uint8(pal.Index(rgba))
					}
					seen[c] = i
				}
				for dy := range zoom {
					for dx := range zoom {
						img.Pix[(y*zoom+dy)*img.Stride+x*zoom+dx] = i
					}
				}
			}
		}
		img.Palette = pal
		g.Image = append(g.Image, img)
		g.Delay = append(g.Delay, 200/scene.FPS)
	}
	out, err := os.Create("docs/saver.gif")
	if err != nil {
		panic(err)
	}
	defer out.Close()
	if err := gif.EncodeAll(out, g); err != nil {
		panic(err)
	}
	last := image.NewRGBA(image.Rect(0, 0, w, h))
	for i, c := range s.Pix {
		last.SetRGBA(i%w, i/w, color.RGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255})
	}
	if len(os.Args) > 1 {
		write(os.Args[1], art.PNG(last))
	}
}
