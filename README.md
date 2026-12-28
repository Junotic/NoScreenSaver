**한국어** | [English](docs/readme/README.en.md) | [日本語](docs/readme/README.ja.md) | [简体中文](docs/readme/README.zh-CN.md) | [繁體中文](docs/readme/README.zh-TW.md) | [Español](docs/readme/README.es.md) | [Français](docs/readme/README.fr.md) | [Deutsch](docs/readme/README.de.md) | [Italiano](docs/readme/README.it.md) | [Português (Brasil)](docs/readme/README.pt.md) | [Русский](docs/readme/README.ru.md) | [Українська](docs/readme/README.uk.md) | [Polski](docs/readme/README.pl.md) | [Nederlands](docs/readme/README.nl.md) | [Türkçe](docs/readme/README.tr.md) | [Tiếng Việt](docs/readme/README.vi.md) | [Bahasa Indonesia](docs/readme/README.id.md) | [ไทย](docs/readme/README.th.md) | [हिन्दी](docs/readme/README.hi.md) | [العربية](docs/readme/README.ar.md) | [tlhIngan Hol](docs/readme/README.tlh.md)

# NoScreenSaver

**일할 땐 오리가 화면을 지키고, 퇴근하면 시스템 설정대로.**

업무시간에만 모니터 꺼짐과 화면보호기를 멈추는 작은 트레이 프로그램입니다. 업무시간이 아니면 아무것도 건드리지 않으므로, 모니터가 꺼지든 화면보호기가 켜지든 시스템에 설정된 그대로 동작합니다.

![요일마다 근무 시간을 타일로 나타낸 설정 화면](docs/settings.png)

## 오리의 하루

| | 시간대 | 하는 일 |
|:-:|---|---|
| ![안전모를 쓴 오리](docs/duck-work.png) | 업무시간 | 모니터 꺼짐, 절전, 화면보호기를 멈추고 화면을 켜 둡니다 |
| ![숟가락을 문 오리](docs/duck-lunch.png) | 점심시간 | 시스템 설정을 따릅니다 |
| ![욕조에 들어간 오리](docs/duck-off.png) | 퇴근 후, 쉬는 날 | 시스템 설정을 따릅니다 |

- 요일마다 출퇴근과 점심시간을 다르게 정할 수 있습니다. 토요일 오전 근무처럼 점심시간이 없는 날도 됩니다.
- 화면을 잠그면 업무시간이라도 화면 유지를 멈춥니다.
- 21개 언어와 장난으로 넣은 북한말을 지원합니다. 처음에는 시스템 언어를 따르고, 근무표에서 바꿀 수 있습니다. 한국어와 영어 외의 번역은 원어민이 확인하지 않았으니 어색한 표현은 [이슈](https://github.com/Junotic/NoScreenSaver/issues)로 알려 주세요.
- 언어를 직접 고르면 그 나라 국기색과 음식을 담은 테마가 열립니다. 한 번 열어 저장한 테마는 다른 언어에서도 쓸 수 있습니다.

![태국 국기색 배경에서 똠양꿍을 앞에 둔 오리](docs/theme-th.png)

- 언어마다 이스터에그가 숨어 있습니다. 오리를 누르거나 근무표를 이리저리 고쳐 보세요. 모두 장난이며 스타트렉 테마는 비공식 팬 테마입니다.
- 이스터에그 중 실제 동작이 바뀌는 것은 하나뿐입니다. 북한말을 고르면 점심시간을 쓸 수 없어 **점심에도 화면을 켜 둡니다.** 다른 언어로 바꾸면 정해 둔 점심시간이 되살아납니다.

퇴근 후 모니터가 꺼지려면 시스템에 화면 끄기 시간이 정해져 있어야 합니다. Windows 11은 **설정 > 시스템 > 전원**에서 바꿀 수 있고, 지금 값은 근무표 화면에서도 볼 수 있습니다.

## 시작하기

1. [최신 릴리스](https://github.com/Junotic/NoScreenSaver/releases/latest)에서 내 OS용 파일을 받아 압축을 풉니다. [직접 빌드](#직접-빌드하기)해도 됩니다.
2. 실행하면 창 없이 트레이에 오리가 나타납니다. Windows 11에서는 처음에 작업표시줄의 `^` 안에 숨어 있을 수 있습니다.
3. 오리를 클릭하면 근무표가 열립니다. 이미 실행 중일 때 프로그램을 다시 실행해도 열립니다. 근무표는 Edge나 Chrome을 이용한 별도 창으로 뜨고, 둘 다 없으면 기본 브라우저에서 열립니다.

아직 코드 서명을 하지 않아 처음 실행할 때 경고가 나올 수 있습니다. Windows는 **추가 정보 > 실행**을 누르고, macOS는 **시스템 설정 > 개인정보 보호 및 보안**에서 실행을 허용하세요.

처음에는 월~금 09:00~18:00, 점심 12:00~13:00으로 정해져 있습니다. 근무표에서 요일을 고르고 타일의 손잡이를 끌거나 시각을 입력한 뒤 저장하세요.

### 트레이 메뉴

| 메뉴 | 동작 |
|---|---|
| 근무표대로 | 정한 시간표를 따릅니다 |
| 한 시간 특근 | 지금부터 1시간 동안 화면을 켜 둡니다 |
| 오늘은 오리 휴무 | 자정까지 쉬는 날로 봅니다 |
| 컴퓨터를 켜면 자동 실행 | 로그인할 때 시작합니다 |

## 지원 환경

| OS | 확인한 범위 |
|---|---|
| Windows 10, 11 | Windows 11에서 실행 시험 (장시간 사용은 시험 전) |
| Linux | 가상 X11 화면에서 자동 시험. 실제 데스크톱은 시험 전 |
| macOS | 빌드와 기본 기능만 자동 시험. 실제 사용은 시험 전 |

GNOME은 트레이 아이콘을 보려면 AppIndicator 확장이 필요합니다. `noscreensaver --selftest`를 실행하면 내 컴퓨터에서 되는 기능을 확인할 수 있습니다.

## 가벼움

실행 파일 하나(약 8MB)이고 따로 설치할 것이 없습니다. Windows 11에서 잰 메모리 사용량은 약 17MB입니다.

## 알아 둘 점

- **업무시간에는 자리를 비워도 화면이 켜져 있습니다.** 자리를 뜰 때는 직접 잠가 주세요(Windows는 `Win+L`).
- 회사 정책이 화면보호기를 관리하는 Windows PC에서는 정책을 따르고 아무것도 하지 않습니다.
- 마우스나 키보드 입력을 흉내 내지 않습니다. OS가 제공하는 화면 유지 기능만 씁니다.
- 인터넷에 접속하지 않습니다.
- Windows 화면보호기는 업무시간에만 잠시 끄고, 업무시간이 끝나거나 프로그램을 종료하면 되돌립니다. 강제로 종료됐다면 다음에 실행할 때 되돌립니다.

설정과 기록은 다음 폴더에 있습니다.

| OS | 폴더 |
|---|---|
| Windows | `%AppData%\NoScreenSaver` |
| macOS | `~/Library/Application Support/NoScreenSaver` |
| Linux | `~/.config/NoScreenSaver` |

지우려면 트레이 메뉴에서 자동 실행을 끄고 종료한 뒤 실행 파일과 위 폴더를 삭제하세요.

## 직접 빌드하기

[Go](https://go.dev/dl/) 1.27 이상이 필요합니다. macOS에서는 Xcode 명령줄 도구도 필요합니다.

```sh
# Windows
go build -trimpath -ldflags "-s -w -H windowsgui" -o dist/NoScreenSaver.exe .

# macOS, Linux
go build -trimpath -ldflags "-s -w" -o dist/noscreensaver .

# 테스트
go test ./...
```

## 라이선스

[MIT 라이선스](LICENSE)입니다. 저작권 표시와 라이선스 문구를 남기면 누구나 자유롭게 쓰고, 고치고, 배포할 수 있습니다.

사용한 오픈소스의 사용 조건은 [THIRD_PARTY_LICENSES.txt](THIRD_PARTY_LICENSES.txt)에 있습니다.
