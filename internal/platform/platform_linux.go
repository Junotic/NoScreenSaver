package platform

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/screensaver"
	"github.com/jezek/xgb/xproto"
)

const (
	CanLock   = true
	DuckSaver = true
	appName   = "NoScreenSaver"
	reason    = "업무시간이라 화면을 켜 둡니다"
)

func Init() {}

func wayland() bool { return os.Getenv("WAYLAND_DISPLAY") != "" }

// x11은 한 번 연결해 계속 쓴다. 연결이 없으면 nil.
var x11 = sync.OnceValue(func() *xgb.Conn {
	c, err := xgb.NewConn()
	if err != nil {
		return nil
	}
	if screensaver.Init(c) != nil {
		c.Close()
		return nil
	}
	screensaver.QueryVersion(c, 1, 1).Reply()
	return c
})

var release []func()

// SetAwake는 데스크톱마다 다른 방법을 모두 시도하고, 하나라도 되면 성공으로 본다.
func SetAwake(on bool) error {
	for _, f := range release {
		f()
	}
	release = nil
	if !on {
		return nil
	}
	if bus, err := dbus.SessionBus(); err == nil {
		var cookie uint32
		o := bus.Object("org.freedesktop.ScreenSaver", "/org/freedesktop/ScreenSaver")
		if o.Call("org.freedesktop.ScreenSaver.Inhibit", 0, appName, reason).Store(&cookie) == nil {
			c := cookie
			release = append(release, func() { o.Call("org.freedesktop.ScreenSaver.UnInhibit", 0, c) })
		}
		g := bus.Object("org.gnome.SessionManager", "/org/gnome/SessionManager")
		// 4: 절전, 8: 유휴 상태 진입
		if g.Call("org.gnome.SessionManager.Inhibit", 0, appName, uint32(0), reason, uint32(4|8)).Store(&cookie) == nil {
			c := cookie
			release = append(release, func() { g.Call("org.gnome.SessionManager.Uninhibit", 0, c) })
		}
	}
	if c := x11(); c != nil && !wayland() {
		if screensaver.SuspendChecked(c, 1).Check() == nil {
			release = append(release, func() { screensaver.SuspendChecked(c, 0).Check() })
		}
	}
	if len(release) == 0 {
		return errors.New("이 데스크톱에서 화면을 켜 두는 방법을 찾지 못했습니다")
	}
	return nil
}

func Idle() (time.Duration, bool) {
	if bus, err := dbus.SessionBus(); err == nil {
		var ms uint64
		o := bus.Object("org.gnome.Mutter.IdleMonitor", "/org/gnome/Mutter/IdleMonitor/Core")
		if o.Call("org.gnome.Mutter.IdleMonitor.GetIdletime", dbus.FlagNoAutoStart).Store(&ms) == nil {
			return time.Duration(ms) * time.Millisecond, true
		}
	}
	// Wayland에서 X11 값은 X11 창에 들어온 입력만 세므로 믿을 수 없다.
	if c := x11(); c != nil && !wayland() {
		root := xproto.Setup(c).DefaultScreen(c).Root
		if r, err := screensaver.QueryInfo(c, xproto.Drawable(root)).Reply(); err == nil {
			return time.Duration(r.MsSinceUserInput) * time.Millisecond, true
		}
	}
	return 0, false
}

func Locked() bool {
	bus, err := dbus.SystemBus()
	if err != nil {
		return false
	}
	v, err := bus.Object("org.freedesktop.login1", "/org/freedesktop/login1/session/auto").
		GetProperty("org.freedesktop.login1.Session.LockedHint")
	if err != nil {
		return false
	}
	locked, _ := v.Value().(bool)
	return locked
}

func Busy() bool {
	bus, err := dbus.SessionBus()
	if err != nil {
		return false
	}
	var inhibited bool
	err = bus.Object("org.gnome.SessionManager", "/org/gnome/SessionManager").
		Call("org.gnome.SessionManager.IsInhibited", dbus.FlagNoAutoStart, uint32(8)).Store(&inhibited)
	return err == nil && inhibited
}

func Lock() error { return exec.Command("loginctl", "lock-session").Run() }

func DisplayOff() time.Duration { return 0 }

func SystemSavers() []string { return nil }

func SystemSaverCmd(name string) (*exec.Cmd, error) {
	return nil, errors.New("지원하지 않는 화면보호기입니다: " + name)
}

func StopSystemSaver(c *exec.Cmd) { _ = c.Process.Kill() }

func autoStartPath() string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "autostart", "noscreensaver.desktop")
}

func AutoStart() bool {
	_, err := os.Stat(autoStartPath())
	return err == nil
}

func SetAutoStart(on bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	q := strings.NewReplacer(`\`, `\\\\`, `"`, `\\"`, "`", "\\\\`", "$", `\\$`, "%", "%%").Replace(exe)
	return writeOrRemove(autoStartPath(), "[Desktop Entry]\nType=Application\nName=NoScreenSaver\nExec=\""+q+"\"\n", on)
}

func OpenURL(url string) error { return start(exec.Command("xdg-open", url)) }

func start(c *exec.Cmd) error {
	if err := c.Start(); err != nil {
		return err
	}
	go c.Wait()
	return nil
}
