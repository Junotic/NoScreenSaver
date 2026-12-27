// Package platform은 OS마다 다른 일을 같은 함수 이름으로 제공한다.
//
// 각 OS 파일이 구현하는 함수:
//
//	Init()                          프로세스 시작 시 한 번
//	SetAwake(on) error              화면 꺼짐과 절전 막기
//	Idle() (time.Duration, bool)    마지막 입력 후 경과. 알 수 없으면 false
//	Locked() bool                   잠금 또는 연결 끊김
//	Busy() bool                     다른 앱의 동영상, 발표, 전체 화면
//	PolicyManaged() bool            회사 정책이 화면보호기를 관리함
//	Lock() error, CanLock           화면 잠금
//	DisplayOff() time.Duration      디스플레이 끄기 시간. 모르면 0
//	SuspendOSSaver, RestoreOSSaver  OS 화면보호기 중지와 복원
//	SystemSavers() []string         OS가 제공하는 보호기 파일 이름
//	SystemSaverCmd(name)            보호기 실행 명령
//	DuckSaver                       내장 오리 보호기 지원 여부
//	AutoStart, SetAutoStart         로그인 시 자동 실행
//	SingleInstance() bool           처음 실행된 인스턴스인지
//	OpenURL(url) error              기본 브라우저로 열기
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
