# NoScreenSaver 개발 지침

업무시간에만 시스템의 화면 꺼짐과 화면보호기를 멈추는 트레이 프로그램. 그 밖의 시간에는 시스템 설정에 맡긴다. Windows가 우선이고 macOS와 Linux도 지원한다.

## 원칙

- 업무시간이 아니면 아무것도 하지 않는다. 화면보호기를 직접 띄우거나 모니터를 직접 끄지 않는다.
- 가볍게: Go 표준 라이브러리를 우선한다. 새 의존성은 꼭 필요할 때만 넣고 `THIRD_PARTY_LICENSES.txt`도 고친다.
- 가상 키/마우스 입력을 쓰지 않는다. 다른 앱의 자리 비움 판정과 보안 잠금까지 무력화한다.
- 조직 정책(`PolicyManaged`)을 우회하지 않는다. 정책이 있으면 화면 유지도 하지 않는다.
- 외부 네트워크 통신을 하지 않는다. 설정 서버는 이 PC의 localhost에서만 연다.
- 시스템 전역 전원 설정과 HKLM을 바꾸지 않는다. 관리자 권한을 요구하지 않는다.
- UI 문구는 코드에 쓰지 않고 `internal/i18n/lang/*.json`에 둔다. 문구를 더하면 모든 언어에 넣는다(테스트가 확인). 로그와 `--selftest`는 한국어. 재미있는 문구 옆에 실제 동작을 항상 함께 적는다.

## 구조

| 위치 | 역할 |
|---|---|
| `main.go` | 실행 모드 선택: 트레이(기본), `--settings`, `--selftest` |
| `internal/core` | 시간표와 규칙. 순수 함수만 두고 현재 시각은 인자로 받는다 |
| `internal/app` | 트레이 메뉴, 2초마다 도는 판정 루프. 상태 변경은 이 루프에서만 한다 |
| `internal/platform` | OS별 구현. 함수 목록은 `platform.go` 주석 참고 |
| `internal/i18n` | 언어 파일과 시스템 언어 고르기. 없는 언어는 영어 |
| `internal/art` | 오리 픽셀 그림, 트레이 아이콘 |
| `internal/ui` | 설정 페이지. Edge나 Chrome의 앱 창(`--app`)으로 열고, 없으면 기본 브라우저로 연다. 창이 닫히면 종료 |

설정 창은 같은 실행 파일을 별도 프로세스로 띄운다. 트레이 본체는 작게 유지되고, 끝나면 메모리가 반환된다. 설정은 `settings.json`의 수정 시각을 보고 다시 읽는다.

## 동작 규칙

`core.KeepOn`의 우선순위: 잠금/정책이면 끔, 수동 전환, 시간표의 업무시간이면 켬.

- 시간표는 요일마다 따로 둔다(`days[0]`이 일요일). 점심시간이 없는 날도 있다. 자정을 넘는 근무는 지원하지 않는다.
- 첫 버전의 설정(모든 요일 공통)은 `core.parse`가 요일별로 옮긴다.
- 예약 타이머를 쓰지 않고 매번 현재 시각으로 다시 판정한다. 절전 복귀와 시각 변경에 스스로 맞춰진다.
- 언어를 직접 골라 저장하면 `unlocked`에 쌓이고, 그 언어의 테마를 어느 언어에서나 고를 수 있다. 테마 이름은 언어 코드다. 시스템 언어를 따르는 동안에는 아무것도 열리지 않는다. 테마는 설정 창의 색과 그림만 바꾼다.
- 언어를 더할 때: `lang/*.json`, `i18n.Codes`, `art.Foods`, `index.html`의 테마 색과 `RULES`.
- 이스터에그(`egg`, `eggRule`)는 음식, 날씨, 직장 생활 같은 소재로 쓴다. 특정 국민을 깎아내리는 표현과 실존 정치인은 쓰지 않는다. 상표 로고나 원작 글꼴도 넣지 않는다.
- 북한말(`ko-KP`)은 점심시간이 없다. 동작이 바뀌는 유일한 이스터에그이며 `Settings.day`가 처리한다. 저장된 점심시간은 지우지 않는다.
- 수동 전환은 만료 시각이 있고 저장하지 않는다.

## Windows에서 확인한 사실

- `SetThreadExecutionState`는 화면보호기를 막지 않는다(MS 문서). 전원 요청에 더해 `SPI_SETSCREENSAVEACTIVE`로 OS 보호기를 끈다.
- 위 호출에 `fWinIni=0`을 주면 레지스트리는 바뀌지 않는다. 업무시간이 끝나거나 종료할 때 복원하고, 강제 종료됐으면 표시 파일(`restore-windows-saver`)을 보고 다음 실행 때 복원한다.
- `CallNtPowerInformation(SystemExecutionState)`에는 다른 프로세스의 화면 유지 요청도 보인다. 프로세스가 죽으면 요청은 바로 풀린다.

## 아직 확인하지 못한 것

- 한국어와 영어 외 번역의 자연스러움. 특히 클링온어
- 디스플레이 끄기 시간을 넘긴 실제 장시간 화면 유지, 절전 복귀, 모니터 연결 해제
- macOS와 실제 Linux 데스크톱에서의 사용
- 회사 정책이 적용된 PC

## 문서

기본은 `README.md`(한국어)이고 나머지 언어는 `docs/readme/`의 요약판이다. 동작이 바뀌면 함께 고친다.

## 명령

```sh
go test ./...
GOOS=linux go vet ./...                       # Windows에서 Linux 코드 검사
go build -trimpath -ldflags "-s -w -H windowsgui" -o dist/NoScreenSaver.exe .
go run ./tools/shots                          # docs/의 그림 다시 만들기
go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64,arm64   # 아이콘과 매니페스트
```

시험용 옵션: `--now=12:58`로 시각을 가정한다. macOS 코드는 cgo라 GitHub Actions에서만 빌드된다.

릴리스: `packaging/release-notes.md`와 `winres/winres.json`의 버전을 고치고 `go-winres`를 다시 실행한 뒤 `v1.2.3` 형식의 태그를 푸시한다. `release.yml`이 OS별 파일을 올린다. macOS 작업만 실패하면 그 작업만 다시 실행한다.
