//go:build windows

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// 실제 윈도우에서만 확인할 수 있는 셸 연동 테스트입니다(CI 의 windows-latest 에서 실행).

func utf16le(s string) []byte {
	var b []byte
	for _, u := range utf16.Encode([]rune(s)) {
		b = append(b, byte(u), byte(u>>8))
	}
	return b
}

func TestShortcutHasAppID(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	lnk, err := makeShortcut("테스트 그룹", t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	l, err := createCOM(clsidShellLink, iidShellLinkW)
	if err != nil {
		t.Fatal(err)
	}
	defer l.release()
	pf, err := l.query(iidPersistFile)
	if err != nil {
		t.Fatal(err)
	}
	defer pf.release()
	if err := pf.call(5, uintptr(unsafe.Pointer(utf16p(lnk))), 0); err != nil {
		t.Fatal(err)
	}
	ps, err := l.query(iidPropertyStore)
	if err != nil {
		t.Fatal(err)
	}
	defer ps.release()
	var v propVariant
	if err := ps.call(5, uintptr(unsafe.Pointer(&pkeyAppID)), uintptr(unsafe.Pointer(&v))); err != nil {
		t.Fatal(err)
	}
	if v.Vt != 31 || windows.UTF16PtrToString(v.Str) != appID("테스트 그룹") {
		t.Fatalf("AppUserModelID 가 저장되지 않았습니다: vt=%d", v.Vt)
	}
	buf := make([]uint16, 512)
	if err := l.call(10, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf))); err != nil {
		t.Fatal(err)
	}
	if got := windows.UTF16ToString(buf); got != `--group "테스트 그룹"` {
		t.Fatalf("args=%q", got)
	}
}

func TestJumpListRegistered(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	comInit()
	g := &Group{Name: "점프 테스트"}
	for i := 0; i < 15; i++ { // 표시 한도(기본 10)보다 많이
		g.AddItem(Item{Name: "점프항목" + string(rune('A'+i)), Path: `C:\Windows\System32\notepad.exe`, Args: string(rune('A' + i))})
	}
	g.AddItem(Item{Name: "폴더", Path: `C:\Windows`})
	for i := 0; i < 2; i++ { // 다시 등록해도 성공해야 합니다.
		if err := updateJumpList(appID(g.Name), g.Name, t.TempDir(), jumpItems(g), jumpTasks(g)); err != nil {
			t.Fatal(err)
		}
	}
	files, _ := filepath.Glob(filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Recent\CustomDestinations\*`))
	for _, f := range files {
		b, _ := os.ReadFile(f)
		if bytes.Contains(b, utf16le("점프항목A")) {
			n := 0
			for i := 0; i < 15; i++ {
				if bytes.Contains(b, utf16le("점프항목"+string(rune('A'+i)))) {
					n++
				}
			}
			if !bytes.Contains(b, utf16le(T("menu_settings"))) {
				t.Fatal("설정 항목이 없습니다")
			}
			t.Logf("점프 목록에 등록된 실행 항목: %d개", n)
			return
		}
	}
	t.Fatalf("등록된 점프 목록 파일을 찾지 못했습니다 (파일 %d개)", len(files))
}

// TestHostReuse 는 빌드한 exe 를 여러 번 실행해 상주 프로세스가 재사용되는지 봅니다.
func TestHostReuse(t *testing.T) {
	exe := os.Getenv("POPDOCK_EXE")
	if exe == "" {
		t.Skip("POPDOCK_EXE 가 없습니다")
	}
	dir := t.TempDir()
	cfg := &Config{path: filepath.Join(dir, "config.json")}
	for _, name := range []string{"one", "two", "three"} {
		g := &cfg.Groups[cfg.EnsureGroup(name)]
		for _, p := range []string{"notepad.exe", "cmd.exe", "mspaint.exe", "calc.exe", "control.exe"} {
			g.AddItem(Item{Name: p, Path: `C:\Windows\System32\` + p})
		}
	}
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "log.txt")
	run := func(args ...string) *exec.Cmd {
		c := exec.Command(exe, args...)
		c.Env = append(os.Environ(), "POPDOCK_CONFIG="+cfg.path, "POPDOCK_LOG="+log)
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		return c
	}
	host := run("--group", "one")
	time.Sleep(3 * time.Second)
	for _, g := range []string{"two", "three", "two"} {
		c := run("--group", g)
		done := make(chan error, 1)
		go func() { done <- c.Wait() }()
		select {
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("두 번째 실행이 요청만 넘기고 끝나야 합니다")
		}
		time.Sleep(700 * time.Millisecond)
	}
	// Esc 로 닫히는지(숨겨지는지) 확인합니다.
	hwnd, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(utf16p("PopDockPopup"))), 0)
	visible := func() bool { r, _, _ := user32.NewProc("IsWindowVisible").Call(hwnd); return r != 0 }
	run("--group", "one").Wait()
	time.Sleep(300 * time.Millisecond)
	if !visible() {
		t.Error("팝업이 보여야 합니다")
	}
	pPostMessageW.Call(hwnd, wmKeyDown, vkEscape, 0)
	time.Sleep(200 * time.Millisecond)
	if visible() {
		t.Error("Esc 를 누르면 닫혀야 합니다")
	}
	run("--quit").Wait()
	if err := host.Wait(); err != nil {
		t.Fatalf("host: %v", err)
	}
	b, _ := os.ReadFile(log)
	t.Logf("\n%s", b)
	if n := strings.Count(string(b), "shown"); n != 5 {
		t.Fatalf("팝업 표시 횟수 %d, 기대값 5", n)
	}
	if strings.Contains(string(b), "jump list:") {
		t.Fatal("점프 목록 등록 오류")
	}
}

func TestAutostartToggle(t *testing.T) {
	if autostartEnabled() {
		t.Skip("이미 켜져 있어 사용자 설정을 건드리지 않습니다")
	}
	defer setAutostart(false)
	if err := setAutostart(true); err != nil {
		t.Fatal(err)
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	got, _, _ := k.GetStringValue(appName)
	if want, _ := autostartCommand(); !autostartEnabled() || got != want {
		t.Fatalf("등록값 %q, 기대값 %q", got, want)
	}
	// 작업 관리자에서 끈 상태를 흉내 냅니다.
	a, _, err := registry.CreateKey(registry.CURRENT_USER, approvedKey, registry.SET_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if err := a.SetBinaryValue(appName, []byte{3, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}); err != nil {
		t.Fatal(err)
	}
	if autostartEnabled() {
		t.Fatal("작업 관리자에서 끄면 꺼짐으로 보여야 합니다")
	}
	if err := setAutostart(true); err != nil || !autostartEnabled() {
		t.Fatalf("다시 켜기 실패: %v", err)
	}
	if err := setAutostart(false); err != nil || autostartEnabled() {
		t.Fatalf("끄기 실패: %v", err)
	}
}

// TestBackgroundStart 는 자동 실행처럼 시작하면 창 없이 준비만 하는지 봅니다.
func TestBackgroundStart(t *testing.T) {
	exe := os.Getenv("POPDOCK_EXE")
	if exe == "" {
		t.Skip("POPDOCK_EXE 가 없습니다")
	}
	dir := t.TempDir()
	cfg := &Config{path: filepath.Join(dir, "config.json")}
	cfg.Groups = []Group{{Name: "one", Items: []Item{{Name: "n", Path: `C:\Windows\System32\notepad.exe`}}}}
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "log.txt")
	command := func(args ...string) *exec.Cmd {
		c := exec.Command(exe, args...)
		c.Env = append(os.Environ(), "POPDOCK_CONFIG="+cfg.path, "POPDOCK_LOG="+log)
		return c
	}
	host := command("--background")
	if err := host.Start(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * time.Second)
	hwnd, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(utf16p("PopDockPopup"))), 0)
	visible := func() bool { r, _, _ := user32.NewProc("IsWindowVisible").Call(hwnd); return r != 0 }
	if hwnd == 0 || visible() {
		t.Errorf("창 없이 상주해야 합니다 (hwnd=%x)", hwnd)
	}
	command("--group", "one").Run()
	time.Sleep(300 * time.Millisecond)
	if !visible() {
		t.Error("첫 클릭에 팝업이 보여야 합니다")
	}
	// 점프 목록의 "PopDock 설정...": 팝업은 닫고 메뉴만 엽니다.
	menuVisible := func() bool {
		h, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(utf16p("#32768"))), 0)
		r, _, _ := user32.NewProc("IsWindowVisible").Call(h)
		return h != 0 && r != 0
	}
	command("--group", "one", "--task", "settings").Run()
	time.Sleep(500 * time.Millisecond)
	if visible() || !menuVisible() {
		t.Errorf("설정 메뉴만 보여야 합니다 (팝업 %v, 메뉴 %v)", visible(), menuVisible())
	}
	pPostMessageW.Call(hwnd, 0x1F, 0, 0) // WM_CANCELMODE
	time.Sleep(300 * time.Millisecond)
	if menuVisible() {
		t.Error("취소하면 메뉴가 닫혀야 합니다")
	}
	command("--group", "one").Run()
	time.Sleep(300 * time.Millisecond)
	if !visible() {
		t.Error("설정 메뉴를 닫은 뒤에도 팝업이 열려야 합니다")
	}
	command("--quit").Run()
	if err := host.Wait(); err != nil {
		t.Errorf("host: %v", err)
	}
	b, _ := os.ReadFile(log)
	t.Logf("\n%s", b)
	if strings.Contains(string(b), "jump list:") {
		t.Error("점프 목록 등록 오류")
	}
}

// yellow 는 게임 아이콘 폴더의 노란색 픽셀 수를 셉니다(그림이 제대로 옮겨졌는지 확인용).
func yellow(ico []byte) int {
	n := 0
	w, h := int(ico[6]), int(ico[7])
	px := ico[62 : 62+w*h*4]
	for i := 0; i < len(px); i += 4 {
		if px[i+3] > 200 && px[i+2] > 220 && px[i+1] > 160 && px[i] < 120 {
			n++
		}
	}
	return n
}

func TestJumpIcons(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	comInit()
	dir, out := t.TempDir(), t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	ico := write("game.ico", string(gameIcon))

	// 스팀이 만드는 것과 같은 .url: 적힌 아이콘 파일을 그대로 씁니다.
	steam := write("Counter-Strike 2.url", "[InternetShortcut]\r\nURL=steam://rungameid/730\r\nIconIndex=0\r\nIconFile="+ico+"\r\n")
	if f, i, err := jumpIcon(steam, out); err != nil || f != ico || i != 0 {
		t.Errorf(".url: %q %d %v", f, i, err)
	}

	// .lnk: 셸에서 그림을 꺼내 저장합니다.
	l, err := newLink(`C:\Windows\System32\notepad.exe`, "", ico, 0)
	if err != nil {
		t.Fatal(err)
	}
	pf, err := l.query(iidPersistFile)
	if err != nil {
		t.Fatal(err)
	}
	lnk := filepath.Join(dir, "링크.lnk")
	if err := pf.call(6, uintptr(unsafe.Pointer(utf16p(lnk))), 1); err != nil {
		t.Fatal(err)
	}
	pf.release()
	l.release()
	f, _, err := jumpIcon(lnk, out)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(f)
	if n := yellow(b); n < 100 {
		t.Errorf(".lnk 아이콘 그림이 다릅니다: 노란 픽셀 %d", n)
	} else {
		t.Logf(".lnk: %dx%d, 노란 픽셀 %d", b[6], b[7], n)
	}

	// 아이콘 파일이 사라진 .url, 폴더, 문서도 저장한 .ico 를 윈도우가 읽을 수 있어야 합니다.
	extract := shell32.NewProc("ExtractIconExW")
	broken := write("broken.url", "[InternetShortcut]\r\nURL=https://example.com/\r\nIconFile=C:\\none.ico\r\n")
	for _, p := range []string{broken, `C:\Windows`, write("a.txt", "x")} {
		f, _, err := jumpIcon(p, out)
		if err != nil {
			t.Errorf("%s: %v", p, err)
			continue
		}
		var h uintptr
		extract.Call(uintptr(unsafe.Pointer(utf16p(f))), 0, uintptr(unsafe.Pointer(&h)), 0, 1)
		if h == 0 {
			t.Errorf("%s: 저장한 아이콘을 읽을 수 없습니다", p)
		}
		pDestroyIcon.Call(h)
	}
	for _, e := range jumpTasks(&Group{Name: "g"}) {
		if e.Separator {
			continue
		}
		f, err := menuIcon(e.MenuIcon, out)
		var h uintptr
		if err == nil {
			extract.Call(uintptr(unsafe.Pointer(utf16p(f))), 0, uintptr(unsafe.Pointer(&h)), 0, 1)
		}
		if h == 0 {
			t.Errorf("메뉴 아이콘 %s: %v", e.MenuIcon, err)
		}
		pDestroyIcon.Call(h)
	}
	if exe := os.Getenv("POPDOCK_EXE"); exe != "" {
		if n, _, _ := extract.Call(uintptr(unsafe.Pointer(utf16p(exe))), ^uintptr(0), 0, 0, 0); n == 0 {
			t.Error("exe 에 아이콘이 없습니다")
		}
	}
}

// TestSingleProcessFromShortcuts 는 작업표시줄처럼 그룹별 바로가기를 셸로 실행해도
// 프로세스가 하나만 남는지 봅니다.
func TestSingleProcessFromShortcuts(t *testing.T) {
	exe := os.Getenv("POPDOCK_EXE")
	if exe == "" {
		t.Skip("POPDOCK_EXE 가 없습니다")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	comInit()
	dir := t.TempDir()
	t.Setenv("POPDOCK_CONFIG", filepath.Join(dir, "config.json"))
	log := filepath.Join(dir, "log.txt")
	t.Setenv("POPDOCK_LOG", log)

	count := func() int {
		out, err := exec.Command("tasklist", "/fi", "imagename eq popdock.exe", "/fo", "csv", "/nh").Output()
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(strings.ToLower(string(out)), "popdock.exe")
	}
	if n := count(); n != 0 {
		t.Fatalf("시작 전 프로세스 %d개", n)
	}
	defer func() {
		exec.Command(exe, "--quit").Run()
		time.Sleep(500 * time.Millisecond)
		if n := count(); n != 0 {
			t.Errorf("종료 후 프로세스 %d개", n)
		}
	}()
	var links []string
	for _, g := range []string{"게임", "업무"} {
		l, err := newLink(exe, joinArgs([]string{"--group", g}), exe, 0)
		if err != nil {
			t.Fatal(err)
		}
		if err := setStringProp(l, &pkeyAppID, appID(g)); err != nil {
			t.Fatal(err)
		}
		pf, err := l.query(iidPersistFile)
		if err != nil {
			t.Fatal(err)
		}
		lnk := filepath.Join(dir, g+".lnk")
		if err := pf.call(6, uintptr(unsafe.Pointer(utf16p(lnk))), 1); err != nil {
			t.Fatal(err)
		}
		pf.release()
		l.release()
		links = append(links, lnk)
	}
	open := func(lnk string) {
		if !launchItem(Item{Path: lnk}) {
			t.Fatal("바로가기 실행 실패")
		}
	}
	// 상주가 없는 상태에서 거의 동시에 실행한 뒤, 번갈아 몇 번 더 누릅니다.
	open(links[0])
	open(links[1])
	time.Sleep(3 * time.Second)
	if n := count(); n != 1 {
		t.Errorf("동시 실행 후 프로세스 %d개", n)
	}
	for i := 0; i < 4; i++ {
		open(links[i%2])
		time.Sleep(time.Second)
		if n := count(); n != 1 {
			t.Errorf("%d번째 클릭 후 프로세스 %d개", i+1, n)
		}
	}
	b, _ := os.ReadFile(log)
	t.Logf("\n%s", b)

	out, err := exec.Command("powershell", "-NoProfile", "-Command", "(Get-Item -LiteralPath '"+exe+"').VersionInfo.FileDescription").Output()
	if err != nil || strings.TrimSpace(string(out)) != appName {
		t.Errorf("파일 설명 %q %v", out, err)
	}
}
