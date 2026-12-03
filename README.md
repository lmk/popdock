# PopDock

**한국어** | [English](README.en.md)

작업표시줄에 고정한 아이콘을 누르면 그 위로 **세로 메뉴(앱 목록)** 가 열리는 윈도우용 런처입니다.
Go 로 작성한 단일 exe(약 2.5MB)이며 런타임 설치가 필요 없습니다.

## 사용법

1. `popdock.exe --make-shortcut 게임` 실행 → `%APPDATA%\PopDock\shortcuts\게임.lnk` 생성
2. 그 `.lnk` 를 작업표시줄로 끌어다 놓아 고정
3. 고정한 아이콘 클릭 → 팝업 표시
   - 파일(.exe, .lnk, 폴더 등)을 팝업으로 **끌어다 놓으면** 항목 추가
   - 항목 클릭: 실행 후 팝업 닫힘 / 바깥 클릭·Esc: 닫힘
   - 우클릭: 삭제, 위/아래 이동, 파일 추가, 고정 모드, 설정 파일 편집(이름 변경 등), **언어 선택**, **PopDock 소개**
   - 방향키 + Enter, 마우스 휠 스크롤 지원

`게임` 그룹은 폴더 위에 게임패드가 있는 내장 아이콘(`assets/game.ico`)이 자동 적용됩니다.
다른 그룹에 쓰려면 `--make-shortcut 업무 --icon game` 또는 `--icon C:\\경로\\my.ico` 를 지정하세요.
(아이콘은 `tools/genicon.py` 로 다시 만들 수 있습니다.)

그룹을 더 만들려면 `--make-shortcut 업무` 처럼 이름만 바꿔 다시 실행하면 됩니다.

설정 파일: `%APPDATA%\PopDock\config.json` (환경변수 `POPDOCK_CONFIG` 로 경로 변경 가능)

## 프로그램 소개 / 버전

- 팝업에서 **우클릭 → `PopDock 소개...`** 를 누르면 이름, 버전, GitHub 주소가 표시됩니다. `예`를 누르면 GitHub 페이지가 열립니다.
- 명령줄에서는 `popdock.exe --about` (또는 `--version`) 으로 같은 내용을 볼 수 있습니다.
- 프로그램 정보: PopDock / 버전은 `about.go` 의 `version` (현재 0.1.0) / https://github.com/lmk/popdock

## 언어 (Language)

한국어와 영어를 지원합니다. 기본값은 **시스템 언어를 따르며**(한국어가 아니면 영어), 팝업에서 **우클릭 → `언어 (Language)`** 로 바꾸면 설정 파일에 저장됩니다.

```json
{ "language": "auto" }   // "auto"(기본) | "ko" | "en"
```

언어팩은 `locales/` 폴더의 JSON 파일입니다(exe 에 포함되어 빌드됨). 새 언어를 추가하려면:

1. `locales/en.json` 을 `locales/<언어코드>.json` (예: `ja.json`) 으로 복사해 값을 번역합니다. `%s`, `%v` 같은 서식 지정자와 `\n` 은 그대로 두세요.
2. `"_name"` 에 메뉴에 표시할 언어 이름(예: `"日本語"`)을 적습니다.
3. 다시 빌드하면 언어 메뉴에 자동으로 나타납니다. `go test ./...` 가 빠진 키나 서식 지정자 불일치를 검사해 줍니다.

## 빌드

```
./build.sh        # 리눅스/맥/Git Bash
build.bat         # 윈도우 (cmd 더블클릭 가능)
# 결과: dist/popdock.exe (Go 1.22+ 필요)
```

버전을 빌드 시점에 지정하려면 `-ldflags "-X main.version=1.2.3"` 을 추가하면 됩니다(기본값은 `about.go` 의 `version`).

Go 가 없다면 GitHub Actions(`build` 워크플로)가 만든 `popdock-windows` 아티팩트를 받으면 됩니다.

## 알려진 한계 / 확인 필요

- 윈도우 GUI 를 개발 환경에서 직접 실행해 보지 못했습니다. 팝업 위치, 아이콘 표시, 포커스 닫힘 동작은 실제 윈도우에서 확인이 필요합니다.
- 같은 exe 를 인자만 다르게 여러 개 고정하면 작업표시줄이 하나로 합쳐 보일 수 있습니다(AppUserModelID 문제). 실제로 그렇다면 그룹별 AppUserModelID 지정으로 해결할 예정입니다.
- 드래그로 순서 변경, 이름 변경 UI, 그룹 관리 UI 는 이후 버전 범위입니다.
