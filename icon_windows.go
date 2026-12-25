//go:build windows

package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unsafe"
)

// 점프 목록은 "아이콘이 들어 있는 파일 경로"만 받습니다. .url, .lnk, 폴더, 스토어 앱, 문서 등은
// 그런 파일을 알아내기 어렵거나 불가능하므로, 셸이 주는 아이콘(좌클릭 팝업과 같은 그림)을
// .ico 파일로 저장해 그 경로를 넘깁니다.

var (
	pGetIconInfo = user32.NewProc("GetIconInfo")
	pDestroyIcon = user32.NewProc("DestroyIcon")
	pGetDC       = user32.NewProc("GetDC")
	pReleaseDC   = user32.NewProc("ReleaseDC")
	pGetDIBits   = gdi32.NewProc("GetDIBits")
	pGetObjectW  = gdi32.NewProc("GetObjectW")
)

type iconInfo struct {
	IsIcon     int32
	HotX, HotY uint32
	Mask       uintptr
	Color      uintptr
}

type bitmapT struct {
	Type, Width, Height, WidthBytes int32
	Planes, BitsPixel               uint16
	Bits                            uintptr
}

type bitmapInfoHeader struct {
	Size          uint32
	Width, Height int32
	Planes, Bits  uint16
	Compression   uint32
	SizeImage     uint32
	XPels, YPels  int32
	ClrUsed       uint32
	ClrImportant  uint32
}

// iconToICO 는 HICON 을 .ico 파일 내용으로 바꿉니다.
func iconToICO(h uintptr) ([]byte, error) {
	var ii iconInfo
	if r, _, err := pGetIconInfo.Call(h, uintptr(unsafe.Pointer(&ii))); r == 0 {
		return nil, err
	}
	defer pDeleteObject.Call(ii.Mask)
	if ii.Color == 0 {
		return nil, errors.New("monochrome icon")
	}
	defer pDeleteObject.Call(ii.Color)
	var bm bitmapT
	if r, _, err := pGetObjectW.Call(ii.Color, unsafe.Sizeof(bm), uintptr(unsafe.Pointer(&bm))); r == 0 {
		return nil, err
	}
	w, hgt := bm.Width, bm.Height
	if w <= 0 || hgt <= 0 || w > 256 || hgt > 256 {
		return nil, errors.New("unexpected icon size")
	}
	dc, _, _ := pGetDC.Call(0)
	defer pReleaseDC.Call(0, dc)
	read := func(bmp uintptr) ([]byte, error) {
		// GetDIBits 가 헤더 뒤에 색상표를 쓸 수 있어 여유 공간을 둡니다.
		var bi struct {
			H bitmapInfoHeader
			_ [256]uint32
		}
		bi.H = bitmapInfoHeader{Size: 40, Width: w, Height: hgt, Planes: 1, Bits: 32}
		px := make([]byte, int(w)*int(hgt)*4)
		r, _, err := pGetDIBits.Call(dc, bmp, 0, uintptr(hgt), uintptr(unsafe.Pointer(&px[0])), uintptr(unsafe.Pointer(&bi)), 0)
		if r == 0 {
			return nil, err
		}
		return px, nil
	}
	px, err := read(ii.Color)
	if err != nil {
		return nil, err
	}
	hasAlpha := false
	for i := 3; i < len(px); i += 4 {
		if px[i] != 0 {
			hasAlpha = true
			break
		}
	}
	if !hasAlpha { // 알파가 없는 옛 형식: 마스크에서 투명도를 만듭니다.
		mask, err := read(ii.Mask)
		if err != nil {
			return nil, err
		}
		for i := 0; i < len(px); i += 4 {
			if mask[i] == 0 {
				px[i+3] = 255
			}
		}
	}

	andMask := make([]byte, int((w+31)/32*4)*int(hgt))
	size := uint32(40 + len(px) + len(andMask))
	var b bytes.Buffer
	put := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) }
	put([]uint16{0, 1, 1})                   // ICONDIR
	put([]uint8{uint8(w), uint8(hgt), 0, 0}) // ICONDIRENTRY (256 은 0 으로 기록)
	put([]uint16{1, 32})                     // planes, bpp
	put([]uint32{size, 22})                  // 크기, 위치
	put(bitmapInfoHeader{Size: 40, Width: w, Height: hgt * 2, Planes: 1, Bits: 32})
	b.Write(px)
	b.Write(andMask)
	return b.Bytes(), nil
}

// urlIcon 은 인터넷 바로가기(.url)에 적힌 아이콘 파일을 읽습니다.
func urlIcon(path string) (file string, idx int) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", 0
	}
	for _, line := range strings.Split(string(data), "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "iconfile":
			file = strings.TrimSpace(v)
		case "iconindex":
			idx, _ = strconv.Atoi(strings.TrimSpace(v))
		}
	}
	if st, err := os.Stat(file); err != nil || st.IsDir() {
		return "", 0
	}
	return file, idx
}

// jumpIcon 은 점프 목록에 쓸 아이콘 파일과 인덱스를 돌려줍니다. dir 은 .ico 를 저장할 폴더입니다.
func jumpIcon(path, dir string) (string, int, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".exe", ".ico":
		if st, err := os.Stat(path); err == nil && !st.IsDir() {
			return path, 0, nil
		}
	case ".url":
		if f, i := urlIcon(path); f != "" {
			return f, i, nil
		}
	}
	h := loadIcon(path)
	if h == 0 {
		return "", 0, errors.New("no icon: " + path)
	}
	defer pDestroyIcon.Call(h)
	data, err := iconToICO(h)
	if err != nil {
		return "", 0, err
	}
	// 셸이 경로 기준으로 아이콘을 기억하므로, 그림이 바뀌면 파일 이름도 바뀌게 합니다.
	prefix := "item-" + hash32(strings.ToLower(path)) + "-"
	file := filepath.Join(dir, prefix+hash32(string(data))+".ico")
	if err := writeIfMissing(file, data); err != nil {
		return "", 0, err
	}
	old, _ := filepath.Glob(filepath.Join(dir, prefix+"*.ico"))
	for _, f := range old {
		if f != file {
			_ = os.Remove(f)
		}
	}
	return file, 0, nil
}

// menuIcon 은 내장된 메뉴 아이콘을 파일로 풀어 경로를 돌려줍니다.
func menuIcon(name, dir string) (string, error) {
	data, err := menuIcons.ReadFile("assets/menu/" + name + ".ico")
	if err != nil {
		return "", err
	}
	file := filepath.Join(dir, "menu-"+name+"-"+hash32(string(data))+".ico")
	return file, writeIfMissing(file, data)
}

func writeIfMissing(file string, data []byte) error {
	if st, err := os.Stat(file); err == nil && st.Size() == int64(len(data)) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, data, 0o644)
}
