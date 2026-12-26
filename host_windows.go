//go:build windows

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// 상주 구조
//
// 작업표시줄 아이콘을 누를 때마다 popdock.exe 가 새로 실행되지만, 창을 만들고 아이콘을 읽는
// 무거운 일은 처음 실행된 프로세스(호스트)가 한 번만 합니다. 이후의 실행은 호스트에 요청만
// 전달하고 바로 끝나며, 호스트는 숨겨 둔 창을 다시 보여 주기만 합니다.

var (
	pFindWindowW              = user32.NewProc("FindWindowW")
	pSendMessageTimeoutW      = user32.NewProc("SendMessageTimeoutW")
	pAllowSetForegroundWindow = user32.NewProc("AllowSetForegroundWindow")
	pGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	pSetProcessAppID          = shell32.NewProc("SetCurrentProcessExplicitAppUserModelID")
	pRtlMoveMemory            = kernel32.NewProc("RtlMoveMemory")
)

const (
	hostClass  = "PopDockHost"
	wmClose    = 0x0010
	wmCopyData = 0x004A
	wmRequest  = 0x8001 // WM_APP+1: 대기 중인 요청 처리
	wmIcon     = 0x8002 // WM_APP+2: 아이콘 준비됨 → 다시 그리기
	copyMagic  = 0x504F5044
)

type copyDataStruct struct {
	Data uintptr
	Size uint32
	Ptr  uintptr
}

// request 는 새로 실행된 프로세스가 호스트에 넘기는 내용입니다.
type request struct {
	Config  string
	Group   string
	Task    string // "", "add", "language", "background"(팝업 없이 준비만)
	X, Y    int32  // 누른 순간의 커서 위치
	Started int64  // 프로세스 생성 시각(ms)
}

// setProcessIdentity 는 이 프로세스가 특정 그룹(바로가기)이 아니라 PopDock 자체로 보이게 합니다.
// 지정하지 않으면 실행한 바로가기의 AppUserModelID 를 물려받습니다.
func setProcessIdentity() {
	pSetProcessAppID.Call(uintptr(unsafe.Pointer(utf16p("lmk.PopDock"))))
}

func processStartMs() int64 {
	var c, e, k, u windows.Filetime
	if err := windows.GetProcessTimes(windows.CurrentProcess(), &c, &e, &k, &u); err != nil {
		return time.Now().UnixMilli()
	}
	return c.Nanoseconds() / 1e6
}

func findHost() uintptr {
	h, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(utf16p(hostClass))), 0)
	return h
}

// sendToHost 는 이미 떠 있는 호스트에 요청을 넘깁니다. 호스트가 없거나 응답이 없으면 false 입니다.
func sendToHost(data []byte, timeoutMs uintptr) bool {
	h := findHost()
	if h == 0 {
		return false
	}
	// 사용자가 방금 누른 것은 이 프로세스이므로, 앞으로 나올 권한을 호스트에 넘겨줍니다.
	var pid uint32
	pGetWindowThreadProcessId.Call(h, uintptr(unsafe.Pointer(&pid)))
	pAllowSetForegroundWindow.Call(uintptr(pid))

	cds := copyDataStruct{Data: copyMagic, Size: uint32(len(data)), Ptr: uintptr(unsafe.Pointer(&data[0]))}
	var res uintptr
	r, _, _ := pSendMessageTimeoutW.Call(h, wmCopyData, 0, uintptr(unsafe.Pointer(&cds)),
		0x2, timeoutMs, uintptr(unsafe.Pointer(&res))) // SMTO_ABORTIFHUNG
	runtime.KeepAlive(data)
	return r != 0 && res == 1
}

// openPopup 은 호스트에 팝업을 요청하고, 호스트가 없으면 이 프로세스가 호스트가 됩니다.
func openPopup(cfgPath, group, task string) error {
	runtime.LockOSThread()
	pSetProcessDpiAwareCtx.Call(^uintptr(1)) // 시스템 DPI 인식(-2). 커서 좌표를 읽기 전에 설정합니다.
	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	req := request{Config: cfgPath, Group: group, Task: task, X: pt.X, Y: pt.Y, Started: processStartMs()}
	data, err := json.Marshal(req)
	if err != nil {
		return err
	}
	if sendToHost(data, 2000) {
		return nil
	}
	_, err = windows.CreateMutex(nil, false, utf16p(`Local\PopDockHost`))
	if err == windows.ERROR_ALREADY_EXISTS {
		// 다른 프로세스가 막 호스트로 시작하는 중입니다. 창이 생길 때까지 잠시 기다립니다.
		// 두 번째 프로세스가 오래 남지 않도록 전체 대기 시간을 제한합니다.
		for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); {
			time.Sleep(50 * time.Millisecond)
			if sendToHost(data, 500) {
				return nil
			}
		}
		return fmt.Errorf(T("err_window"), "host not responding")
	}
	return runHost(req)
}

func quitHost() {
	if h := findHost(); h != 0 {
		pPostMessageW.Call(h, wmClose, 0, 0)
	}
}

// ---- 백그라운드 작업(아이콘 추출, 점프 목록 등록) ---------------------------

// jobs 는 COM 이 초기화된 전용 스레드 하나에서 차례로 실행됩니다.
var jobs = make(chan func(), 4096)

func worker() {
	runtime.LockOSThread()
	comInit()
	for f := range jobs {
		f()
	}
}

// iconCache 는 항목 아이콘을 백그라운드에서 읽어 계속 보관합니다.
type iconCache struct {
	mu sync.Mutex
	m  map[string]uintptr // 0 이면 읽는 중이거나 아이콘이 없음
}

// get 은 준비된 아이콘을 돌려줍니다. 아직 없으면 읽기를 예약하고 0 을 돌려줍니다.
func (c *iconCache) get(path string, notify uintptr) uintptr {
	c.mu.Lock()
	if h, ok := c.m[path]; ok {
		c.mu.Unlock()
		return h
	}
	c.m[path] = 0
	c.mu.Unlock()
	// 잠금을 놓은 뒤에 보냅니다. 채널이 가득 차도 작업 스레드가 캐시 잠금을 기다리지 않습니다.
	jobs <- func() {
		h := loadIcon(path)
		c.mu.Lock()
		c.m[path] = h
		c.mu.Unlock()
		pPostMessageW.Call(notify, wmIcon, 0, 0)
	}
	return 0
}

func loadIcon(path string) uintptr {
	var fi shFileInfo
	size := unsafe.Sizeof(fi)
	r, _, _ := pSHGetFileInfoW.Call(uintptr(unsafe.Pointer(utf16p(path))), 0, uintptr(unsafe.Pointer(&fi)), size, shgfiIcon|shgfiLargeIcon)
	if r == 0 || fi.Icon == 0 {
		// 파일이 없어도 확장자 기준의 기본 아이콘을 얻습니다.
		fi = shFileInfo{}
		pSHGetFileInfoW.Call(uintptr(unsafe.Pointer(utf16p(path))), 0x80, uintptr(unsafe.Pointer(&fi)), size, shgfiIcon|shgfiLargeIcon|shgfiUseFileAttr)
	}
	return fi.Icon
}

var (
	jumpMu      sync.Mutex
	jumpDone    = map[string]string{} // appID → 마지막으로 성공한 내용
	jumpPending = map[string]string{} // appID → 등록 중인 내용
)

// refreshJumpList 는 내용이 바뀌었을 때만 점프 목록을 다시 등록합니다.
// 등록에 실패하면 성공으로 기록하지 않아, 다음 기회에 다시 시도합니다.
func refreshJumpList(cfg *Config, g *Group) {
	id, sig := appID(g.Name), jumpSignature(g)
	jumpMu.Lock()
	if jumpDone[id] == sig || jumpPending[id] == sig {
		jumpMu.Unlock()
		return
	}
	jumpPending[id] = sig
	jumpMu.Unlock()
	iconDir := filepath.Join(filepath.Dir(cfg.path), "icons")
	name, items, tasks := g.Name, jumpItems(g), jumpTasks(g)
	jobs <- func() {
		err := updateJumpList(id, name, iconDir, items, tasks)
		jumpMu.Lock()
		if jumpPending[id] == sig {
			delete(jumpPending, id)
		}
		if err != nil {
			debugf("jump list: %v", err)
		} else {
			jumpDone[id] = sig
		}
		jumpMu.Unlock()
	}
}

// refreshJumpListsNow 는 상주 프로세스 없이 모든 그룹의 점프 목록을 바로 다시 등록합니다.
func refreshJumpListsNow(cfg *Config) {
	if cfg == nil {
		return
	}
	comInit()
	iconDir := filepath.Join(filepath.Dir(cfg.path), "icons")
	for i := range cfg.Groups {
		g := &cfg.Groups[i]
		if err := updateJumpList(appID(g.Name), g.Name, iconDir, jumpItems(g), jumpTasks(g)); err != nil {
			debugf("jump list: %v", err)
		}
	}
}

// debugf 는 환경변수 POPDOCK_LOG 에 지정한 파일에 기록합니다(문제 확인용).
func debugf(format string, args ...any) {
	p := os.Getenv("POPDOCK_LOG")
	if p == "" {
		return
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s %s\n", time.Now().Format("15:04:05.000"), fmt.Sprintf(format, args...))
}

// ---- 호스트 ----------------------------------------------------------------

var (
	hostHwnd uintptr
	pending  []request
)

func runHost(first request) error {
	comInit()
	if home, err := os.UserHomeDir(); err == nil {
		_ = os.Chdir(home) // 상주하는 동안 실행된 폴더를 붙잡고 있지 않도록 합니다.
	}
	go worker()

	hInst, _, _ := pGetModuleHandleW.Call(0)
	wc := wndClassEx{
		Size:      uint32(unsafe.Sizeof(wndClassEx{})),
		WndProc:   syscall.NewCallback(hostProc),
		Instance:  hInst,
		ClassName: utf16p(hostClass),
	}
	if r, _, err := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return fmt.Errorf(T("err_class"), err)
	}
	p, err := newPopup(hInst)
	if err != nil {
		return err
	}
	pp = p
	hwnd, _, err := pCreateWindowExW.Call(wsExToolWindow, uintptr(unsafe.Pointer(wc.ClassName)), 0,
		wsPopup, 0, 0, 0, 0, 0, 0, hInst, 0)
	if hwnd == 0 {
		return fmt.Errorf(T("err_window"), err)
	}
	hostHwnd = hwnd
	pending = append(pending, first)
	pPostMessageW.Call(hwnd, wmRequest, 0, 0)

	var m msgT
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return nil
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func hostProc(hwnd, m, wp, lp uintptr) uintptr {
	switch m {
	case wmCopyData:
		var cds copyDataStruct
		pRtlMoveMemory.Call(uintptr(unsafe.Pointer(&cds)), lp, unsafe.Sizeof(cds))
		if cds.Data != copyMagic || cds.Size == 0 || cds.Size > 1<<16 {
			return 0
		}
		buf := make([]byte, cds.Size)
		pRtlMoveMemory.Call(uintptr(unsafe.Pointer(&buf[0])), cds.Ptr, uintptr(cds.Size))
		var req request
		if json.Unmarshal(buf, &req) != nil {
			return 0
		}
		// 보낸 쪽이 바로 끝날 수 있도록 처리는 뒤로 미룹니다.
		pending = append(pending, req)
		pPostMessageW.Call(hwnd, wmRequest, 0, 0)
		return 1
	case wmRequest:
		drainRequests()
		return 0
	case wmClose:
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, m, wp, lp)
	return r
}

// drainRequests 는 대기 중인 요청을 처리합니다. 메뉴나 대화상자가 떠 있으면 그대로 두고,
// 끝난 뒤 다시 호출됩니다.
func drainRequests() {
	if pp == nil || pp.busy || pp.menuOpen {
		return
	}
	pp.busy = true
	defer func() {
		pp.busy = false
		if !pp.menuOpen && len(pending) > 0 && hostHwnd != 0 {
			pPostMessageW.Call(hostHwnd, wmRequest, 0, 0)
		}
	}()
	for !pp.menuOpen && len(pending) > 0 {
		req := pending[0]
		pending = pending[1:]
		pp.handle(req)
	}
}

// handle 은 요청 하나를 처리합니다.
func (p *popup) handle(req request) {
	cfg, err := LoadConfig(req.Config) // 메모장으로 고친 내용이 바로 반영되도록 매번 읽습니다.
	if err != nil {
		showMessage(appName, T("err_config_read", req.Config, err.Error()))
		return
	}
	SetLang(ResolveLang(cfg.Language))
	if req.Task == "background" {
		p.prepare(cfg)
		for i := range cfg.Groups {
			refreshJumpList(cfg, &cfg.Groups[i])
		}
		debugf("background ready")
		return
	}
	name := cfg.groupOrDefault(req.Group)
	key := strings.ToLower(name)

	if req.Task == "" {
		if p.visible && strings.EqualFold(p.group.Name, name) {
			p.close() // 고정 모드에서 아이콘을 다시 누른 경우
			return
		}
		// 같은 아이콘을 다시 눌러 닫힌 경우에만 시각이 남습니다. Esc 나 바깥 클릭 뒤에는
		// 바로 다시 열 수 있습니다. 실행 지연에 영향받지 않게 프로세스 생성 시각으로 비교합니다.
		if t, ok := p.closedAt[key]; ok && req.Started-t < 400 {
			delete(p.closedAt, key)
			return
		}
	}

	p.show(cfg, name, point{req.X, req.Y})
	debugf("shown %q %dms after process start", name, time.Now().UnixMilli()-req.Started)
	refreshJumpList(cfg, p.group)
	p.prepare(cfg)

	switch req.Task {
	case "add":
		p.addPaths(p.pickFiles())
	case "language":
		p.languageMenu()
	}
}

// prepare 는 모든 그룹의 아이콘을 미리 읽어 둡니다.
func (p *popup) prepare(cfg *Config) {
	for _, g := range cfg.Groups {
		for _, it := range g.Items {
			p.icons.get(it.Path, p.hwnd)
		}
	}
}

// runTask 는 점프 목록의 설정/정보 항목을 처리합니다.
func runTask(task, group, cfgPath string, cfg *Config) error {
	switch task {
	case "about":
		showAbout(0)
	case "autostart":
		on := !autostartEnabled()
		if err := setAutostart(on); err != nil {
			return errors.New(T("err_autostart", err.Error()))
		}
		// 점프 목록의 켜기/끄기 문구를 바꿉니다. 상주가 없어도 목록은 갱신합니다.
		if h := findHost(); h != 0 {
			if err := openPopup(cfgPath, group, "background"); err != nil {
				return err
			}
		} else {
			refreshJumpListsNow(cfg)
		}
		if on {
			showMessage(appName, T("autostart_on"))
		} else {
			showMessage(appName, T("autostart_off"))
		}
	case "quit":
		quitHost()
	case "edit":
		return editConfig(cfg)
	case "add", "language":
		return openPopup(cfgPath, group, task)
	default:
		showMessage(appName, T("usage"))
	}
	return nil
}

// editConfig 는 설정 파일을 메모장으로 엽니다. 파일이 없으면 먼저 만듭니다.
func editConfig(cfg *Config) error {
	if _, err := os.Stat(cfg.path); err != nil {
		if err := cfg.Save(); err != nil {
			return err
		}
	}
	return exec.Command("notepad.exe", cfg.path).Start()
}
