package art

import (
	"image"
	"strings"
)

// Foods는 나라별 테마에서 오리 앞에 놓이는 음식이다. 이름은 언어 코드, 크기는 가로 12칸에 세로 9칸.
var Foods = map[string][9]string{
	"ko":    {"............", ".KKKK..KKKK.", "KWWWWKKWWWWK", "KWRYWKKWRYWK", "KWEOWKKWEOWK", "KWWWWKKWWWWK", ".KKKK..KKKK.", "SSSSSSSSSSSS", ".SSSSSSSSSS."}, // 김밥
	"en":    {"....S..S....", "...S..S.....", "............", ".WWWWWWWWW..", ".WNNNNNNNWWW", ".WWWWWWWWW.W", ".WUUUUUUUWWW", "..WWWWWWW...", "SSSSSSSSSSS."}, // 홍차
	"ja":    {"............", "..OOOOOOOO..", ".OOPOOPOOPO.", ".OPOOPOOPOO.", ".WWWWWWWWWW.", "..WWWWWWWW..", "NNNNNNNNNNNN", ".NN......NN.", "............"}, // 연어 초밥
	"zh-CN": {"...S...S....", "....S...S...", "............", "SSSSSSSSSSSS", "SRRORRSTTETS", "SRORERSTNTTS", ".SRRRRSTTTS.", "..SSSSSSSS..", "...OO..OO..."}, // 훠궈
	"zh-TW": {".......R....", "......R.....", "..WWWWWWWW..", "..LLLLLLLL..", "..LLLLLLLL..", "..LLLLLLLL..", "...LKLLKL...", "...KLKKLK...", "...LLLLLL..."}, // 버블티
	"es":    {"............", "............", "...OO...OO..", "..YYREYYRY..", ".YERYYYEYYY.", "SSSSSSSSSSSS", ".SSSSSSSSSS.", "..SSSSSSSS..", "............"}, // 파에야
	"fr":    {".........DD.", ".......DDLD.", "......DLDDD.", "....DDDLDD..", "...DLDDDD...", "..DDDLDD....", ".DLDDD......", ".DDDD.......", "..DD........"}, // 바게트
	"de":    {"............", "..NWN..NWN..", ".N...NN...N.", "N....WN....N", "N...N..N...W", ".W.N....N.N.", "..NN....NN..", "...NWNNWN...", "............"}, // 프레첼
	"it":    {".DDDDDDDDDD.", "DNNNNNNNNNND", ".YYYRRYYYYY.", "..YYRRYYEY..", "...YYYYYY...", "...YEYRRY...", "....YYRR....", "....YYYY....", ".....YY....."}, // 피자
	"pt":    {"............", "...R...RR...", "..YYMYYMRR..", ".MYYMYYMMMM.", ".NNNNNNNNNN.", ".NNNNNNNNNN.", "..NNNNNNNN..", "...NNNNNN...", "............"}, // 아사이볼
	"ru":    {"............", "............", "....KRKR....", "...WWWWWW...", "..DDDDDDDD..", "..LLLLLLLL..", "..DDDDDDDD..", "..LLLLLLLL..", "SSSSSSSSSSSS"}, // 블리니
	"uk":    {"...S...S....", "....S...S...", "............", "..RRWWERRR..", ".RRWWWWRERR.", ".UUUUUUUUUU.", ".YYYYYYYYYY.", "..UUUUUUUU..", "...UUUUUU..."}, // 보르시
	"pl":    {"............", "............", "....CCCC....", "...CCCCCC...", "..CLCLCLCL..", ".CCCC..CCCC.", "CCCCCCCCCCCC", "LCLCLLCLCLCL", "SSSSSSSSSSSS"}, // 피에로기
	"nl":    {"............", "........YYY.", ".....YYYYYY.", "..YYYYYYYYY.", ".DDDDDDDDDD.", ".YYYDDYYYYY.", ".YYYYYYYDYY.", ".YDYYYYYYYY.", ".YYYYYYYYYY."}, // 치즈
	"tr":    {"...S..S.....", "....S..S....", "..WWWWWWW...", "..WRRRRRW...", "...WRRRW....", "...WRRRW....", "..WRRRRRW...", "...WWWWW....", ".SSSSSSSSSS."}, // 차이
	"vi":    {"...S...S....", "....S...S...", "...EE.NN....", ".CCECNNCCEC.", ".CCCCCCCCCC.", ".TTTTTTTTTT.", ".UUUUUUUUUU.", "..TTTTTTTT..", "...TTTTTT..."}, // 쌀국수
	"id":    {"............", "LNNDNNDNNLLL", "............", "LNDNNDNNDLLL", "............", "LNNDNNDNNLLL", "............", "EEEEEEEEEEEE", ".EEEEEEEEEE."}, // 사테
	"th":    {"...S...S....", "....S...S...", "...PP....E..", "..PWWP.EEE..", ".OPOOPORORO.", ".SSSSSSSSSS.", ".SSSSSSSSSS.", "..SSSSSSSS..", "...NN..NN..."}, // 똠양꿍
	"hi":    {"............", ".....DD.....", "....DLLD....", "...DLLLLD...", "..DLLLDLLD..", ".DLDLLLLLLD.", "DDDDDDDDDDDD", "............", ".EEEE..RRRR."}, // 사모사
	"ar":    {"............", "............", "....NN......", "...NPNNNN...", "..NNNNPNNN..", ".NPNNNNNPNN.", "NNNNPNNNNNNN", "YYYYYYYYYYYY", ".YYYYYYYYYY."}, // 대추야자
	"tlh":   {"..N....N....", ".N.N..N.N.N.", ".N..NN..NN..", "NNPNNNPNNNPN", ".SSSSSSSSSS.", ".SRSSRSSRSS.", "..SSSSSSSS..", "...SSSSSS...", "............"}, // 가그(살아 있는 벌레 요리)
	"ko-KP": {"............", "....WW......", "...WYYWEE...", ".NNWWWWNEEN.", ".LNLNLNLNLN.", ".SSSSSSSSSS.", ".SSSSSSSSSS.", "..SSSSSSSS..", "...SSSSSS..."}, // 평양랭면
}

// Meal은 음식을 앞에 둔 오리다. 없는 이름이면 nil.
func Meal(code string, scale int) image.Image {
	food, ok := Foods[code]
	if !ok {
		return nil
	}
	rows := make([]string, Size)
	for y := range rows {
		right := strings.Repeat(".", 13)
		if i := y - (Size - 1 - len(food)); i >= 0 && i < len(food) {
			right = food[i] + "."
		}
		rows[y] = Plain[y] + right
	}
	return draw(rows, scale)
}
