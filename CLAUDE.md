# NoScreenSaver 개발 지침

업무시간에는 화면 꺼짐과 화면보호기를 막고, 점심시간과 퇴근 후 자리를 비우면 화면보호기를 띄우는 트레이 프로그램. Windows가 우선이고 macOS와 Linux도 지원한다.

## 원칙

- 가볍게: Go 표준 라이브러리를 우선한다. 새 의존성은 꼭 필요할 때만 넣고 `THIRD_PARTY_LICENSES.txt`도 고친다.
- 가상 키/마우스 입력을 쓰지 않는다. 다른 앱의 자리 비움 판정과 보안 잠금까지 무력화한다.
- 조직 정책(`PolicyManaged`)을 우회하지 않는다. 정책이 있으면 `Rest` 모드로 쉰다.
- 외부 네트워크 통신을 하지 않는다. 설정 서버는 127.0.0.1에서만 연다.
- 시스템 전역 전원 설정과 HKLM을 바꾸지 않는다. 관리자 권한을 요구하지 않는다.
- UI 문구는 한국어. 재미있는 문구 옆에 실제 동작을 항상 함께 적는다.

## 구조

| 위치 | 역할 |
|---|---|
| `main.go` | 실행 모드 선택: 트레이(기본), `--saver`, `--settings`, `--selftest` |
| `internal/core` | 시간표와 규칙. 순수 함수만 두고 현재 시각은 인자로 받는다 |
| `internal/app` | 트레이 메뉴, 2초마다 도는 판정 루프. 상태 변경은 이 루프에서만 한다 |
| `internal/platform` | OS별 구현. 함수 목록은 `platform.go` 주석 참고 |
| `internal/saver` | 화면보호기 창과 입력 감지 |
| `internal/scene` | 화면보호기 그림. 저해상도 버퍼에 그리고 saver가 정수 배로 확대 |
| `internal/art` | 오리 픽셀 그림, 트레이 아이콘 |
| `internal/ui` | 설정 페이지. 기본 브라우저에 열리고 페이지가 닫히면 종료 |

화면보호기와 설정 창은 같은 실행 파일을 별도 프로세스로 띄운다. 트레이 본체는 작게 유지되고, 끝나면 메모리가 반환된다. 설정은 `settings.json`의 수정 시각을 보고 다시 읽는다.

## 동작 규칙

모드 우선순위: 잠금/정책 → `Rest`, 수동 전환, 업무시간 → `Block`, 나머지 → `Allow`.

- 예약 타이머를 쓰지 않고 매번 현재 시각으로 다시 판정한다. 절전 복귀와 시각 변경에 스스로 맞춰진다.
- 보호기 시작 조건: `min(유휴 시간, Allow 진입 후 경과) >= idleMinutes`이고 `Busy()`가 아닐 것.
- 수동 전환은 만료 시각이 있고 저장하지 않는다.
- 사용자가 직접 시작한 보호기는 업무시간이 되어도 닫지 않는다.

## Windows에서 확인한 사실

- `SetThreadExecutionState`는 화면보호기를 막지 않는다(MS 문서). 전원 요청에 더해 `SPI_SETSCREENSAVEACTIVE`로 OS 보호기를 끈다.
- 위 호출에 `fWinIni=0`을 주면 레지스트리는 바뀌지 않는다. 표시 파일(`restore-windows-saver`)이 있어 강제 종료 후에도 다음 정상 종료 때 복원된다.
- `CallNtPowerInformation(SystemExecutionState)`에는 다른 프로세스의 화면 유지 요청도 보인다. 프로세스가 죽으면 요청은 바로 풀린다.
- 백그라운드에서 띄운 창은 키 입력을 못 받을 수 있어, 커서가 그대로인데 마지막 입력 시각이 바뀌면 입력으로 본다.

## 아직 확인하지 못한 것

- 디스플레이 끄기 시간을 넘긴 실제 장시간 화면 유지, 절전 복귀, 모니터 연결 해제
- macOS와 실제 Linux 데스크톱에서의 사용
- 회사 정책이 적용된 PC

## 명령

```sh
go test ./...
GOOS=linux go vet ./...                       # Windows에서 Linux 코드 검사
go build -trimpath -ldflags "-s -w -H windowsgui" -o dist/NoScreenSaver.exe .
go run ./tools/shots                          # docs/의 그림 다시 만들기
go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64,arm64   # 아이콘과 매니페스트
```

시험용 옵션: `--now=12:58`로 시각을 가정하고, `--saver --limit=5s`로 보호기를 잠깐 띄운다. macOS 코드는 cgo라 GitHub Actions에서만 빌드된다.
