// NoScreenSaver: 업무시간에는 화면을 켜 두고, 그 밖의 시간에는 시스템 설정에 맡긴다.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/Junotic/NoScreenSaver/internal/app"
	"github.com/Junotic/NoScreenSaver/internal/core"
	"github.com/Junotic/NoScreenSaver/internal/platform"
	"github.com/Junotic/NoScreenSaver/internal/ui"
)

func main() {
	var (
		settings = flag.Bool("settings", false, "설정 창만 실행")
		test     = flag.Bool("selftest", false, "이 PC에서 각 기능이 동작하는지 출력")
		at       = flag.String("now", "", "지금을 이 시각으로 가정 (시험용, 예: 12:00)")
	)
	flag.Parse()
	platform.Init()
	openLog()
	clock := time.Now
	if *at != "" {
		m, err := core.ParseClock(*at)
		if err != nil {
			log.Fatal(err)
		}
		n := time.Now()
		shift := time.Date(n.Year(), n.Month(), n.Day(), m/60, m%60, 0, 0, n.Location()).Sub(n)
		clock = func() time.Time { return time.Now().Add(shift) }
	}

	var err error
	switch {
	case *test:
		err = selftest()
	case *settings:
		err = ui.Run(platform.SettingsPath(), platform.OpenWindow)
	case !platform.SingleInstance():
		err = ui.Run(platform.SettingsPath(), platform.OpenWindow) // 이미 떠 있으면 다시 실행한 뜻은 "설정을 보여 줘"
	default:
		app.Run(clock)
	}
	if err != nil {
		log.Println("오류:", err)
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// openLog는 모드 전환과 오류만 남긴다. 1MB가 넘으면 하나만 보관하고 새로 쓴다.
func openLog() {
	p := filepath.Join(platform.Dir(), "app.log")
	if os.MkdirAll(platform.Dir(), 0o700) != nil {
		return
	}
	if st, err := os.Stat(p); err == nil && st.Size() > 1<<20 {
		_ = os.Rename(p, p+".old")
	}
	if f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600); err == nil {
		log.SetOutput(f)
	}
}

func selftest() error {
	off, offKnown := platform.DisplayOff()
	saver, saverKnown := platform.OSSaver()
	fmt.Printf("시스템의 화면 끄기: %v (확인 가능: %v)\n시스템 화면보호기: %v (확인 가능: %v)\n", off, offKnown, saver, saverKnown)
	fmt.Printf("잠김: %v\n회사 정책: %v\n", platform.Locked(), platform.PolicyManaged())
	if err := platform.SetAwake(true); err != nil {
		return fmt.Errorf("화면 유지 실패: %w", err)
	}
	if err := platform.SetAwake(false); err != nil {
		return fmt.Errorf("화면 유지 해제 실패: %w", err)
	}
	fmt.Println("화면 유지와 해제: 성공")
	return nil
}
