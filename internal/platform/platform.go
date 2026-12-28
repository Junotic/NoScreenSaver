// Package platform은 OS마다 다른 일을 같은 함수 이름으로 제공한다.
//
// 각 OS 파일이 구현하는 함수:
//
//	Init()                          프로세스 시작 시 한 번
//	SetAwake(on) error              화면 꺼짐과 절전 막기
//	SuspendOSSaver, RestoreOSSaver  OS 화면보호기 일시 중지와 복원
//	Locked() bool                   잠금 또는 연결 끊김
//	PolicyManaged() bool            회사 정책이 화면보호기를 관리함
//	DisplayOff() (시간, 확인 여부)  시스템의 디스플레이 끄기 시간
//	OSSaver() (켜짐, 확인 여부)     시스템 화면보호기 설정 여부
//	AutoStart, SetAutoStart         로그인 시 자동 실행
//	SingleInstance() bool           처음 실행된 인스턴스인지
//	Language() string               시스템 화면 언어 (예: ko-KR). 모르면 빈 값
//	OpenURL(url) error              기본 브라우저로 열기
//	appWindow(url) []*exec.Cmd      주소창 없는 창을 여는 명령 후보. 앞에서부터 시도
package platform

import (
	"os"
	"path/filepath"
)

// Dir은 설정과 기록을 두는 폴더다.
func Dir() string {
	d, err := os.UserConfigDir()
	if err != nil {
		d = os.TempDir()
	}
	return filepath.Join(d, "NoScreenSaver")
}

func SettingsPath() string { return filepath.Join(Dir(), "settings.json") }

// OpenWindow는 주소를 프로그램 창처럼 연다. Edge나 Chrome의 앱 창을 쓰고, 없으면 기본 브라우저로 연다.
func OpenWindow(url string) error {
	for _, c := range appWindow(url) {
		if c.Start() == nil {
			go c.Wait()
			return nil
		}
	}
	return OpenURL(url)
}

// appArgs는 Chromium 계열 브라우저에 공통인 옵션이다.
func appArgs(url string) []string { return []string{"--app=" + url, "--no-first-run"} }
