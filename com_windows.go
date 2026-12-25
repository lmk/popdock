//go:build windows

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ---- 최소한의 COM 도우미 ---------------------------------------------------

var (
	ole32             = windows.NewLazySystemDLL("ole32.dll")
	pCoInitializeEx   = ole32.NewProc("CoInitializeEx")
	pCoCreateInstance = ole32.NewProc("CoCreateInstance")
)

// comObj 는 COM 인터페이스 포인터가 가리키는 메모리(첫 필드가 vtable)입니다.
type comObj struct{ vtbl *[32]uintptr }

type hresult uint32

func (h hresult) Error() string { return fmt.Sprintf("HRESULT 0x%08X", uint32(h)) }

const eAccessDenied = hresult(0x80070005)

// call 은 vtable 의 n 번째 메서드를 부릅니다.
//
//go:uintptrescapes
func (o *comObj) call(n int, args ...uintptr) error {
	all := append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)
	r, _, _ := syscall.SyscallN(o.vtbl[n], all...)
	if int32(r) < 0 {
		return hresult(uint32(r))
	}
	return nil
}

func (o *comObj) release() {
	if o != nil {
		syscall.SyscallN(o.vtbl[2], uintptr(unsafe.Pointer(o)))
	}
}

func (o *comObj) query(iid *windows.GUID) (*comObj, error) {
	var out *comObj
	err := o.call(0, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out)))
	return out, err
}

func guid(s string) *windows.GUID {
	g, err := windows.GUIDFromString(s)
	if err != nil {
		panic(err)
	}
	return &g
}

var (
	clsidDestinationList  = guid("{77F10CF0-3DB5-4966-B520-B7C54FD35ED6}")
	iidCustomDestList     = guid("{6332DEBF-87B5-4670-90C0-5E57B408A49E}")
	clsidObjectCollection = guid("{2D3468C1-36A7-43B6-AC24-D3F02FD9607A}")
	iidObjectCollection   = guid("{5632B1A4-E38A-400A-928A-D4CD63230295}")
	iidObjectArray        = guid("{92CA9DCD-5622-4BBA-A805-5E9F541BD8C9}")
	clsidShellLink        = guid("{00021401-0000-0000-C000-000000000046}")
	iidShellLinkW         = guid("{000214F9-0000-0000-C000-000000000046}")
	iidPropertyStore      = guid("{886D8EEB-8CF2-4446-8D02-CDBA1DBDCF99}")
	iidPersistFile        = guid("{0000010B-0000-0000-C000-000000000046}")

	pkeyTitle         = propKey{*guid("{F29F85E0-4FF9-1068-AB91-08002B27B3D9}"), 2}
	pkeyAppID         = propKey{*guid("{9F4C2855-9F79-4B39-A8D0-E1D42DE1D5F3}"), 5}
	pkeyDestSeparator = propKey{*guid("{9F4C2855-9F79-4B39-A8D0-E1D42DE1D5F3}"), 6}
)

type propKey struct {
	Fmtid windows.GUID
	Pid   uint32
}

// PROPVARIANT (문자열/불리언 용)
type propVariant struct {
	Vt  uint16
	_   [3]uint16
	Str *uint16 // VT_LPWSTR. VT_BOOL 일 때는 boolVariant 를 씁니다.
	_   uintptr
}

type boolVariant struct {
	Vt  uint16
	_   [3]uint16
	Val int16
	_   [14]byte
}

func comInit() { pCoInitializeEx.Call(0, 0x2) } // COINIT_APARTMENTTHREADED

func createCOM(clsid, iid *windows.GUID) (*comObj, error) {
	var out *comObj
	r, _, _ := pCoCreateInstance.Call(uintptr(unsafe.Pointer(clsid)), 0, 1, // CLSCTX_INPROC_SERVER
		uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out)))
	if int32(r) < 0 {
		return nil, hresult(uint32(r))
	}
	return out, nil
}

func setStringProp(o *comObj, key *propKey, val string) error {
	ps, err := o.query(iidPropertyStore)
	if err != nil {
		return err
	}
	defer ps.release()
	v := propVariant{Vt: 31, Str: utf16p(val)} // VT_LPWSTR
	if err := ps.call(6, uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(&v))); err != nil {
		return err
	}
	return ps.call(7)
}

// ---- IShellLink -----------------------------------------------------------

func newLink(exe, args, iconFile string, iconIdx int) (*comObj, error) {
	l, err := createCOM(clsidShellLink, iidShellLinkW)
	if err != nil {
		return nil, err
	}
	err = errors.Join(
		l.call(20, uintptr(unsafe.Pointer(utf16p(exe)))),
		l.call(11, uintptr(unsafe.Pointer(utf16p(args)))),
		l.call(17, uintptr(unsafe.Pointer(utf16p(iconFile))), uintptr(iconIdx)),
	)
	if err != nil {
		l.release()
		return nil, err
	}
	return l, nil
}

func joinArgs(args []string) string {
	q := make([]string, len(args))
	for i, a := range args {
		q[i] = syscall.EscapeArg(a)
	}
	return strings.Join(q, " ")
}

// iconLocation 은 path 의 아이콘이 들어 있는 파일과 인덱스를 찾습니다. 못 찾으면 빈 문자열입니다.
func iconLocation(path string, depth int) (string, int) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".exe", ".ico":
		return path, 0
	case ".lnk":
		if depth > 0 {
			return "", 0
		}
		l, err := createCOM(clsidShellLink, iidShellLinkW)
		if err != nil {
			return "", 0
		}
		defer l.release()
		pf, err := l.query(iidPersistFile)
		if err != nil {
			return "", 0
		}
		defer pf.release()
		if pf.call(5, uintptr(unsafe.Pointer(utf16p(path))), 0) != nil {
			return "", 0
		}
		buf := make([]uint16, 1024)
		var idx int32
		if l.call(16, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(unsafe.Pointer(&idx))) == nil && buf[0] != 0 {
			return windows.UTF16ToString(buf), int(idx)
		}
		if l.call(3, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0, 0) == nil && buf[0] != 0 {
			return iconLocation(windows.UTF16ToString(buf), depth+1)
		}
		return "", 0
	}
	if st, err := os.Stat(path); err == nil && st.IsDir() {
		return `%SystemRoot%\System32\shell32.dll`, 3
	}
	var fi shFileInfo
	r, _, _ := pSHGetFileInfoW.Call(uintptr(unsafe.Pointer(utf16p(path))), 0,
		uintptr(unsafe.Pointer(&fi)), unsafe.Sizeof(fi), 0x1000) // SHGFI_ICONLOCATION
	if loc := windows.UTF16ToString(fi.DisplayName[:]); r != 0 && loc != "" && loc != "*" {
		return loc, int(fi.IconIndex)
	}
	return `%SystemRoot%\System32\shell32.dll`, 0
}

// ---- 점프 목록 -------------------------------------------------------------

func entriesToCollection(exe string, entries []jumpEntry) (*comObj, error) {
	col, err := createCOM(clsidObjectCollection, iidObjectCollection)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if err := addEntry(col, exe, e); err != nil {
			col.release()
			return nil, err
		}
	}
	return col, nil
}

func addEntry(col *comObj, exe string, e jumpEntry) error {
	if e.Separator {
		l, err := createCOM(clsidShellLink, iidShellLinkW)
		if err != nil {
			return err
		}
		defer l.release()
		ps, err := l.query(iidPropertyStore)
		if err != nil {
			return err
		}
		defer ps.release()
		v := boolVariant{Vt: 11, Val: -1} // VT_BOOL, VARIANT_TRUE
		if err := ps.call(6, uintptr(unsafe.Pointer(&pkeyDestSeparator)), uintptr(unsafe.Pointer(&v))); err != nil {
			return err
		}
		if err := ps.call(7); err != nil {
			return err
		}
		return col.call(5, uintptr(unsafe.Pointer(l)))
	}
	icon, idx := exe, 0
	if e.IconPath != "" {
		if f, i := iconLocation(e.IconPath, 0); f != "" {
			icon, idx = f, i
		}
	}
	l, err := newLink(exe, joinArgs(e.Args), icon, idx)
	if err != nil {
		return err
	}
	defer l.release()
	if err := setStringProp(l, &pkeyTitle, e.Title); err != nil {
		return err
	}
	return col.call(5, uintptr(unsafe.Pointer(l)))
}

// removedIDs 는 사용자가 점프 목록에서 "이 목록에서 제거"한 항목의 itemID 들입니다.
func removedIDs(arr *comObj) map[string]bool {
	out := map[string]bool{}
	var n uint32
	if arr == nil || arr.call(3, uintptr(unsafe.Pointer(&n))) != nil {
		return out
	}
	for i := uint32(0); i < n; i++ {
		var l *comObj
		if arr.call(4, uintptr(i), uintptr(unsafe.Pointer(iidShellLinkW)), uintptr(unsafe.Pointer(&l))) != nil {
			continue
		}
		buf := make([]uint16, 1024)
		if l.call(10, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf))) == nil {
			if f := strings.Fields(windows.UTF16ToString(buf)); len(f) > 0 {
				out[f[len(f)-1]] = true
			}
		}
		l.release()
	}
	return out
}

// updateJumpList 는 그룹 아이콘의 우클릭 목록을 등록합니다. COM 이 초기화된 스레드에서 불러야 합니다.
func updateJumpList(id, category string, items, tasks []jumpEntry) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	dl, err := createCOM(clsidDestinationList, iidCustomDestList)
	if err != nil {
		return err
	}
	defer dl.release()
	if err := dl.call(3, uintptr(unsafe.Pointer(utf16p(id)))); err != nil {
		return fmt.Errorf("SetAppID: %w", err)
	}
	var slots uint32
	var removed *comObj
	if err := dl.call(4, uintptr(unsafe.Pointer(&slots)), uintptr(unsafe.Pointer(iidObjectArray)),
		uintptr(unsafe.Pointer(&removed))); err != nil {
		return fmt.Errorf("BeginList: %w", err)
	}
	defer removed.release()

	if vis := pickVisible(items, removedIDs(removed), int(slots)); len(vis) > 0 {
		col, err := entriesToCollection(exe, vis)
		if err != nil {
			return err
		}
		err = dl.call(5, uintptr(unsafe.Pointer(utf16p(category))), uintptr(unsafe.Pointer(col)))
		col.release()
		if err == eAccessDenied {
			// 윈도우 설정에서 "최근에 연 항목 표시"가 꺼져 있으면 카테고리가 거부됩니다.
			// "작업" 영역은 이 설정의 영향을 받지 않으므로 그쪽에 넣습니다.
			tasks = append(append(vis, jumpEntry{Separator: true}), tasks...)
		} else if err != nil {
			return fmt.Errorf("AppendCategory: %w", err)
		}
	}
	col, err := entriesToCollection(exe, tasks)
	if err != nil {
		return err
	}
	defer col.release()
	if err := dl.call(7, uintptr(unsafe.Pointer(col))); err != nil {
		return fmt.Errorf("AddUserTasks: %w", err)
	}
	return dl.call(8)
}

// ---- 바로가기 --------------------------------------------------------------

// makeShortcut 은 "--group <이름>" 으로 자신을 실행하는 .lnk 를 만듭니다.
// 그룹별 AppUserModelID 를 넣어 두어야 작업표시줄에서 그룹마다 아이콘과 점프 목록이 분리됩니다.
func makeShortcut(group, cfgDir, iconPath string) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	group = strings.TrimSpace(strings.NewReplacer(`"`, "", "'", "", `\`, "", "/", "", ":", "", "*", "", "?", "", "<", "", ">", "", "|", "").Replace(group))
	if group == "" {
		return "", errors.New(T("err_group_empty"))
	}
	dir := filepath.Join(cfgDir, "shortcuts")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if iconPath == "" {
		iconPath = exe
	}
	comInit()
	l, err := newLink(exe, joinArgs([]string{"--group", group}), iconPath, 0)
	if err != nil {
		return "", err
	}
	defer l.release()
	if err := setStringProp(l, &pkeyAppID, appID(group)); err != nil {
		return "", err
	}
	pf, err := l.query(iidPersistFile)
	if err != nil {
		return "", err
	}
	defer pf.release()
	lnk := filepath.Join(dir, group+".lnk")
	if err := pf.call(6, uintptr(unsafe.Pointer(utf16p(lnk))), 1); err != nil {
		return "", err
	}
	exec.Command("explorer.exe", "/select,"+lnk).Start()
	return lnk, nil
}
