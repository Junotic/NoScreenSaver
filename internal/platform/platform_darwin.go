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

static int locked(void) {
	CFDictionaryRef d = CGSessionCopyCurrentDictionary();
	if (!d) return 0;
	CFBooleanRef v = CFDictionaryGetValue(d, CFSTR("CGSSessionScreenIsLocked"));
	int r = v && CFGetTypeID(v) == CFBooleanGetTypeID() && CFBooleanGetValue(v);
	CFRelease(d);
	return r;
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

func Locked() bool { return C.locked() != 0 }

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

func appWindow(url string) (list []*exec.Cmd) {
	for _, name := range []string{"Google Chrome", "Microsoft Edge"} {
		if _, err := os.Stat("/Applications/" + name + ".app"); err == nil {
			list = append(list, exec.Command("open", append([]string{"-na", name, "--args"}, appArgs(url)...)...))
		}
	}
	return list
}
