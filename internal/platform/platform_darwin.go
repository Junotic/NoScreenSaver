package platform

/*
#cgo LDFLAGS: -framework ApplicationServices -framework IOKit -framework CoreFoundation
#include <ApplicationServices/ApplicationServices.h>
#include <IOKit/pwr_mgt/IOPMLib.h>

static IOPMAssertionID ids[2];

static int awake(int on) {
	CFStringRef kinds[2] = { kIOPMAssertionTypePreventUserIdleDisplaySleep, kIOPMAssertionTypePreventUserIdleSystemSleep };
	int rc = 0;
	for (int i = 0; i < 2; i++) {
		if (ids[i]) { IOPMAssertionRelease(ids[i]); ids[i] = 0; }
		if (on && IOPMAssertionCreateWithName(kinds[i], kIOPMAssertionLevelOn, CFSTR("NoScreenSaver"), &ids[i]) != kIOReturnSuccess) rc = 1;
	}
	return rc;
}

static double idleSeconds(void) {
	return CGEventSourceSecondsSinceLastEventType(kCGEventSourceStateHIDSystemState, kCGAnyInputEventType);
}

static int locked(void) {
	CFDictionaryRef d = CGSessionCopyCurrentDictionary();
	if (!d) return 0;
	CFBooleanRef v = CFDictionaryGetValue(d, CFSTR("CGSSessionScreenIsLocked"));
	int r = v && CFGetTypeID(v) == CFBooleanGetTypeID() && CFBooleanGetValue(v);
	CFRelease(d);
	return r;
}

static int displayHeld(void) {
	CFDictionaryRef d = NULL;
	if (IOPMCopyAssertionsStatus(&d) != kIOReturnSuccess || !d) return 0;
	int n = 0;
	CFNumberRef v = CFDictionaryGetValue(d, kIOPMAssertionTypePreventUserIdleDisplaySleep);
	if (v) CFNumberGetValue(v, kCFNumberIntType, &n);
	CFRelease(d);
	return n > 0;
}
*/
import "C"

import (
	"encoding/xml"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	CanLock   = false // 잠금 여부는 macOS의 잠금 화면 설정을 따른다
	DuckSaver = false // macOS에 설정된 화면보호기를 쓴다
)

func Init() {}

func SetAwake(on bool) error {
	v := C.int(0)
	if on {
		v = 1
	}
	if C.awake(v) != 0 {
		return errors.New("화면 유지 요청에 실패했습니다")
	}
	return nil
}

func Idle() (time.Duration, bool) {
	return time.Duration(float64(C.idleSeconds()) * float64(time.Second)), true
}
func Locked() bool              { return C.locked() != 0 }
func Busy() bool                { return C.displayHeld() != 0 }
func Lock() error               { return errors.New("macOS 설정에서 잠금을 켜 주세요") }
func DisplayOff() time.Duration { return 0 }
func SystemSavers() []string    { return nil }

func SystemSaverCmd(string) (*exec.Cmd, error) {
	return exec.Command("open", "-W", "-a", "ScreenSaverEngine"), nil
}

// StopSystemSaver는 open이 띄운 보호기까지 끝낸다. 앱이 직접 시작한 경우에만 부른다.
func StopSystemSaver(c *exec.Cmd) {
	_ = exec.Command("pkill", "-x", "ScreenSaverEngine").Run()
	_ = c.Process.Kill()
}

func autoStartPath() string {
	h, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(h, "Library", "LaunchAgents", "com.github.junotic.noscreensaver.plist")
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
	var q strings.Builder
	_ = xml.EscapeText(&q, []byte(exe))
	return writeOrRemove(autoStartPath(), `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>com.github.junotic.noscreensaver</string>
<key>ProgramArguments</key><array><string>`+q.String()+`</string></array>
<key>RunAtLoad</key><true/>
</dict></plist>
`, on)
}

func OpenURL(url string) error { return exec.Command("open", url).Run() }
