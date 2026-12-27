package saver

import (
	"errors"
	"fmt"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xinerama"
	"github.com/jezek/xgb/xproto"

	"github.com/Junotic/NoScreenSaver/internal/platform"
	"github.com/Junotic/NoScreenSaver/internal/scene"
)

type view struct {
	x, y, w, h, scale int
	sc                *scene.Scene
	old               []uint32 // 지난 프레임. 바뀐 줄만 보낸다
	line              []byte
}

func Run(o Options) error {
	c, err := xgb.NewConn()
	if err != nil {
		return fmt.Errorf("X11 화면에 연결하지 못했습니다: %w", err)
	}
	defer c.Close()
	setup := xproto.Setup(c)
	scr := setup.DefaultScreen(c)
	bpp := byte(0)
	for _, f := range setup.PixmapFormats {
		if f.Depth == scr.RootDepth {
			bpp = f.BitsPerPixel
		}
	}
	if bpp != 32 || setup.ImageByteOrder != xproto.ImageOrderLSBFirst {
		return errors.New("지원하지 않는 화면 색상 형식입니다")
	}

	win, err := xproto.NewWindowId(c)
	if err != nil {
		return err
	}
	blank, _ := xproto.NewPixmapId(c)
	hidden, _ := xproto.NewCursorId(c)
	xproto.CreatePixmap(c, 1, blank, xproto.Drawable(scr.Root), 1, 1)
	bit, _ := xproto.NewGcontextId(c)
	xproto.CreateGC(c, bit, xproto.Drawable(blank), xproto.GcForeground, []uint32{0})
	xproto.PolyFillRectangle(c, xproto.Drawable(blank), bit, []xproto.Rectangle{{Width: 1, Height: 1}})
	xproto.CreateCursor(c, hidden, blank, blank, 0, 0, 0, 0, 0, 0, 0, 0)
	const events = xproto.EventMaskKeyPress | xproto.EventMaskButtonPress | xproto.EventMaskPointerMotion
	err = xproto.CreateWindowChecked(c, scr.RootDepth, win, scr.Root, 0, 0, scr.WidthInPixels, scr.HeightInPixels, 0,
		xproto.WindowClassInputOutput, scr.RootVisual,
		xproto.CwBackPixel|xproto.CwOverrideRedirect|xproto.CwEventMask|xproto.CwCursor,
		[]uint32{0x0E2830, 1, events, uint32(hidden)}).Check()
	if err != nil {
		return err
	}
	xproto.MapWindow(c, win)
	gc, _ := xproto.NewGcontextId(c)
	xproto.CreateGC(c, gc, xproto.Drawable(win), 0, nil)

	views := layout(c, scr, o)
	quit := make(chan bool, 1) // true: 사람이 만짐
	start := time.Now()
	go func() {
		var ox, oy int16
		have := false
		for {
			ev, xerr := c.WaitForEvent()
			if ev == nil && xerr == nil {
				quit <- false
				return
			}
			hit := false
			switch e := ev.(type) {
			case xproto.KeyPressEvent, xproto.ButtonPressEvent:
				hit = true
			case xproto.MotionNotifyEvent:
				if !have || time.Since(start) < grace {
					ox, oy, have = e.RootX, e.RootY, true
				}
				hit = max(e.RootX-ox, ox-e.RootX, e.RootY-oy, oy-e.RootY) >= wiggle
			}
			if hit && time.Since(start) >= grace {
				quit <- true
				return
			}
		}
	}()

	grabbed := false
	tick := time.NewTicker(time.Second / scene.FPS)
	defer tick.Stop()
	for {
		if !grabbed { // 메뉴가 닫히기 전에는 잡지 못할 수 있어 될 때까지 시도한다
			k, e1 := xproto.GrabKeyboard(c, true, win, 0, xproto.GrabModeAsync, xproto.GrabModeAsync).Reply()
			p, e2 := xproto.GrabPointer(c, true, win, events&^xproto.EventMaskKeyPress, xproto.GrabModeAsync, xproto.GrabModeAsync, win, hidden, 0).Reply()
			grabbed = e1 == nil && e2 == nil && k.Status == 0 && p.Status == 0
		}
		for i := range views {
			views[i].sc.Step(o.Clock())
			if err := views[i].put(c, win, gc, scr.RootDepth, int(setup.MaximumRequestLength)*4); err != nil {
				return err
			}
		}
		select {
		case human := <-quit:
			if human && o.Lock {
				_ = platform.Lock()
			}
			return nil
		case <-tick.C:
		}
		if o.Limit > 0 && time.Since(start) > o.Limit {
			return nil
		}
	}
}

func layout(c *xgb.Conn, scr *xproto.ScreenInfo, o Options) []view {
	var vs []view
	add := func(x, y, w, h int) {
		k := scene.Scale(w, h)
		s := scene.New((w+k-1)/k, (h+k-1)/k, uint64(time.Now().UnixNano())+uint64(len(vs)), o.Lunch)
		vs = append(vs, view{x, y, w, h, k, s, make([]uint32, len(s.Pix)), nil})
		for i := range vs[len(vs)-1].old {
			vs[len(vs)-1].old[i] = 0xFFFFFFFF
		}
	}
	if xinerama.Init(c) == nil {
		if r, err := xinerama.QueryScreens(c).Reply(); err == nil {
			for _, s := range r.ScreenInfo {
				add(int(s.XOrg), int(s.YOrg), int(s.Width), int(s.Height))
			}
		}
	}
	if len(vs) == 0 {
		add(0, 0, int(scr.WidthInPixels), int(scr.HeightInPixels))
	}
	return vs
}

// put은 바뀐 줄을 확대해 보낸다. 한 번에 보낼 수 있는 크기를 넘지 않도록 나눈다.
func (v *view) put(c *xgb.Conn, win xproto.Window, gc xproto.Gcontext, depth byte, limit int) error {
	limit = min(limit, 256<<10) - 64
	perReq := max(1, limit/(v.w*4))
	for y := range v.sc.H {
		row := v.sc.Pix[y*v.sc.W : (y+1)*v.sc.W]
		old := v.old[y*v.sc.W : (y+1)*v.sc.W]
		a, b := 0, len(row)
		for a < b && row[a] == old[a] {
			a++
		}
		for b > a && row[b-1] == old[b-1] {
			b--
		}
		if a == b {
			continue
		}
		copy(old, row)
		x0 := a * v.scale
		w := min(b*v.scale, v.w) - x0
		h := min(v.scale, v.h-y*v.scale)
		if w <= 0 || h <= 0 {
			continue
		}
		line := v.line[:0]
		for x := range w {
			p := row[a+x/v.scale]
			line = append(line, byte(p), byte(p>>8), byte(p>>16), 0)
		}
		one := len(line)
		for i := 1; i < min(h, perReq); i++ {
			line = append(line, line[:one]...)
		}
		v.line = line
		for done := 0; done < h; {
			n := min(h-done, perReq)
			xproto.PutImage(c, xproto.ImageFormatZPixmap, xproto.Drawable(win), gc, uint16(w), uint16(n),
				int16(v.x+x0), int16(v.y+y*v.scale+done), 0, depth, line[:one*n])
			done += n
		}
	}
	// 서버가 따라올 때까지 기다려 프레임이 쌓이지 않게 한다.
	_, err := xproto.GetInputFocus(c).Reply()
	return err
}
