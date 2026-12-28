// shots는 문서용 그림(docs/)과 실행 파일 아이콘을 만든다.
package main

import (
	"os"

	"github.com/Junotic/NoScreenSaver/internal/art"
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
}
