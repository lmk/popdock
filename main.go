// PopDock: 작업표시줄 아이콘을 누르면 앱 목록이 세로 메뉴로 뜨는 런처.
//
// 사용법:
//
//	popdock.exe --group 게임          해당 그룹의 팝업을 띄웁니다.
//	popdock.exe --make-shortcut 게임  작업표시줄에 고정할 .lnk 를 만듭니다.
//	popdock.exe --quit                상주 중인 PopDock 을 끝냅니다.
//	popdock.exe --about               프로그램 소개(버전, GitHub 주소)를 보여 줍니다.
package main

import (
	_ "embed"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
)

//go:embed assets/game.ico
var gameIcon []byte

func main() {
	setProcessIdentity()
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
	open := fs.String("open", "", "")              // 점프 목록: 항목 실행(itemID)
	task := fs.String("task", "", "")              // 점프 목록: settings
	background := fs.Bool("background", false, "") // 팝업 없이 상주만 시작(자동 실행용)
	quit := fs.Bool("quit", false, "")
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
	if *quit {
		quitHost()
		return
	}
	if pathErr != nil {
		fail(T("err_config_path", pathErr.Error()))
	}

	if *mk != "" {
		iconPath, err := resolveIcon(*mk, *icon, filepath.Dir(cfgPath))
		if err != nil {
			fail(T("err_icon_prepare", err.Error()))
		}
		lnk, err := makeShortcut(*mk, filepath.Dir(cfgPath), iconPath)
		if err != nil {
			fail(T("err_shortcut", err.Error()))
		}
		showMessage(appName, T("shortcut_created", lnk))
		return
	}

	if cfgErr != nil {
		showMessage(appName, T("err_config_read", cfgPath, cfgErr.Error()))
		if *task != "" { // 설정을 누른 경우에는 바로 고칠 수 있게 파일을 엽니다.
			_ = editConfig(&Config{path: cfgPath})
		}
		os.Exit(1)
	}

	var err error
	switch {
	case *open != "":
		g := &cfg.Groups[cfg.EnsureGroup(cfg.groupOrDefault(*group))]
		it := g.FindItem(*open)
		if it == nil {
			fail(T("err_item_gone"))
		}
		launchItem(*it)
	case *background:
		err = openPopup(cfgPath, "", "background")
	case *task != "":
		// 이전 버전이 등록한 목록(add, edit 등)을 눌러도 설정 메뉴를 엽니다.
		err = openPopup(cfgPath, *group, "settings")
	default:
		err = openPopup(cfgPath, *group, "")
	}
	if err != nil {
		fail(err.Error())
	}
}

func fail(text string) {
	showMessage(appName, text)
	os.Exit(1)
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
