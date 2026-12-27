package saver

import (
	"errors"
	"runtime"
	"slices"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/Junotic/NoScreenSaver/internal/platform"
	"github.com/Junotic/NoScreenSaver/internal/scene"
)

var (
	user32 = windows.NewLazySystemDLL("user32.dll")
	gdi32  = windows.NewLazySystemDLL("gdi32.dll")

	pRegister  = user32.NewProc("RegisterClassExW")
	pCreate    = user32.NewProc("CreateWindowExW")
	pDestroy   = user32.NewProc("DestroyWindow")
	pDefProc   = user32.NewProc("DefWindowProcW")
	pPeek      = user32.NewProc("PeekMessageW")
	pDispatch  = user32.NewProc("DispatchMessageW")
	pWait      = user32.NewProc("MsgWaitForMultipleObjects")
	pMonitors  = user32.NewProc("EnumDisplayMonitors")
	pGetDC     = user32.NewProc("GetDC")
	pReleaseDC = user32.NewProc("ReleaseDC")
	pCursorPos = user32.NewProc("GetCursorPos")
	pSetCursor = user32.NewProc("SetCursor")
	pFront     = user32.NewProc("SetForegroundWindow")
	pValidate  = user32.NewProc("ValidateRect")
	pLastInput = user32.NewProc("GetLastInputInfo")
	pPowerNote = user32.NewProc("RegisterPowerSettingNotification")
	pStretch   = gdi32.NewProc("StretchDIBits")
	pMode      = gdi32.NewProc("SetStretchBltMode")
)

type point struct{ x, y int32 }
type rect struct{ l, t, r, b int32 }
type message struct {
	hwnd           uintptr
	msg            uint32
	wparam, lparam uintptr
	time           uint32
	pt             point
	_              uint32
}
type wndClass struct {
	size, style                        uint32
	proc                               uintptr
	clsExtra, wndExtra                 int32
	instance, icon, cursor, background uintptr
	menu, name                         *uint16
	iconSm                             uintptr
}
type bitmapInfo struct {
	size             uint32
	w, h             int32
	planes, bits     uint16
	compression, img uint32
	xppm, yppm       int32
	used, important  uint32
	_                uint32
}

type window struct {
	hwnd  uintptr
	at    rect
	scale int
	sc    *scene.Scene
}

// 창 프로시저는 Run과 같은 스레드에서만 불리므로 잠금이 필요 없다.
var (
	touched   bool // 키나 클릭
	closing   bool // OS가 창을 닫으라고 함
	displayOn = true
)

var consoleDisplayState = windows.GUID{Data1: 0x6fe69556, Data2: 0x704a, Data3: 0x47a0, Data4: [8]byte{0x8f, 0x24, 0xc2, 0x8d, 0x93, 0x6f, 0xda, 0x47}}

func proc(hwnd uintptr, msg uint32, w, l uintptr) uintptr {
	switch msg {
	case 0x0100, 0x0104, 0x0201, 0x0204, 0x0207, 0x020A, 0x020B, 0x020E, 0x0246: // 키, 마우스 버튼, 휠, 터치
		touched = true
		return 0
	case 0x0010, 0x0016: // WM_CLOSE, WM_ENDSESSION
		closing = true
		return 0
	case 0x0020: // WM_SETCURSOR
		pSetCursor.Call(0)
		return 1
	case 0x000F: // WM_PAINT: 다음 프레임이 곧 그린다
		pValidate.Call(hwnd, 0)
		return 0
	case 0x0014: // WM_ERASEBKGND
		return 1
	case 0x0218: // WM_POWERBROADCAST
		if w == 0x8013 && l != 0 {
			s := (*struct {
				id   windows.GUID
				n    uint32
				data uint32
			})(*(*unsafe.Pointer)(unsafe.Pointer(&l))) // OS가 준 주소
			if s.id == consoleDisplayState {
				displayOn = s.data != 0
			}
		}
		return 1
	}
	r, _, _ := pDefProc.Call(hwnd, uintptr(msg), w, l)
	return r
}

var found []rect
var monitorCB = windows.NewCallback(func(_, _ uintptr, r *rect, _ uintptr) uintptr {
	found = append(found, *r)
	return 1
})

func monitors() []rect {
	found = nil
	pMonitors.Call(0, 0, monitorCB, 0)
	return slices.Clone(found)
}

func lastInput() uint32 {
	li := struct{ size, time uint32 }{size: 8}
	pLastInput.Call(uintptr(unsafe.Pointer(&li)))
	return li.time
}

func cursor() (p point, ok bool) {
	r, _, _ := pCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	return p, r != 0
}

func Run(o Options) error {
	runtime.LockOSThread()
	name, _ := windows.UTF16PtrFromString("NoScreenSaverDuck")
	title, _ := windows.UTF16PtrFromString("오리 화면보호기")
	wc := wndClass{proc: windows.NewCallback(proc), name: name}
	wc.size = uint32(unsafe.Sizeof(wc))
	if r, _, e := pRegister.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return e
	}

	var wins []window
	build := func(ms []rect) {
		for _, w := range wins {
			pDestroy.Call(w.hwnd)
		}
		wins = nil
		for i, m := range ms {
			const topmostTool, popupVisible = 0x8 | 0x80, 0x80000000 | 0x10000000
			w, h := int(m.r-m.l), int(m.b-m.t)
			hwnd, _, _ := pCreate.Call(topmostTool, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(title)), popupVisible,
				uintptr(m.l), uintptr(m.t), uintptr(w), uintptr(h), 0, 0, 0, 0)
			if hwnd == 0 {
				continue
			}
			k := scene.Scale(w, h)
			wins = append(wins, window{hwnd, m, k, scene.New((w+k-1)/k, (h+k-1)/k, uint64(time.Now().UnixNano())+uint64(i), o.Lunch)})
		}
		if len(wins) > 0 {
			pFront.Call(wins[0].hwnd)
			pPowerNote.Call(wins[0].hwnd, uintptr(unsafe.Pointer(&consoleDisplayState)), 0)
		}
	}
	screens := monitors()
	build(screens)
	if len(wins) == 0 {
		return errors.New("화면보호기 창을 만들지 못했습니다")
	}

	start := time.Now()
	origin, _ := cursor()
	prev, input := origin, lastInput()
	for frame := 0; ; frame++ {
		if displayOn {
			for i := range wins {
				draw(&wins[i], o.Clock())
			}
		}
		next := time.Now().Add(time.Second / scene.FPS)
		for {
			left := time.Until(next)
			if left <= 0 {
				break
			}
			pWait.Call(0, 0, 0, uintptr(left.Milliseconds()+1), 0x04FF)
			var m message
			for {
				if r, _, _ := pPeek.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, 1); r == 0 {
					break
				}
				pDispatch.Call(uintptr(unsafe.Pointer(&m)))
			}
		}
		if closing || o.Limit > 0 && time.Since(start) > o.Limit {
			break
		}
		// 앞으로 나오지 못한 창에는 키 입력이 오지 않는다.
		// 커서는 그대로인데 마지막 입력 시각이 바뀌었으면 키나 클릭으로 본다.
		p, ok := cursor()
		if !ok {
			p = prev
		}
		in := lastInput()
		if in != input && p == prev {
			touched = true
		}
		prev, input = p, in
		if time.Since(start) < grace {
			touched, origin = false, p
			continue
		}
		if touched || max(p.x-origin.x, origin.x-p.x, p.y-origin.y, origin.y-p.y) >= wiggle {
			if o.Lock {
				_ = platform.Lock()
			}
			break
		}
		if frame%scene.FPS == 0 {
			if ms := monitors(); len(ms) > 0 && !slices.Equal(ms, screens) {
				screens = ms
				build(ms)
				origin, _ = cursor()
				prev = origin
			}
		}
	}
	for _, w := range wins {
		pDestroy.Call(w.hwnd)
	}
	return nil
}

func draw(w *window, now time.Time) {
	w.sc.Step(now)
	bi := bitmapInfo{size: 40, w: int32(w.sc.W), h: -int32(w.sc.H), planes: 1, bits: 32}
	dc, _, _ := pGetDC.Call(w.hwnd)
	if dc == 0 {
		return
	}
	pMode.Call(dc, 3) // COLORONCOLOR: 픽셀을 뭉개지 않고 확대
	pStretch.Call(dc, 0, 0, uintptr(w.sc.W*w.scale), uintptr(w.sc.H*w.scale), 0, 0, uintptr(w.sc.W), uintptr(w.sc.H),
		uintptr(unsafe.Pointer(&w.sc.Pix[0])), uintptr(unsafe.Pointer(&bi)), 0, 0x00CC0020)
	pReleaseDC.Call(w.hwnd, dc)
}
