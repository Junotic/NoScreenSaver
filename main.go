// NoScreenSaver: 업무시간에는 화면을 켜 두고, 자리를 비운 점심시간과 퇴근 후에는 오리를 띄운다.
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
	"github.com/Junotic/NoScreenSaver/internal/saver"
	"github.com/Junotic/NoScreenSaver/internal/ui"
)

func main() {
	var (
		runSaver = flag.Bool("saver", false, "화면보호기만 실행")
		lunch    = flag.Bool("lunch", false, "점심시간 오리")
		lock     = flag.Bool("lock", false, "입력으로 끝나면 화면 잠금")
		limit    = flag.Duration("limit", 0, "화면보호기를 이 시간 뒤에 종료 (시험용)")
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
	case *runSaver:
		err = saver.Run(saver.Options{Lunch: *lunch, Lock: *lock, Clock: clock, Limit: *limit})
	case *settings:
		err = openSettings(clock)
	case !platform.SingleInstance():
		err = openSettings(clock) // 이미 떠 있으면 다시 실행한 뜻은 "설정을 보여 줘"
	default:
		app.Run(clock)
	}
	if err != nil {
		log.Println("오류:", err)
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func openSettings(clock func() time.Time) error {
	preview := func() error {
		s, err := core.Load(platform.SettingsPath())
		if err != nil {
			return err
		}
		s.LockOnResume = false
		c, _, err := app.SaverCommand(s, core.PhaseAt(clock(), s) == core.Lunch)
		if err != nil {
			return err
		}
		if err := c.Start(); err != nil {
			return err
		}
		go c.Wait()
		return nil
	}
	return ui.Run(platform.SettingsPath(), preview, platform.OpenURL)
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
	idle, known := platform.Idle()
	fmt.Printf("유휴 시간: %v (확인 가능: %v)\n잠김: %v\n회사 정책: %v\n화면 끄기: %v\n", idle.Round(time.Second), known, platform.Locked(), platform.PolicyManaged(), platform.DisplayOff())
	fmt.Println("다른 앱이 화면 사용 중:", platform.Busy())
	if err := platform.SetAwake(true); err != nil {
		return fmt.Errorf("화면 유지 실패: %w", err)
	}
	fmt.Println("화면 유지: 성공, 요청 중 상태:", platform.Busy())
	if err := platform.SetAwake(false); err != nil {
		return fmt.Errorf("화면 유지 해제 실패: %w", err)
	}
	fmt.Println("화면 유지 해제 후:", platform.Busy())
	return nil
}
