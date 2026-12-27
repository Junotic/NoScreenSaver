package app

import (
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/Junotic/NoScreenSaver/internal/core"
)

// 테스트 실행 파일을 다시 띄워 화면보호기 대신 쓴다.
func TestMain(m *testing.M) {
	if os.Getenv("NSS_FAKE_SAVER") != "" {
		time.Sleep(20 * time.Second)
		return
	}
	os.Exit(m.Run())
}

func running(t *testing.T, manual bool) (*engine, *saverRun) {
	exe := os.Getenv("NSS_REAL_SAVER") // 실제 보호기로도 시험할 수 있다
	c := exec.Command(exe, "--saver")
	if exe == "" {
		c = exec.Command(os.Args[0])
		c.Env = append(os.Environ(), "NSS_FAKE_SAVER=1")
	}
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	r := &saverRun{cmd: c, done: make(chan error, 1), started: time.Now(), manual: manual}
	go func() { r.done <- c.Wait() }()
	t.Cleanup(func() { _ = c.Process.Kill() })
	time.Sleep(700 * time.Millisecond)
	return &engine{mode: core.Allow, saver: r}, r
}

func TestWorkClosesSaver(t *testing.T) {
	e, r := running(t, false)
	e.enter(core.Block)
	if e.saver != nil || r.cmd.ProcessState == nil {
		t.Fatal("업무시간이 되면 보호기가 닫혀야 한다")
	}
}

func TestWorkKeepsManualSaver(t *testing.T) {
	e, r := running(t, true)
	e.enter(core.Block)
	if e.saver == nil || r.cmd.ProcessState != nil {
		t.Fatal("직접 시작한 보호기는 닫지 않아야 한다")
	}
}
