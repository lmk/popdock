//go:build windows

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ---- Win32 바인딩 ---------------------------------------------------------

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	dwmapi   = windows.NewLazySystemDLL("dwmapi.dll")
	comdlg32 = windows.NewLazySystemDLL("comdlg32.dll")

	pRegisterClassExW       = user32.NewProc("RegisterClassExW")
	pCreateWindowExW        = user32.NewProc("CreateWindowExW")
	pDefWindowProcW         = user32.NewProc("DefWindowProcW")
	pDestroyWindow          = user32.NewProc("DestroyWindow")
	pShowWindow             = user32.NewProc("ShowWindow")
	pSetForegroundWindow    = user32.NewProc("SetForegroundWindow")
	pGetForegroundWindow    = user32.NewProc("GetForegroundWindow")
	pGetMessageW            = user32.NewProc("GetMessageW")
	pTranslateMessage       = user32.NewProc("TranslateMessage")
	pDispatchMessageW       = user32.NewProc("DispatchMessageW")
	pPostQuitMessage        = user32.NewProc("PostQuitMessage")
	pPostMessageW           = user32.NewProc("PostMessageW")
	pLoadCursorW            = user32.NewProc("LoadCursorW")
	pBeginPaint             = user32.NewProc("BeginPaint")
	pEndPaint               = user32.NewProc("EndPaint")
	pGetClientRect          = user32.NewProc("GetClientRect")
	pInvalidateRect         = user32.NewProc("InvalidateRect")
	pFillRect               = user32.NewProc("FillRect")
	pFrameRect              = user32.NewProc("FrameRect")
	pDrawTextW              = user32.NewProc("DrawTextW")
	pDrawIconEx             = user32.NewProc("DrawIconEx")
	pDestroyIcon            = user32.NewProc("DestroyIcon")
	pGetCursorPos           = user32.NewProc("GetCursorPos")
	pMonitorFromPoint       = user32.NewProc("MonitorFromPoint")
	pGetMonitorInfoW        = user32.NewProc("GetMonitorInfoW")
	pSetWindowPos           = user32.NewProc("SetWindowPos")
	pSetTimer               = user32.NewProc("SetTimer")
	pKillTimer              = user32.NewProc("KillTimer")
	pTrackMouseEvent        = user32.NewProc("TrackMouseEvent")
	pCreatePopupMenu        = user32.NewProc("CreatePopupMenu")
	pAppendMenuW            = user32.NewProc("AppendMenuW")
	pTrackPopupMenu         = user32.NewProc("TrackPopupMenu")
	pDestroyMenu            = user32.NewProc("DestroyMenu")
	pMessageBoxW            = user32.NewProc("MessageBoxW")
	pSetProcessDpiAwareCtx  = user32.NewProc("SetProcessDpiAwarenessContext")
	pGetDpiForSystem        = user32.NewProc("GetDpiForSystem")
	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pDeleteDC               = gdi32.NewProc("DeleteDC")
	pBitBlt                 = gdi32.NewProc("BitBlt")
	pCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	pCreateFontW            = gdi32.NewProc("CreateFontW")
	pSetBkMode              = gdi32.NewProc("SetBkMode")
	pSetTextColor           = gdi32.NewProc("SetTextColor")
	pSHGetFileInfoW         = shell32.NewProc("SHGetFileInfoW")
	pShellExecuteW          = shell32.NewProc("ShellExecuteW")
	pDragAcceptFiles        = shell32.NewProc("DragAcceptFiles")
	pDragQueryFileW         = shell32.NewProc("DragQueryFileW")
	pGetOpenFileNameW       = comdlg32.NewProc("GetOpenFileNameW")
	pDragFinish             = shell32.NewProc("DragFinish")
	pGetModuleHandleW       = kernel32.NewProc("GetModuleHandleW")
	pGetUserDefaultLocale   = kernel32.NewProc("GetUserDefaultLocaleName")
	pDwmSetWindowAttribute  = dwmapi.NewProc("DwmSetWindowAttribute")
)

const (
	wmDestroy    = 0x0002
	wmPaint      = 0x000F
	wmEraseBkgnd = 0x0014
	wmActivate   = 0x0006
	wmKeyDown    = 0x0100
	wmTimer      = 0x0113
	wmMouseMove  = 0x0200
	wmLButtonUp  = 0x0202
	wmRButtonUp  = 0x0205
	wmMouseWheel = 0x020A
	wmMouseLeave = 0x02A3
	wmDropFiles  = 0x0233
	wmNull       = 0x0000

	wsPopup          = 0x80000000
	wsExToolWindow   = 0x00000080
	wsExTopmost      = 0x00000008
	csDropShadow     = 0x00020000
	swShow           = 5
	swShowNormal     = 1
	swpNoActivate    = 0x0010
	hwndTopmost      = ^uintptr(0) // (HWND)-1
	idcArrow         = 32512
	idcHand          = 32649
	dtFlags          = 0x0004 | 0x0020 | 0x8000 | 0x0800 // VCENTER|SINGLELINE|END_ELLIPSIS|NOPREFIX
	diNormal         = 0x0003
	srccopy          = 0x00CC0020
	shgfiIcon        = 0x100
	shgfiLargeIcon   = 0x0
	shgfiUseFileAttr = 0x10
	tmeLeave         = 0x2
	tpmRightButton   = 0x0002
	tpmReturnCmd     = 0x0100
	mfString         = 0x0
	mfSeparator      = 0x800
	mfGrayed         = 0x1
	mfChecked        = 0x8
	mfPopup          = 0x10
	monitorNearest   = 2
	vkEscape         = 0x1B
	vkReturn         = 0x0D
	vkUp             = 0x26
	vkDown           = 0x28
	timerClose       = 1
	mbOK             = 0x0
	mbYesNo          = 0x4
	idYes            = 6
	mbIconInfo       = 0x40
	mbIconError      = 0x10
)

type point struct{ X, Y int32 }
type rect struct{ Left, Top, Right, Bottom int32 }

type msgT struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type paintStruct struct {
	Hdc       uintptr
	Erase     int32
	Paint     rect
	Restore   int32
	IncUpdate int32
	Reserved  [32]byte
}

type trackMouseEventT struct {
	Size      uint32
	Flags     uint32
	HwndTrack uintptr
	HoverTime uint32
}

type monitorInfo struct {
	Size    uint32
	Monitor rect
	Work    rect
	Flags   uint32
}

type shFileInfo struct {
	Icon        uintptr
	IconIndex   int32
	Attributes  uint32
	DisplayName [260]uint16
	TypeName    [80]uint16
}

func utf16p(s string) *uint16 {
	p, _ := windows.UTF16PtrFromString(s)
	return p
}

func rgb(r, g, b uint32) uintptr { return uintptr(r | g<<8 | b<<16) }

func showMessage(title, text string) {
	pMessageBoxW.Call(0, uintptr(unsafe.Pointer(utf16p(text))), uintptr(unsafe.Pointer(utf16p(title))), mbOK|mbIconInfo)
}

func showError(text string) {
	pMessageBoxW.Call(0, uintptr(unsafe.Pointer(utf16p(text))), uintptr(unsafe.Pointer(utf16p(appName))), mbOK|mbIconError)
}

// detectSystemLang 은 Windows 사용자 로캘(예: "ko-KR", "en-US")을 돌려줍니다.
func detectSystemLang() string {
	buf := make([]uint16, 85) // LOCALE_NAME_MAX_LENGTH
	n, _, _ := pGetUserDefaultLocale.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return ""
	}
	return windows.UTF16ToString(buf)
}

// ---- 팝업 상태 -----------------------------------------------------------

type popup struct {
	cfg      *Config
	group    *Group
	onClosed func()

	hwnd     uintptr
	anchor   point // 실행 시점의 커서 위치(= 눌린 작업표시줄 아이콘 근처)
	dpi      int
	hover    int
	top      int // 스크롤: 맨 위에 보이는 항목 인덱스
	maxRows  int
	tracking bool
	menuOpen bool // 메뉴/대화상자가 떠 있는 동안은 포커스를 잃어도 닫지 않음
	pinned   bool // 고정 모드: 포커스를 잃어도 닫지 않음 (Esc 로만 닫힘)
	start    time.Time

	icons map[string]uintptr
	font  uintptr
}

var pp *popup

func (p *popup) s(v int) int { return v * p.dpi / 96 }

func (p *popup) itemH() int { return p.s(40) }
func (p *popup) pad() int   { return p.s(6) }
func (p *popup) width() int { return p.s(280) }

func (p *popup) visibleRows() int {
	n := len(p.group.Items)
	if n == 0 {
		return 1
	}
	if n > p.maxRows {
		return p.maxRows
	}
	return n
}

// areas 는 앵커가 속한 모니터의 전체 영역과 작업 영역(작업표시줄 제외)을 돌려줍니다.
func (p *popup) areas() (mon, work rect) {
	h, _, _ := pMonitorFromPoint.Call(uintptr(uint32(p.anchor.X))|uintptr(uint32(p.anchor.Y))<<32, monitorNearest)
	mi := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	pGetMonitorInfoW.Call(h, uintptr(unsafe.Pointer(&mi)))
	return mi.Monitor, mi.Work
}

// layout 은 현재 항목 수에 맞는 창의 위치와 크기를 계산합니다.
func (p *popup) layout() (x, y, w, h int) {
	mon, work := p.areas()
	gap := p.s(4)
	maxH := int(work.Bottom-work.Top) * 8 / 10
	p.maxRows = (maxH - 2*p.pad()) / p.itemH()
	if p.maxRows < 1 {
		p.maxRows = 1
	}
	if m := len(p.group.Items) - p.visibleRows(); p.top > m {
		p.top = m
	}
	if p.top < 0 {
		p.top = 0
	}
	w = p.width()
	h = 2*p.pad() + p.visibleRows()*p.itemH()
	ax, ay := int(p.anchor.X), int(p.anchor.Y)

	switch {
	case work.Bottom < mon.Bottom: // 작업표시줄이 아래
		x, y = ax-w/2, int(work.Bottom)-h-gap
	case work.Top > mon.Top: // 위
		x, y = ax-w/2, int(work.Top)+gap
	case work.Left > mon.Left: // 왼쪽
		x, y = int(work.Left)+gap, ay-h/2
	case work.Right < mon.Right: // 오른쪽
		x, y = int(work.Right)-w-gap, ay-h/2
	default: // 자동 숨김 등: 아래쪽 기준
		x, y = ax-w/2, int(work.Bottom)-h-gap
	}
	x = clamp(x, int(work.Left)+gap, int(work.Right)-w-gap)
	y = clamp(y, int(work.Top)+gap, int(work.Bottom)-h-gap)
	return
}

func clamp(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func (p *popup) relayout() {
	x, y, w, h := p.layout()
	pSetWindowPos.Call(p.hwnd, hwndTopmost, uintptr(x), uintptr(y), uintptr(w), uintptr(h), swpNoActivate)
	pInvalidateRect.Call(p.hwnd, 0, 0)
}

func (p *popup) indexAt(y int) int {
	row := (y - p.pad()) / p.itemH()
	if y < p.pad() || row < 0 || row >= p.visibleRows() {
		return -1
	}
	i := p.top + row
	if i >= len(p.group.Items) {
		return -1
	}
	return i
}

func (p *popup) ensureVisible(i int) {
	if i < p.top {
		p.top = i
	}
	if r := p.visibleRows(); i >= p.top+r {
		p.top = i - r + 1
	}
}

func (p *popup) iconFor(path string) uintptr {
	if h, ok := p.icons[path]; ok {
		return h
	}
	var fi shFileInfo
	size := unsafe.Sizeof(fi)
	r, _, _ := pSHGetFileInfoW.Call(uintptr(unsafe.Pointer(utf16p(path))), 0, uintptr(unsafe.Pointer(&fi)), size, shgfiIcon|shgfiLargeIcon)
	if r == 0 || fi.Icon == 0 {
		// 파일이 없어도 확장자 기준의 기본 아이콘을 얻습니다.
		fi = shFileInfo{}
		pSHGetFileInfoW.Call(uintptr(unsafe.Pointer(utf16p(path))), 0x80, uintptr(unsafe.Pointer(&fi)), size, shgfiIcon|shgfiLargeIcon|shgfiUseFileAttr)
	}
	p.icons[path] = fi.Icon
	return fi.Icon
}

// ---- 그리기 ---------------------------------------------------------------

func (p *popup) paint(hdc uintptr) {
	var rc rect
	pGetClientRect.Call(p.hwnd, uintptr(unsafe.Pointer(&rc)))
	w, h := uintptr(rc.Right), uintptr(rc.Bottom)

	mdc, _, _ := pCreateCompatibleDC.Call(hdc)
	bmp, _, _ := pCreateCompatibleBitmap.Call(hdc, w, h)
	old, _, _ := pSelectObject.Call(mdc, bmp)
	oldFont, _, _ := pSelectObject.Call(mdc, p.font)

	bg, _, _ := pCreateSolidBrush.Call(rgb(32, 32, 32))
	hoverBr, _, _ := pCreateSolidBrush.Call(rgb(58, 58, 62))
	borderBr, _, _ := pCreateSolidBrush.Call(rgb(72, 72, 76))
	pFillRect.Call(mdc, uintptr(unsafe.Pointer(&rc)), bg)
	pSetBkMode.Call(mdc, 1) // TRANSPARENT

	if len(p.group.Items) == 0 {
		pSetTextColor.Call(mdc, rgb(150, 150, 150))
		tr := rect{int32(p.pad() + p.s(10)), int32(p.pad()), rc.Right - int32(p.s(10)), int32(p.pad() + p.itemH())}
		txt := utf16p(T("empty_hint"))
		pDrawTextW.Call(mdc, uintptr(unsafe.Pointer(txt)), ^uintptr(0), uintptr(unsafe.Pointer(&tr)), dtFlags)
	}

	pSetTextColor.Call(mdc, rgb(240, 240, 240))
	for row := 0; row < p.visibleRows() && p.top+row < len(p.group.Items); row++ {
		i := p.top + row
		it := p.group.Items[i]
		y := int32(p.pad() + row*p.itemH())
		cell := rect{int32(p.pad()), y, rc.Right - int32(p.pad()), y + int32(p.itemH())}
		if i == p.hover {
			pFillRect.Call(mdc, uintptr(unsafe.Pointer(&cell)), hoverBr)
		}
		isz := p.s(24)
		ix := int(cell.Left) + p.s(10)
		iy := int(cell.Top) + (p.itemH()-isz)/2
		if ico := p.iconFor(it.Path); ico != 0 {
			pDrawIconEx.Call(mdc, uintptr(ix), uintptr(iy), ico, uintptr(isz), uintptr(isz), 0, 0, diNormal)
		}
		tr := rect{int32(ix + isz + p.s(10)), cell.Top, cell.Right - int32(p.s(8)), cell.Bottom}
		txt := utf16p(it.Name)
		pDrawTextW.Call(mdc, uintptr(unsafe.Pointer(txt)), ^uintptr(0), uintptr(unsafe.Pointer(&tr)), dtFlags)
	}
	pFrameRect.Call(mdc, uintptr(unsafe.Pointer(&rc)), borderBr)

	pBitBlt.Call(hdc, 0, 0, w, h, mdc, 0, 0, srccopy)

	pSelectObject.Call(mdc, oldFont)
	pSelectObject.Call(mdc, old)
	pDeleteObject.Call(bmp)
	pDeleteObject.Call(bg)
	pDeleteObject.Call(hoverBr)
	pDeleteObject.Call(borderBr)
	pDeleteDC.Call(mdc)
}

// ---- 동작 -----------------------------------------------------------------

func (p *popup) close() {
	if p.hwnd != 0 {
		pDestroyWindow.Call(p.hwnd)
	}
}

func (p *popup) launch(i int) {
	if i < 0 || i >= len(p.group.Items) {
		return
	}
	it := p.group.Items[i]
	dir := it.Dir
	if dir == "" {
		if st, err := os.Stat(it.Path); err == nil && !st.IsDir() {
			dir = filepath.Dir(it.Path)
		}
	}
	var args, dirP uintptr
	if it.Args != "" {
		args = uintptr(unsafe.Pointer(utf16p(it.Args)))
	}
	if dir != "" {
		dirP = uintptr(unsafe.Pointer(utf16p(dir)))
	}
	// .lnk / .exe / 폴더 / 문서 모두 셸이 알아서 처리합니다.
	r, _, _ := pShellExecuteW.Call(0, uintptr(unsafe.Pointer(utf16p("open"))),
		uintptr(unsafe.Pointer(utf16p(it.Path))), args, dirP, swShowNormal)
	if r <= 32 {
		showError(T("err_launch", it.Path))
		return
	}
	p.close()
}

func (p *popup) save() {
	if err := p.cfg.Save(); err != nil {
		showError(T("err_save", err.Error()))
	}
}

func (p *popup) addFiles(hdrop uintptr) {
	n, _, _ := pDragQueryFileW.Call(hdrop, 0xFFFFFFFF, 0, 0)
	var paths []string
	for i := uintptr(0); i < n; i++ {
		l, _, _ := pDragQueryFileW.Call(hdrop, i, 0, 0)
		buf := make([]uint16, l+1)
		pDragQueryFileW.Call(hdrop, i, uintptr(unsafe.Pointer(&buf[0])), l+1)
		paths = append(paths, windows.UTF16ToString(buf))
	}
	pDragFinish.Call(hdrop)
	p.addPaths(paths)
}

func (p *popup) addPaths(paths []string) {
	added := false
	for _, path := range paths {
		name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		if name == "" {
			name = path
		}
		if p.group.AddItem(Item{Name: name, Path: path}) {
			added = true
		}
	}
	if added {
		p.save()
		p.top = len(p.group.Items) // layout 에서 범위 보정
		p.relayout()
	}
}

type openFileName struct {
	StructSize    uint32
	Owner         uintptr
	Instance      uintptr
	Filter        *uint16
	CustomFilter  *uint16
	MaxCustFilter uint32
	FilterIndex   uint32
	File          *uint16
	MaxFile       uint32
	FileTitle     *uint16
	MaxFileTitle  uint32
	InitialDir    *uint16
	Title         *uint16
	Flags         uint32
	FileOffset    uint16
	FileExtension uint16
	DefExt        *uint16
	CustData      uintptr
	FnHook        uintptr
	TemplateName  *uint16
	PvReserved    uintptr
	DwReserved    uint32
	FlagsEx       uint32
}

// pickFiles 는 파일 선택 대화상자(다중 선택)를 띄웁니다. .lnk 는 대상으로 풀지 않고 그대로 돌려줍니다.
func (p *popup) pickFiles() []string {
	buf := make([]uint16, 65536)
	// 필터 형식: "표시 이름\0패턴\0\0". UTF16FromString 은 문자열 안의 NUL 을 허용하지 않으므로
	// 조각마다 변환(각각 NUL 로 끝남)한 뒤 이어 붙이고, 마지막에 NUL 을 하나 더 붙입니다.
	label, _ := windows.UTF16FromString(T("filter_all"))
	pattern, _ := windows.UTF16FromString("*.*")
	filter := append(append(label, pattern...), 0)
	ofn := openFileName{
		Owner:       p.hwnd,
		Filter:      &filter[0],
		FilterIndex: 1,
		File:        &buf[0],
		MaxFile:     uint32(len(buf)),
		Title:       utf16p(T("pick_title")),
		// EXPLORER | ALLOWMULTISELECT | FILEMUSTEXIST | PATHMUSTEXIST | NODEREFERENCELINKS | HIDEREADONLY
		Flags: 0x80000 | 0x200 | 0x1000 | 0x800 | 0x100000 | 0x4,
	}
	ofn.StructSize = uint32(unsafe.Sizeof(ofn))
	p.menuOpen = true
	r, _, _ := pGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	p.menuOpen = false
	pSetForegroundWindow.Call(p.hwnd)
	if r == 0 {
		return nil
	}
	// 결과: "경로\0" 형태(단일) 또는 "폴더\0파일1\0파일2\0\0"(다중)
	var parts []string
	start := 0
	for i := 0; i < len(buf); i++ {
		if buf[i] == 0 {
			if i == start {
				break
			}
			parts = append(parts, windows.UTF16ToString(buf[start:i]))
			start = i + 1
		}
	}
	if len(parts) <= 1 {
		return parts
	}
	var out []string
	for _, f := range parts[1:] {
		out = append(out, filepath.Join(parts[0], f))
	}
	return out
}

// setLanguage 는 표시 언어를 바꾸고 설정에 저장합니다. setting 은 "auto" 또는 언어 코드입니다.
func (p *popup) setLanguage(setting string) {
	p.cfg.Language = setting
	SetLang(ResolveLang(setting))
	p.save()
	p.relayout()
}

// showAbout 은 프로그램 소개(이름, 버전, GitHub 주소)를 보여 주고, "예"를 누르면 GitHub 를 엽니다.
func (p *popup) showAbout() {
	p.menuOpen = true
	r, _, _ := pMessageBoxW.Call(p.hwnd,
		uintptr(unsafe.Pointer(utf16p(aboutText(true)))),
		uintptr(unsafe.Pointer(utf16p(T("about_title")))),
		mbYesNo|mbIconInfo)
	p.menuOpen = false
	pSetForegroundWindow.Call(p.hwnd)
	if r == idYes {
		pShellExecuteW.Call(0, uintptr(unsafe.Pointer(utf16p("open"))),
			uintptr(unsafe.Pointer(utf16p(repoURL))), 0, 0, swShowNormal)
	}
}

func (p *popup) contextMenu(idx int) {
	menu, _, _ := pCreatePopupMenu.Call()
	defer pDestroyMenu.Call(menu) // 서브메뉴도 함께 파괴됩니다.
	const (
		cmdRemove   = 1
		cmdUp       = 2
		cmdDown     = 3
		cmdEdit     = 4
		cmdAdd      = 5
		cmdPin      = 6
		cmdClose    = 7
		cmdAbout    = 8
		cmdLangAuto = 9
		cmdLangBase = 100 // cmdLangBase + i : langCodes[i]
	)
	addTo := func(m uintptr, flags uintptr, id uintptr, text string) {
		pAppendMenuW.Call(m, flags, id, uintptr(unsafe.Pointer(utf16p(text))))
	}
	add := func(flags uintptr, id uintptr, text string) { addTo(menu, flags, id, text) }
	if idx >= 0 {
		add(mfString, cmdRemove, T("menu_remove"))
		upFlag, downFlag := uintptr(mfString), uintptr(mfString)
		if idx == 0 {
			upFlag |= mfGrayed
		}
		if idx == len(p.group.Items)-1 {
			downFlag |= mfGrayed
		}
		add(upFlag, cmdUp, T("menu_up"))
		add(downFlag, cmdDown, T("menu_down"))
		pAppendMenuW.Call(menu, mfSeparator, 0, 0)
	}
	add(mfString, cmdAdd, T("menu_add"))
	pinFlag := uintptr(mfString)
	if p.pinned {
		pinFlag |= mfChecked
	}
	add(pinFlag, cmdPin, T("menu_pin"))
	add(mfString, cmdEdit, T("menu_edit"))
	pAppendMenuW.Call(menu, mfSeparator, 0, 0)

	// 언어 서브메뉴: 자동 + locales/ 에 있는 모든 언어
	sub, _, _ := pCreatePopupMenu.Call()
	chosen := normalizeLang(p.cfg.Language) // "" 이면 자동
	autoFlag := uintptr(mfString)
	if chosen == "" {
		autoFlag |= mfChecked
	}
	addTo(sub, autoFlag, cmdLangAuto, T("menu_lang_auto"))
	for i, code := range langCodes {
		f := uintptr(mfString)
		if code == chosen {
			f |= mfChecked
		}
		addTo(sub, f, uintptr(cmdLangBase+i), langName(code))
	}
	addTo(menu, mfPopup, sub, T("menu_language"))

	add(mfString, cmdAbout, T("menu_about"))
	add(mfString, cmdClose, T("menu_close"))

	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	p.menuOpen = true
	pSetForegroundWindow.Call(p.hwnd)
	cmd, _, _ := pTrackPopupMenu.Call(menu, tpmRightButton|tpmReturnCmd,
		uintptr(pt.X), uintptr(pt.Y), 0, p.hwnd, 0)
	p.menuOpen = false
	pPostMessageW.Call(p.hwnd, wmNull, 0, 0)

	switch {
	case cmd == cmdRemove:
		p.group.RemoveItem(idx)
		p.hover = -1
	case cmd == cmdUp:
		p.hover = p.group.MoveItem(idx, -1)
	case cmd == cmdDown:
		p.hover = p.group.MoveItem(idx, 1)
	case cmd == cmdAdd:
		p.addPaths(p.pickFiles())
		return
	case cmd == cmdPin:
		p.pinned = !p.pinned
		return
	case cmd == cmdClose:
		p.close()
		return
	case cmd == cmdAbout:
		p.showAbout()
		return
	case cmd == cmdLangAuto:
		p.setLanguage(langAuto)
		return
	case cmd >= cmdLangBase && int(cmd)-cmdLangBase < len(langCodes):
		p.setLanguage(langCodes[int(cmd)-cmdLangBase])
		return
	case cmd == cmdEdit:
		p.save() // 파일이 없을 수도 있으니 먼저 만들어 둡니다.
		exec.Command("notepad.exe", p.cfg.path).Start()
		p.close()
		return
	default:
		return
	}
	p.save()
	p.relayout()
}

// ---- 윈도우 프로시저 ------------------------------------------------------

func loword(v uintptr) int { return int(int16(v & 0xFFFF)) }
func hiword(v uintptr) int { return int(int16((v >> 16) & 0xFFFF)) }

func wndProc(hwnd, m, wp, lp uintptr) uintptr {
	p := pp
	if p == nil {
		r, _, _ := pDefWindowProcW.Call(hwnd, m, wp, lp)
		return r
	}
	switch m {
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		var ps paintStruct
		hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		p.paint(hdc)
		pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	case wmActivate:
		if loword(wp) == 0 && !p.menuOpen && !p.pinned { // WA_INACTIVE
			p.close()
		}
		return 0
	case wmTimer:
		// SetForegroundWindow 가 거부되어 활성화되지 못한 경우의 안전장치.
		fg, _, _ := pGetForegroundWindow.Call()
		if !p.menuOpen && !p.pinned && fg != hwnd && time.Since(p.start) > 1500*time.Millisecond {
			p.close()
		}
		return 0
	case wmMouseMove:
		if !p.tracking {
			tme := trackMouseEventT{Size: uint32(unsafe.Sizeof(trackMouseEventT{})), Flags: tmeLeave, HwndTrack: hwnd}
			pTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
			p.tracking = true
		}
		if i := p.indexAt(hiword(lp)); i != p.hover {
			p.hover = i
			pInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	case wmMouseLeave:
		p.tracking = false
		if p.hover != -1 {
			p.hover = -1
			pInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	case wmMouseWheel:
		delta := int(int16(wp >> 16))
		if delta > 0 && p.top > 0 {
			p.top--
		} else if delta < 0 && p.top+p.visibleRows() < len(p.group.Items) {
			p.top++
		}
		pInvalidateRect.Call(hwnd, 0, 0)
		return 0
	case wmLButtonUp:
		p.launch(p.indexAt(hiword(lp)))
		return 0
	case wmRButtonUp:
		p.contextMenu(p.indexAt(hiword(lp)))
		return 0
	case wmKeyDown:
		n := len(p.group.Items)
		switch wp {
		case vkEscape:
			p.close()
		case vkDown:
			if n > 0 {
				p.hover = (p.hover + 1) % n
				p.ensureVisible(p.hover)
				pInvalidateRect.Call(hwnd, 0, 0)
			}
		case vkUp:
			if n > 0 {
				p.hover = (p.hover - 1 + n) % n
				p.ensureVisible(p.hover)
				pInvalidateRect.Call(hwnd, 0, 0)
			}
		case vkReturn:
			p.launch(p.hover)
		}
		return 0
	case wmDropFiles:
		p.addFiles(wp)
		return 0
	case wmDestroy:
		pKillTimer.Call(hwnd, timerClose)
		for _, h := range p.icons {
			if h != 0 {
				pDestroyIcon.Call(h)
			}
		}
		pDeleteObject.Call(p.font)
		p.hwnd = 0
		if p.onClosed != nil {
			p.onClosed()
		}
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, m, wp, lp)
	return r
}

// runPopup 은 팝업 창을 만들고 닫힐 때까지 메시지 루프를 돕니다.
func runPopup(cfg *Config, g *Group, onClosed func()) error {
	runtime.LockOSThread()

	// 시스템 DPI 인식(-2). 실패해도 계속 진행합니다.
	pSetProcessDpiAwareCtx.Call(^uintptr(1))
	dpi := 96
	if d, _, _ := pGetDpiForSystem.Call(); d != 0 {
		dpi = int(d)
	}

	p := &popup{cfg: cfg, group: g, onClosed: onClosed, dpi: dpi, hover: -1,
		icons: map[string]uintptr{}, start: time.Now()}
	pp = p

	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	p.anchor = pt

	fontH := -p.s(15)
	p.font, _, _ = pCreateFontW.Call(uintptr(fontH), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(utf16p("Segoe UI"))))

	hInst, _, _ := pGetModuleHandleW.Call(0)
	cursor, _, _ := pLoadCursorW.Call(0, idcArrow)
	className := utf16p("PopDockPopup")
	wc := wndClassEx{
		Size:      uint32(unsafe.Sizeof(wndClassEx{})),
		Style:     csDropShadow,
		WndProc:   syscall.NewCallback(wndProc),
		Instance:  hInst,
		Cursor:    cursor,
		ClassName: className,
	}
	if r, _, err := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return fmt.Errorf(T("err_class"), err)
	}

	x, y, w, h := p.layout()
	hwnd, _, err := pCreateWindowExW.Call(wsExToolWindow|wsExTopmost,
		uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(utf16p("PopDock"))),
		wsPopup, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, hInst, 0)
	if hwnd == 0 {
		return fmt.Errorf(T("err_window"), err)
	}
	p.hwnd = hwnd

	// Windows 11: 둥근 모서리 (DWMWA_WINDOW_CORNER_PREFERENCE=33, DWMWCP_ROUND=2). 미지원이면 무시됩니다.
	round := uint32(2)
	pDwmSetWindowAttribute.Call(hwnd, 33, uintptr(unsafe.Pointer(&round)), unsafe.Sizeof(round))

	pDragAcceptFiles.Call(hwnd, 1)
	pSetTimer.Call(hwnd, timerClose, 250, 0)
	pShowWindow.Call(hwnd, swShow)
	pSetForegroundWindow.Call(hwnd)

	var m msgT
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	return nil
}

// makeShortcut 은 "--group <이름>" 으로 자신을 실행하는 .lnk 를 만듭니다.
func makeShortcut(group, cfgDir, iconPath string) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	group = strings.NewReplacer(`"`, "", "'", "", `\`, "", "/", "", ":", "", "*", "", "?", "", "<", "", ">", "", "|", "").Replace(group)
	if strings.TrimSpace(group) == "" {
		return "", errors.New(T("err_group_empty"))
	}
	dir := filepath.Join(cfgDir, "shortcuts")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	lnk := filepath.Join(dir, group+".lnk")
	iconLoc := exe + ",0"
	if iconPath != "" {
		iconLoc = iconPath + ",0"
	}
	script := fmt.Sprintf(
		`$s=(New-Object -ComObject WScript.Shell).CreateShortcut('%s');`+
			`$s.TargetPath='%s';$s.Arguments='--group "%s"';$s.IconLocation='%s,0';$s.Save()`,
		psq(lnk), psq(exe), psq(group), psq(iconLoc))
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	exec.Command("explorer.exe", "/select,"+lnk).Start()
	return lnk, nil
}

func psq(s string) string { return strings.ReplaceAll(s, "'", "''") }
