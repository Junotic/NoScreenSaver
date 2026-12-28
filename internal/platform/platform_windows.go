package platform

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const reason = "NoScreenSaver: work hours, keeping the screen on"

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	powrprof = windows.NewLazySystemDLL("powrprof.dll")
	wtsapi32 = windows.NewLazySystemDLL("wtsapi32.dll")

	pSetDpi       = user32.NewProc("SetProcessDpiAwarenessContext")
	pSPI          = user32.NewProc("SystemParametersInfoW")
	pPowerCreate  = kernel32.NewProc("PowerCreateRequest")
	pPowerSet     = kernel32.NewProc("PowerSetRequest")
	pPowerClear   = kernel32.NewProc("PowerClearRequest")
	pPowerStatus  = kernel32.NewProc("GetSystemPowerStatus")
	pActiveScheme = powrprof.NewProc("PowerGetActiveScheme")
	pReadAC       = powrprof.NewProc("PowerReadACValueIndex")
	pReadDC       = powrprof.NewProc("PowerReadDCValueIndex")
	pWTSQuery     = wtsapi32.NewProc("WTSQuerySessionInformationW")
	pWTSFree      = wtsapi32.NewProc("WTSFreeMemory")
)

func Init() {
	if pSetDpi.Find() == nil {
		pSetDpi.Call(^uintptr(3)) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 (-4)
	}
}

func Language() string {
	if l, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME); err == nil && len(l) > 0 {
		return l[0]
	}
	return ""
}

var powerReq uintptr

// SetAwake는 DisplayRequired(0)와 SystemRequired(1)를 함께 건다.
// 문서상 둘 다 있어야 화면이 켜진 채로 유지된다. 프로세스가 끝나면 OS가 해제한다.
func SetAwake(on bool) error {
	if powerReq == 0 {
		text, err := windows.UTF16PtrFromString(reason)
		if err != nil {
			return err
		}
		ctx := struct { // REASON_CONTEXT
			version, flags uint32
			text           *uint16
			pad            [3]uintptr
		}{flags: 1, text: text}
		h, _, e := pPowerCreate.Call(uintptr(unsafe.Pointer(&ctx)))
		if h == 0 || h == uintptr(windows.InvalidHandle) {
			return e
		}
		powerReq = h
	}
	p := pPowerClear
	if on {
		p = pPowerSet
	}
	for _, kind := range []uintptr{1, 0} {
		if ok, _, e := p.Call(powerReq, kind); ok == 0 {
			return e
		}
	}
	return nil
}

func Locked() bool {
	const currentSession, sessionInfoEx = 0xFFFFFFFF, 25
	var buf *struct { // WTSINFOEXW 앞부분
		level, _, session, state uint32
		flags                    int32
	}
	var n uint32
	ok, _, _ := pWTSQuery.Call(0, currentSession, sessionInfoEx, uintptr(unsafe.Pointer(&buf)), uintptr(unsafe.Pointer(&n)))
	if ok == 0 || buf == nil {
		return false
	}
	defer pWTSFree.Call(uintptr(unsafe.Pointer(buf)))
	return n >= 20 && (buf.state != 0 || buf.flags == 0) // 0: WTSActive, 0: LOCK
}

func PolicyManaged() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Policies\Microsoft\Windows\Control Panel\Desktop`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	for _, n := range []string{"ScreenSaveActive", "ScreenSaveTimeOut", "ScreenSaverIsSecure", "SCRNSAVE.EXE"} {
		if _, _, err := k.GetValue(n, nil); err == nil {
			return true
		}
	}
	return false
}

// DisplayOff는 지금 전원(콘센트, 배터리)에 적용되는 디스플레이 끄기 시간이다. 0은 끄지 않음.
func DisplayOff() (time.Duration, bool) {
	video := windows.GUID{Data1: 0x7516b95f, Data2: 0xf776, Data3: 0x4464, Data4: [8]byte{0x8c, 0x53, 0x06, 0x16, 0x7f, 0x40, 0xcc, 0x99}}
	idle := windows.GUID{Data1: 0x3c0bc021, Data2: 0xc8a8, Data3: 0x4e07, Data4: [8]byte{0xa9, 0x73, 0x6b, 0x14, 0xcb, 0xcb, 0x2b, 0x7e}}
	var scheme *windows.GUID
	if r, _, _ := pActiveScheme.Call(0, uintptr(unsafe.Pointer(&scheme))); r != 0 {
		return 0, false
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(scheme)))
	var ps [12]byte
	read := pReadAC
	if ok, _, _ := pPowerStatus.Call(uintptr(unsafe.Pointer(&ps))); ok != 0 && ps[0] == 0 {
		read = pReadDC
	}
	var sec uint32
	if r, _, _ := read.Call(0, uintptr(unsafe.Pointer(scheme)), uintptr(unsafe.Pointer(&video)), uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&sec))); r != 0 {
		return 0, false
	}
	return time.Duration(sec) * time.Second, true
}

// OSSaver는 Windows에 화면보호기가 설정되어 있는지 알려 준다.
func OSSaver() (on, known bool) {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Control Panel\Desktop`, registry.QUERY_VALUE)
	if err != nil {
		return false, false
	}
	defer k.Close()
	active, _, _ := k.GetStringValue("ScreenSaveActive")
	exe, _, _ := k.GetStringValue("SCRNSAVE.EXE")
	return active == "1" && exe != "", true
}

const spiGetSaver, spiSetSaver = 0x10, 0x11

func marker() string { return filepath.Join(Dir(), "restore-windows-saver") }

// SuspendOSSaver는 Windows 화면보호기를 잠시 끈다. 사용자 설정(레지스트리)은 그대로 둔다.
// 끄기 전에 표시 파일을 남기므로 비정상 종료해도 다음 실행 때 되돌린다. 이미 꺼져 있으면 아무것도 하지 않는다.
func SuspendOSSaver() error {
	var active uint32
	if ok, _, e := pSPI.Call(spiGetSaver, 0, uintptr(unsafe.Pointer(&active)), 0); ok == 0 {
		return e
	}
	if active == 0 {
		return nil
	}
	if err := os.MkdirAll(Dir(), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(marker(), nil, 0o600); err != nil {
		return err
	}
	if ok, _, e := pSPI.Call(spiSetSaver, 0, 0, 0); ok == 0 {
		return e
	}
	return nil
}

func RestoreOSSaver() error {
	if _, err := os.Stat(marker()); err != nil {
		return nil
	}
	if ok, _, e := pSPI.Call(spiSetSaver, 1, 0, 0); ok == 0 {
		return e
	}
	return os.Remove(marker())
}

const runKey, runName = `Software\Microsoft\Windows\CurrentVersion\Run`, "NoScreenSaver"

func runValue() (string, error) {
	exe, err := os.Executable()
	return `"` + exe + `"`, err
}

func AutoStart() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, err := k.GetStringValue(runName)
	want, _ := runValue()
	return err == nil && strings.EqualFold(v, want)
}

func SetAutoStart(on bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !on {
		if err := k.DeleteValue(runName); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return err
		}
		return nil
	}
	v, err := runValue()
	if err != nil {
		return err
	}
	return k.SetStringValue(runName, v)
}

func SingleInstance() bool {
	name, _ := windows.UTF16PtrFromString(`Local\NoScreenSaver-3f0c2a`)
	_, err := windows.CreateMutex(nil, false, name) // 핸들은 프로세스가 끝날 때까지 유지
	return !errors.Is(err, windows.ERROR_ALREADY_EXISTS)
}

func OpenURL(url string) error {
	verb, _ := windows.UTF16PtrFromString("open")
	u, err := windows.UTF16PtrFromString(url)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, verb, u, nil, nil, windows.SW_SHOWNORMAL)
}

func appWindow(url string) (list []*exec.Cmd) {
	for _, name := range []string{"msedge.exe", "chrome.exe"} {
		for _, root := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
			k, err := registry.OpenKey(root, `SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths\`+name, registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			path, _, err := k.GetStringValue("")
			k.Close()
			if err == nil && path != "" {
				list = append(list, exec.Command(strings.Trim(path, `"`), appArgs(url)...))
			}
		}
	}
	return list
}
