// PopDock: 작업표시줄 아이콘을 누르면 앱 목록이 세로 메뉴로 뜨는 런처.
//
// 사용법:
//
//	popdock.exe --group 게임          해당 그룹의 팝업을 띄웁니다.
//	popdock.exe --make-shortcut 게임  작업표시줄에 고정할 .lnk 를 만듭니다.
//	popdock.exe --about               프로그램 소개(버전, GitHub 주소)를 보여 줍니다.
package main

import (
	_ "embed"
	"flag"
	"fmt"
	"hash/fnv"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

//go:embed assets/game.ico
var gameIcon []byte

func main() {
	SetLang(ResolveLang("")) // 설정을 읽기 전까지는 시스템 언어

	cfgPath, pathErr := ConfigPath()
	var cfg *Config
	var cfgErr error
	if pathErr == nil {
		if cfg, cfgErr = LoadConfig(cfgPath); cfgErr == nil {
			SetLang(ResolveLang(cfg.Language))
		}
	}

	fs := flag.NewFlagSet("popdock", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	group := fs.String("group", "", "")
	mk := fs.String("make-shortcut", "", "")
	icon := fs.String("icon", "", "")
	about := fs.Bool("about", false, "")
	ver := fs.Bool("version", false, "")
	if err := fs.Parse(os.Args[1:]); err != nil {
		showMessage(appName, T("usage"))
		os.Exit(2)
	}

	if *about || *ver {
		showMessage(T("about_title"), aboutText(false))
		return
	}

	if pathErr != nil {
		showMessage(appName, T("err_config_path", pathErr.Error()))
		os.Exit(1)
	}

	if *mk != "" {
		iconPath, err := resolveIcon(*mk, *icon, filepath.Dir(cfgPath))
		if err != nil {
			showMessage(appName, T("err_icon_prepare", err.Error()))
			os.Exit(1)
		}
		lnk, err := makeShortcut(*mk, filepath.Dir(cfgPath), iconPath)
		if err != nil {
			showMessage(appName, T("err_shortcut", err.Error()))
			os.Exit(1)
		}
		showMessage(appName, T("shortcut_created", lnk))
		return
	}

	if cfgErr != nil {
		showMessage(appName, T("err_config_read", cfgPath, cfgErr.Error()))
		os.Exit(1)
	}

	name := strings.TrimSpace(*group)
	if name == "" {
		if len(cfg.Groups) > 0 {
			name = cfg.Groups[0].Name
		} else {
			name = T("default_group")
		}
	}

	// 팝업이 떠 있는 상태에서 작업표시줄 아이콘을 다시 누르면
	// 포커스 상실로 팝업이 닫힌 직후 새 프로세스가 뜨므로, 곧바로 다시 열지 않습니다(토글 동작).
	if recentlyClosed(name, 400*time.Millisecond) {
		return
	}

	gi := cfg.EnsureGroup(name)
	if err := runPopup(cfg, &cfg.Groups[gi], func() { markClosed(name) }); err != nil {
		showMessage(appName, err.Error())
		os.Exit(1)
	}
}

func closedMarker(group string) string {
	h := fnv.New32a()
	h.Write([]byte(strings.ToLower(group)))
	return filepath.Join(os.TempDir(), fmt.Sprintf("popdock-%08x.closed", h.Sum32()))
}

func markClosed(group string) {
	_ = os.WriteFile(closedMarker(group), []byte(strconv.FormatInt(time.Now().UnixMilli(), 10)), 0o644)
}

func recentlyClosed(group string, within time.Duration) bool {
	b, err := os.ReadFile(closedMarker(group))
	if err != nil {
		return false
	}
	ms, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
	if err != nil {
		return false
	}
	return time.Since(time.UnixMilli(ms)) < within
}

// resolveIcon 은 바로가기에 쓸 아이콘 경로를 정합니다. 빈 문자열이면 exe 자신의 아이콘을 씁니다.
// --icon game 이거나, 지정이 없을 때 그룹 이름이 "게임"/"game(s)" 이면 내장 게임패드 아이콘을 씁니다.
func resolveIcon(group, flagVal, cfgDir string) (string, error) {
	useGame := strings.EqualFold(flagVal, "game")
	if flagVal == "" {
		switch strings.ToLower(strings.TrimSpace(group)) {
		case "게임", "game", "games":
			useGame = true
		}
	}
	if !useGame {
		return flagVal, nil // 직접 지정한 .ico 경로 또는 빈 값
	}
	dir := filepath.Join(cfgDir, "icons")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	p := filepath.Join(dir, "game.ico")
	return p, os.WriteFile(p, gameIcon, 0o644)
}
