# PopDock 개발 문서

PopDock 을 고치거나 빌드하려는 사람을 위한 문서입니다. 사용법은 [README.md](README.md) 를 보세요.

- 언어: Go 1.22 이상. 외부 의존성은 `golang.org/x/sys` 하나입니다.
- 대상: 윈도우 64비트(amd64). UI 프레임워크 없이 Win32 와 COM 을 직접 호출합니다(cgo 없음).
- 결과물: 단일 실행 파일 `dist/popdock.exe`

## 빌드와 테스트

```
build.bat         # 윈도우
./build.sh        # 리눅스 / 맥 / Git Bash (크로스 컴파일)
```

푸시하기 전에 아래를 확인합니다. 리눅스에서도 모두 실행됩니다.

```
gofmt -l .
go vet ./... && GOOS=windows go vet ./...
go test ./...
```

`main` 에 푸시하면 GitHub Actions(`.github/workflows/build.yml`)가 두 작업을 실행합니다.

| 작업 | 환경 | 내용 |
|---|---|---|
| `windows-exe` | 리눅스 | vet, 공통 테스트, exe 빌드, `popdock-windows` 업로드 |
| `windows-test` | 윈도우 | 위에서 만든 exe 로 `windows_test.go` 실행 |

윈도우 PC 에서 exe 까지 포함해 테스트하려면 PopDock 을 먼저 종료하고 실행합니다(cmd 기준).

```
dist\popdock.exe --quit
build.bat
set POPDOCK_EXE=%CD%\dist\popdock.exe
go test -count=1 -v ./...
```

`POPDOCK_EXE` 가 없으면 exe 를 실행하는 테스트는 건너뜁니다. 테스트 중에 팝업과 탐색기 창이 잠깐 뜹니다.

## 소스 구성

| 파일 | 역할 |
|---|---|
| `main.go` | 명령줄 해석, 바로가기 아이콘 선택 |
| `config.go` | `config.json` 읽기·쓰기, 그룹과 항목 조작 |
| `jumplist.go` | 점프 목록에 **무엇을** 넣을지 결정, `appID`, `itemID` |
| `i18n.go`, `locales/` | 언어팩 |
| `about.go` | 이름, 버전, 저장소 주소 |
| `host_windows.go` | 상주 프로세스, 프로세스 간 요청 전달, 백그라운드 작업 |
| `ui_windows.go` | 좌클릭 팝업 창과 팝업 안 우클릭 메뉴 |
| `com_windows.go` | COM 도우미, 점프 목록 등록, `.lnk` 만들기 |
| `icon_windows.go` | 점프 목록용 아이콘 파일 만들기 |
| `autostart_windows.go` | 윈도우 시작 시 자동 실행 |
| `ui_other.go` | 윈도우가 아닌 환경용 빈 구현(리눅스에서 vet 와 테스트를 돌리기 위함) |

윈도우 API 가 필요 없는 로직은 `_windows` 가 붙지 않은 파일에 둡니다. 그래야 리눅스에서도 테스트할 수 있습니다.
`_windows` 파일에 넣은 함수를 공통 코드에서 부르면 `ui_other.go` 에도 같은 함수를 추가해야 합니다.

## 동작 구조

### 좌클릭: 상주 프로세스

```
아이콘 클릭 → popdock.exe --group 게임
                 │
                 ├─ 상주 있음 → WM_COPYDATA 로 요청 전달 → 바로 종료
                 │                    └→ 상주 프로세스가 숨겨 둔 창을 표시
                 │
                 └─ 상주 없음 → 이 프로세스가 상주가 됨 → 창 생성, 표시
```

- 상주 프로세스는 창 클래스 `PopDockHost` 로 찾고, 뮤텍스 `Local\PopDockHost` 로 중복 실행을 막습니다.
- 모든 그룹이 팝업 창 하나를 함께 씁니다. 닫을 때 창을 없애지 않고 숨깁니다.
- 설정 파일은 팝업을 열 때마다 다시 읽습니다. 메모장으로 고친 내용이 바로 반영됩니다.

**스레드는 둘로 나뉩니다.**

| 스레드 | 하는 일 |
|---|---|
| UI (메인) | 메시지 루프, 창, 메뉴, 설정 저장 |
| 작업(`worker`) | 아이콘 추출, 점프 목록 등록. `jobs` 채널로 받아 차례로 실행 |

느린 작업은 `jobs` 로 보내 팝업 표시를 막지 않게 합니다. 끝나면 `wmIcon` 메시지로 다시 그립니다.

### 우클릭: 점프 목록

윈도우 셸이 그리는 메뉴라서 PopDock 은 내용을 미리 등록만 합니다. 팝업을 열거나 설정을 바꿀 때, 내용이 달라졌으면 다시 등록합니다.

- 항목을 누르면 셸이 `popdock.exe --group 게임 --open <itemID>` 또는 `--task <이름>` 을 실행합니다.
- `itemID` 는 경로와 인자의 해시입니다. 순서가 바뀌어도 같은 항목을 가리킵니다.
- 실행 항목은 윈도우가 정한 개수(기본 10개)까지만 넣습니다.
- 윈도우의 최근 항목 표시 설정이 꺼져 있으면 사용자 카테고리가 거부됩니다. 이때는 "작업" 영역에 넣습니다.

### AppUserModelID

| 대상 | 값 | 이유 |
|---|---|---|
| 그룹 바로가기(`.lnk`)와 점프 목록 | `lmk.PopDock.<그룹 해시>` | 그룹마다 아이콘과 목록을 분리 |
| 프로세스 | `lmk.PopDock` | 특정 그룹이 아니라 PopDock 으로 보이게 함 |

바로가기와 점프 목록의 값이 같아야 목록이 나타납니다. `appID()` 의 계산 방식을 바꾸면 **사용자가 아이콘을 모두 다시 고정해야 합니다.**

## 명령줄 옵션

| 옵션 | 설명 |
|---|---|
| `--make-shortcut <이름>` | 작업표시줄에 고정할 바로가기 만들기 |
| `--icon game\|<.ico 경로>` | 바로가기 아이콘 지정(`--make-shortcut` 과 함께) |
| `--group <이름>` | 해당 목록 열기. 생략하면 첫 그룹 |
| `--background` | 창 없이 상주만 시작(자동 실행용) |
| `--quit` | 상주 종료 |
| `--about`, `--version` | 프로그램 정보 |
| `--open <itemID>` | 내부용: 점프 목록에서 항목 실행 |
| `--task <이름>` | 내부용: `add`, `edit`, `language`, `autostart`, `about`, `quit` |

## 저장 위치

| 내용 | 위치 |
|---|---|
| 설정 | `%APPDATA%\PopDock\config.json` |
| 바로가기 | `%APPDATA%\PopDock\shortcuts\` |
| 아이콘 | `%APPDATA%\PopDock\icons\` (`item-*`, `menu-*` 는 지워도 다시 생김) |
| 자동 실행 | 레지스트리 `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` 의 `PopDock` |

`config.json` 형식입니다. `args`, `dir`, `language` 는 생략할 수 있습니다.

```json
{
  "language": "auto",
  "groups": [
    {
      "name": "업무",
      "items": [
        { "name": "터미널", "path": "C:\\Windows\\System32\\cmd.exe", "args": "/k", "dir": "C:\\work" }
      ]
    }
  ]
}
```

## 문제 확인

환경변수로 설정 파일과 로그 위치를 바꿀 수 있습니다. 상주 프로세스는 **시작할 때의** 환경변수를 쓰므로 먼저 종료해야 합니다.

```
dist\popdock.exe --quit
set POPDOCK_CONFIG=%TEMP%\popdock-test.json
set POPDOCK_LOG=%TEMP%\popdock.log
dist\popdock.exe --group 테스트
```

로그에는 팝업 표시까지 걸린 시간과 점프 목록·아이콘 오류가 남습니다.

| 증상 | 확인할 것 |
|---|---|
| 우클릭 목록이 없음 | 0.1.0 바로가기인지(다시 고정 필요), 좌클릭을 한 번 했는지, 로그의 `jump list:` |
| 빌드할 때 exe 를 덮어쓸 수 없음 | 상주 중. `--quit` 로 종료 |
| 고친 코드가 반영되지 않음 | 이전 버전이 상주 중. `--quit` 후 다시 실행 |

## 자주 하는 작업

### 버전 올리기

1. `about.go` 의 `version` 과 `versioninfo.json` 의 버전(숫자 두 곳, 문자열 두 곳)을 고칩니다.
2. exe 리소스를 다시 만듭니다.
   ```
   go install github.com/josephspurrier/goversioninfo/cmd/goversioninfo@v1.4.1
   goversioninfo -64 -icon assets/app.ico -o rsrc_windows_amd64.syso versioninfo.json
   ```
3. `go test ./...` 를 실행합니다. 세 곳의 버전이 다르면 실패합니다.

### 언어 추가

1. `locales/en.json` 을 `locales/<언어코드>.json`(예: `ja.json`)으로 복사해 번역합니다. `%s`, `%v`, `\n` 은 그대로 둡니다.
2. `"_name"` 에 메뉴에 표시할 언어 이름을 적습니다.
3. `go test ./...` 로 빠진 키와 서식 지정자를 확인하고 다시 빌드합니다. 메뉴에는 자동으로 나타납니다.

화면에 나오는 문구는 코드에 직접 쓰지 않고 모든 언어팩에 키를 추가한 뒤 `T("키")` 로 씁니다.

### 우클릭 목록에 설정 항목 추가

1. `jumplist.go` 의 `jumpTasks` 에 항목을 추가합니다.
2. `host_windows.go` 의 `runTask` 에서 처리합니다. 팝업 창이 필요하면 `openPopup` 으로 넘기고 `handle` 에서 처리합니다.
3. 언어팩에 문구를, `tools/genuiicons.py` 에 같은 이름의 아이콘을 추가합니다.
4. 팝업 안에서도 쓰려면 `ui_windows.go` 의 `contextMenu` 에도 추가합니다.

### 아이콘 다시 만들기

Pillow 가 필요합니다(`pip install pillow`). 저장소 최상위 폴더에서 실행합니다.

```
python tools/genicon.py      # 게임 그룹 아이콘
python tools/genuiicons.py   # 앱 아이콘, 메뉴 아이콘
```

앱 아이콘을 바꿨다면 위의 `goversioninfo` 명령도 실행합니다.

## 주의할 점

- **점프 목록과 바로가기 식별자는 Wine 9.0 에서 확인할 수 없습니다.** 지원하지 않는 기능이라 윈도우나 CI 에서 확인합니다.
- **COM 호출은 `comInit()` 을 부른 스레드에서만** 합니다. vtable 번호는 인터페이스에 정의된 메서드 순서입니다.
- **메뉴나 대화상자를 띄울 때는 `menuOpen` 을 켭니다.** 그러지 않으면 포커스를 잃은 팝업이 닫힙니다. 그동안 들어온 열기 요청은 메뉴가 끝난 뒤 처리합니다.
- **점프 목록 아이콘은 파일 경로로만 지정할 수 있습니다.** 그래서 `.lnk`, 폴더, 문서의 아이콘을 `.ico` 로 저장해 씁니다.

## 알려진 한계

- 점프 목록에서 지운 항목은 설정에 남아 있어 다음 갱신 때 다시 나타날 수 있습니다.
- 바로가기와 자동 실행에는 exe 의 절대 경로가 들어갑니다. exe 를 옮기면 다시 만들어야 합니다.
- 화면 배율은 상주를 시작할 때의 값을 씁니다. 배율을 바꾸면 PopDock 을 다시 시작해야 선명합니다.
- 드래그로 순서 변경, 이름 변경 화면, 그룹 관리 화면은 아직 없습니다.
