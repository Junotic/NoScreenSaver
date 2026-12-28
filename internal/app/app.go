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

type engine struct {
	clock   func() time.Time
	set     core.Settings
	setMod  time.Time
	over    core.Override
	keep    bool // 화면을 켜 두는 중
	problem string
	face    string // 지금 보이는 아이콘과 문구. 달라질 때만 바꾼다

	status, auto, hour, holiday, settings, login, quit *systray.MenuItem
}

func Run(clock func() time.Time) {
	e := &engine{clock: clock, set: core.Defaults()}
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
	e.settings = systray.AddMenuItem("근무표 설정...", "")
	e.login = systray.AddMenuItemCheckbox("컴퓨터를 켜면 자동 실행", "", platform.AutoStart())
	systray.AddSeparator()
	e.quit = systray.AddMenuItem("오리 퇴근시키기 (종료)", "")
}

func (e *engine) loop(stop <-chan struct{}) {
	restore() // 지난번에 비정상 종료했다면 꺼 둔 화면보호기부터 되돌린다
	click := make(chan struct{}, 1)
	systray.SetOnTapped(func() {
		select {
		case click <- struct{}{}:
		default:
		}
	})
	t := time.NewTicker(tick)
	defer t.Stop()
	defer e.release()
	for {
		e.step()
		select {
		case <-stop:
			return
		case <-t.C:
		case <-click:
			e.openSettings()
		case <-e.settings.ClickedCh:
			e.openSettings()
		case <-e.auto.ClickedCh:
			e.over = core.Override{}
		case <-e.hour.ClickedCh:
			e.over = core.Override{Kind: core.Awake, Until: e.clock().Add(time.Hour)}
		case <-e.holiday.ClickedCh:
			e.over = core.Override{Kind: core.Holiday, Until: core.Midnight(e.clock())}
		case <-e.login.ClickedCh:
			if err := platform.SetAutoStart(!platform.AutoStart()); err != nil {
				log.Println("자동 실행 설정 실패:", err)
			}
		case <-e.quit.ClickedCh:
			systray.Quit()
		}
	}
}

// step은 매번 현재 시각으로 다시 판정한다. 그래서 절전 복귀나 시각 변경에도 저절로 맞춰진다.
func (e *engine) step() {
	e.reload()
	now := e.clock()
	phase, kind := core.PhaseAt(now, e.set), e.over.At(now)
	if kind == core.Auto {
		e.over = core.Override{}
	}
	policy := platform.PolicyManaged()
	if core.KeepOn(phase, kind, platform.Locked(), policy) {
		e.hold(phase)
	} else if e.keep || e.problem != "" {
		e.release()
	}
	e.show(now, phase, kind, policy)
}

func (e *engine) hold(phase core.Phase) {
	// 업무 중에 누가 화면보호기를 새로 켜도 멈추도록 매번 확인한다.
	if err := platform.SuspendOSSaver(); err != nil {
		e.fail(err)
	}
	if e.keep {
		return
	}
	if err := platform.SetAwake(true); err != nil {
		e.fail(err)
		return
	}
	e.keep, e.problem = true, ""
	log.Printf("화면 유지 시작 (시간대 %v)", phase)
}

func (e *engine) fail(err error) {
	if e.problem == "" {
		log.Println("화면 유지 실패:", err)
		e.problem = err.Error()
	}
}

// release는 모든 것을 시스템 설정으로 되돌린다.
func (e *engine) release() {
	if e.keep {
		if err := platform.SetAwake(false); err != nil {
			log.Println("화면 유지 해제 실패:", err)
		}
		log.Println("화면 유지 끝, 시스템 설정을 따름")
	}
	restore()
	e.keep, e.problem = false, ""
}

func restore() {
	if err := platform.RestoreOSSaver(); err != nil {
		log.Println("화면보호기 복원 실패:", err)
	}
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
	action = "시스템 설정대로"
	if core.KeepOn(phase, kind, false, false) {
		action = "화면 유지"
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
