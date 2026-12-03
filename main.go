// TaskDrawer: 작업표시줄 아이콘을 누르면 앱 목록이 세로 메뉴로 뜨는 런처.
//
// 사용법:
//
//	taskdrawer.exe --group 게임          해당 그룹의 팝업을 띄웁니다.
//	taskdrawer.exe --make-shortcut 게임  작업표시줄에 고정할 .lnk 를 만듭니다.
package main

import (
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

const usage = `사용법:
  taskdrawer.exe --group <그룹이름>
  taskdrawer.exe --make-shortcut <그룹이름>`

func main() {
	fs := flag.NewFlagSet("taskdrawer", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	group := fs.String("group", "", "")
	mk := fs.String("make-shortcut", "", "")
	if err := fs.Parse(os.Args[1:]); err != nil {
		showMessage("TaskDrawer", usage)
		os.Exit(2)
	}

	cfgPath, err := ConfigPath()
	if err != nil {
		showMessage("TaskDrawer", "설정 경로를 알 수 없습니다: "+err.Error())
		os.Exit(1)
	}

	if *mk != "" {
		lnk, err := makeShortcut(*mk, filepath.Dir(cfgPath))
		if err != nil {
			showMessage("TaskDrawer", "바로가기 생성 실패: "+err.Error())
			os.Exit(1)
		}
		showMessage("TaskDrawer", "바로가기를 만들었습니다.\n\n"+lnk+
			"\n\n이 파일을 작업표시줄로 끌어다 놓아 고정하세요.")
		return
	}

	cfg, err := LoadConfig(cfgPath)
	if err != nil {
		showMessage("TaskDrawer", "설정 파일을 읽을 수 없습니다:\n"+cfgPath+"\n\n"+err.Error())
		os.Exit(1)
	}

	name := strings.TrimSpace(*group)
	if name == "" {
		if len(cfg.Groups) > 0 {
			name = cfg.Groups[0].Name
		} else {
			name = "기본"
		}
	}

	// 팝업이 떠 있는 상태에서 작업표시줄 아이콘을 다시 누르면
	// 포커스 상실로 팝업이 닫힌 직후 새 프로세스가 뜨므로, 곧바로 다시 열지 않습니다(토글 동작).
	if recentlyClosed(name, 400*time.Millisecond) {
		return
	}

	gi := cfg.EnsureGroup(name)
	if err := runPopup(cfg, &cfg.Groups[gi], func() { markClosed(name) }); err != nil {
		showMessage("TaskDrawer", err.Error())
		os.Exit(1)
	}
}

func closedMarker(group string) string {
	h := fnv.New32a()
	h.Write([]byte(strings.ToLower(group)))
	return filepath.Join(os.TempDir(), fmt.Sprintf("taskdrawer-%08x.closed", h.Sum32()))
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
