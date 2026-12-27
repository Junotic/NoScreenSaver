// Package app은 트레이 메뉴와 2초마다 도는 판정 루프다.
package app

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"runtime"
	"time"

	"fyne.io/systray"

	"github.com/Junotic/NoScreenSaver/internal/art"
	"github.com/Junotic/NoScreenSaver/internal/core"
	"github.com/Junotic/NoScreenSaver/internal/platform"
)

const tick = 2 * time.Second

type saverRun struct {
	cmd     *exec.Cmd
	done    chan error
	started time.Time
	manual  bool // 사용자가 직접 시작: 업무시간에도 끄지 않는다
	system  bool // OS 보호기
	lock    bool
}

type engine struct {
	clock    func() time.Time
	set      core.Settings
	setMod   time.Time
	over     core.Override
	mode     core.Mode
	awake    bool
	allowed  time.Time // Allow가 시작된 때. 유휴 시간은 여기서부터 센다
	lastTick time.Time
	saver    *saverRun
	retry    time.Time // 보호기가 바로 죽으면 이때까지 다시 시도하지 않는다
	problem  string
	face     string // 지금 보이는 아이콘과 문구. 달라질 때만 바꾼다

	status, auto, hour, holiday, start, settings, login, quit *systray.MenuItem
}

func Run(clock func() time.Time) {
	e := &engine{clock: clock, set: core.Defaults(), mode: -1}
	stop, stopped := make(chan struct{}), make(chan struct{})
	systray.Run(func() {
		e.menu()
		go func() {
			defer close(stopped)
			e.loop(stop)
		}()
	}, func() {
		close(stop)
		<-stopped
	})
}

func (e *engine) menu() {
	e.status = systray.AddMenuItem("오리 출근 준비 중", "")
	e.status.Disable()
	systray.AddSeparator()
	e.auto = systray.AddMenuItemCheckbox("근무표대로", "", true)
	e.hour = systray.AddMenuItemCheckbox("한 시간 특근 (화면 유지)", "", false)
	e.holiday = systray.AddMenuItemCheckbox("오늘은 오리 휴무", "", false)
	systray.AddSeparator()
	e.start = systray.AddMenuItem("지금 화면보호기 시작", "")
	e.settings = systray.AddMenuItem("근무표 설정...", "")
	e.login = systray.AddMenuItemCheckbox("컴퓨터를 켜면 자동 실행", "", platform.AutoStart())
	systray.AddSeparator()
	e.quit = systray.AddMenuItem("오리 퇴근시키기 (종료)", "")
}

func (e *engine) loop(stop <-chan struct{}) {
	if err := platform.SuspendOSSaver(); err != nil && !platform.PolicyManaged() {
		log.Println("OS 화면보호기 중지 실패:", err)
	}
	if _, err := os.Stat(platform.SettingsPath()); os.IsNotExist(err) && platform.SecureSaver() {
		// 잠금이 걸리는 화면보호기를 쓰던 사람의 보안 수준을 낮추지 않는다.
		s := core.Defaults()
		s.LockOnResume = true
		if err := core.Save(platform.SettingsPath(), s); err != nil {
			log.Println(err)
		}
	}
	click := make(chan struct{}, 1)
	systray.SetOnTapped(func() {
		select {
		case click <- struct{}{}:
		default:
		}
	})
	t := time.NewTicker(tick)
	defer t.Stop()
	defer e.shutdown()
	for {
		e.step()
		var done chan error
		if e.saver != nil {
			done = e.saver.done
		}
		select {
		case <-stop:
			return
		case <-t.C:
		case err := <-done:
			e.saverEnded(err)
		case <-click:
			e.openSettings()
		case <-e.settings.ClickedCh:
			e.openSettings()
		case <-e.auto.ClickedCh:
			e.override(core.Auto, time.Time{})
		case <-e.hour.ClickedCh:
			e.override(core.Awake, e.clock().Add(time.Hour))
		case <-e.holiday.ClickedCh:
			e.override(core.Holiday, core.Midnight(e.clock()))
		case <-e.start.ClickedCh:
			e.startSaver(true)
		case <-e.login.ClickedCh:
			if err := platform.SetAutoStart(!platform.AutoStart()); err != nil {
				log.Println("자동 실행 설정 실패:", err)
			}
		case <-e.quit.ClickedCh:
			systray.Quit()
		}
	}
}

func (e *engine) override(k core.OverrideKind, until time.Time) {
	e.over = core.Override{Kind: k, Until: until}
}

func (e *engine) step() {
	e.reload()
	now := e.clock()
	// 절전에서 깨어났거나 시각이 바뀌었으면 자리 비움을 처음부터 다시 센다.
	// Round(0)으로 단조 시계를 떼어 절전 중에 흐른 시간도 보이게 한다.
	wall := time.Now().Round(0)
	if gap := wall.Sub(e.lastTick); gap > 30*time.Second || gap < -time.Second {
		e.allowed = time.Now()
	}
	e.lastTick = wall

	phase, kind := core.PhaseAt(now, e.set), e.over.At(now)
	if kind == core.Auto {
		e.over = core.Override{}
	}
	policy := platform.PolicyManaged()
	mode := core.Resolve(phase, kind, platform.Locked(), policy)
	if mode != e.mode {
		log.Printf("모드: %v (시간대 %v)", mode, phase)
		e.enter(mode)
	}
	if want := mode == core.Block; want != e.awake {
		err := platform.SetAwake(want)
		e.awake = want && err == nil
		if err != nil && e.problem == "" {
			log.Println("화면 유지 실패:", err)
			e.problem = err.Error()
		} else if err == nil {
			e.problem = ""
		}
	}
	if e.saver == nil && mode == core.Allow && time.Now().After(e.retry) {
		if idle, ok := platform.Idle(); ok && core.ShouldStart(mode, idle, time.Since(e.allowed), e.set.IdleMinutes, false) && !platform.Busy() {
			e.startSaver(false)
		}
	}
	e.show(now, phase, kind, policy)
}

// enter는 모드가 바뀌는 순간에 할 일이다.
func (e *engine) enter(mode core.Mode) {
	if mode == core.Block && e.saver != nil && !e.saver.manual {
		e.stopSaver()
	}
	if mode == core.Allow {
		e.allowed = time.Now()
	}
	e.mode = mode
}

// reload는 설정 창(다른 프로세스)이 저장한 내용을 받아들인다.
func (e *engine) reload() {
	st, err := os.Stat(platform.SettingsPath())
	if err != nil || st.ModTime().Equal(e.setMod) {
		return
	}
	e.setMod = st.ModTime()
	s, err := core.Load(platform.SettingsPath())
	if err != nil {
		log.Println(err)
	}
	e.set = s
}

func (e *engine) startSaver(manual bool) {
	if e.saver != nil {
		return
	}
	cmd, system, err := SaverCommand(e.set, core.PhaseAt(e.clock(), e.set) == core.Lunch)
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		log.Println("화면보호기 시작 실패:", err)
		e.retry = time.Now().Add(5 * time.Minute)
		return
	}
	log.Println("화면보호기 시작")
	r := &saverRun{cmd: cmd, done: make(chan error, 1), started: time.Now(), manual: manual, system: system, lock: e.set.LockOnResume && platform.CanLock}
	go func() { r.done <- cmd.Wait() }()
	e.saver = r
}

// SaverCommand는 설정에 맞는 화면보호기 실행 명령을 만든다.
func SaverCommand(s core.Settings, lunch bool) (cmd *exec.Cmd, system bool, err error) {
	if s.Saver != core.SaverDuck || !platform.DuckSaver {
		cmd, err = platform.SystemSaverCmd(s.Saver)
		return cmd, true, err
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, false, err
	}
	args := []string{"--saver"}
	if lunch {
		args = append(args, "--lunch")
	}
	if s.LockOnResume {
		args = append(args, "--lock")
	}
	return exec.Command(exe, args...), false, nil
}

func (e *engine) saverEnded(err error) {
	r := e.saver
	e.saver = nil
	e.allowed = time.Now()
	log.Println("화면보호기 끝", err)
	if err != nil && time.Since(r.started) < 3*time.Second {
		e.retry = time.Now().Add(5 * time.Minute)
		return
	}
	if r.system && r.lock { // 내장 보호기는 창을 닫기 전에 스스로 잠근다
		if err := platform.Lock(); err != nil {
			log.Println("잠금 실패:", err)
		}
	}
}

func (e *engine) stopSaver() {
	r := e.saver
	e.saver = nil
	if r.lock {
		if err := platform.Lock(); err != nil {
			log.Println("잠금 실패:", err)
		}
	}
	if r.system {
		platform.StopSystemSaver(r.cmd)
	} else {
		_ = r.cmd.Process.Kill()
	}
	<-r.done
	log.Println("업무시간이라 화면보호기를 닫음")
}

func (e *engine) shutdown() {
	if e.saver != nil {
		e.stopSaver()
	}
	_ = platform.SetAwake(false)
	if err := platform.RestoreOSSaver(); err != nil {
		log.Println("OS 화면보호기 복원 실패:", err)
	}
}

func (e *engine) openSettings() {
	exe, err := os.Executable()
	if err == nil {
		c := exec.Command(exe, "--settings")
		if err = c.Start(); err == nil {
			go c.Wait()
		}
	}
	if err != nil {
		log.Println("설정 창 열기 실패:", err)
	}
}

// 날마다 하나씩 돌아가는 오리의 근황. 실제 동작은 뒤에 항상 따로 적는다.
var moods = map[core.Phase][]string{
	core.Work:     {"오리 근무 중", "오리 집중하는 중", "오리 눈 부릅뜬 중", "오리 회의하는 척하는 중", "오리 야무지게 일하는 중"},
	core.Lunch:    {"오리 식사 중", "오리 국밥 먹는 중", "오리 메뉴 고르는 중", "오리 후식 찾는 중", "오리 식곤증과 싸우는 중"},
	core.OffHours: {"오리 퇴근", "오리 반신욕 중", "오리 거품 목욕 중", "오리 물장구치는 중", "오리 연락 두절"},
}

func (e *engine) show(now time.Time, phase core.Phase, kind core.OverrideKind, policy bool) {
	var text, action string
	sprite, badge := art.Tub, art.None
	until := e.over.Until
	switch kind {
	case core.Awake:
		text, sprite, badge = "오리 특근 중", art.Helmet, art.Pin
	case core.Holiday:
		text, badge = "오리 휴무", art.Pin
	default:
		m := moods[phase]
		text = m[now.YearDay()%len(m)]
		sprite = map[core.Phase]art.Sprite{core.Work: art.Helmet, core.Lunch: art.Spoon, core.OffHours: art.Tub}[phase]
		until, _ = core.NextChange(now, e.set)
	}
	if core.Resolve(phase, kind, false, false) == core.Block {
		action = "화면 유지"
	} else {
		action = "자리 비우면 화면보호기"
	}
	if !until.IsZero() {
		if until.YearDay() != now.YearDay() {
			action += fmt.Sprintf(" (%d월 %d일 %s까지)", until.Month(), until.Day(), until.Format("15:04"))
		} else {
			action += " (" + until.Format("15:04") + "까지)"
		}
	}
	switch {
	case policy:
		text, action, badge = "오리 대기 중", "회사 정책이 화면보호기를 관리합니다", art.Alert
	case e.problem != "":
		text, action, badge = "오리 당황함", e.problem, art.Alert
	}
	line := text + " - " + action
	face := fmt.Sprint(line, sprite[0], badge, kind, platform.AutoStart())
	if face == e.face {
		return
	}
	e.face = face
	img := art.Icon(sprite, badge, 2)
	if runtime.GOOS == "windows" {
		systray.SetIcon(art.ICO(img))
	} else {
		systray.SetIcon(art.PNG(img))
	}
	systray.SetTooltip(line)
	e.status.SetTitle(line)
	check(e.auto, kind == core.Auto)
	check(e.hour, kind == core.Awake)
	check(e.holiday, kind == core.Holiday)
	check(e.login, platform.AutoStart())
}

func check(m *systray.MenuItem, on bool) {
	if on {
		m.Check()
	} else {
		m.Uncheck()
	}
}
