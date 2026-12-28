//go:build linux || darwin

package platform

import (
	"os"
	"path/filepath"
	"syscall"
	"time"
)

var lockFile *os.File // 프로세스가 끝날 때까지 열어 둔다

func SingleInstance() bool {
	if err := os.MkdirAll(Dir(), 0o700); err != nil {
		return true
	}
	f, err := os.OpenFile(filepath.Join(Dir(), "lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return true
	}
	if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		f.Close()
		return false
	}
	lockFile = f
	return true
}

func PolicyManaged() bool   { return false }
func SuspendOSSaver() error { return nil } // 화면 유지 요청이 OS 보호기까지 막는다
func RestoreOSSaver() error { return nil }

// 시스템 설정을 읽는 방법이 데스크톱마다 달라 모른다고 답한다.
func DisplayOff() (time.Duration, bool) { return 0, false }
func OSSaver() (on, known bool)         { return false, false }

func writeOrRemove(path, body string, on bool) error {
	if !on {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(body), 0o644)
}
