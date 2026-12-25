//go:build windows

package main

import (
	"os"
	"syscall"

	"golang.org/x/sys/windows/registry"
)

// 윈도우 시작 시 자동 실행(선택 사항). 현재 사용자의 Run 키에 등록하므로 관리자 권한이 필요 없습니다.
// 레지스트리가 유일한 기준이며 config.json 에는 저장하지 않습니다.

const (
	runKey      = `Software\Microsoft\Windows\CurrentVersion\Run`
	approvedKey = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`
)

func autostartCommand() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return syscall.EscapeArg(exe) + " --background", nil
}

func autostartEnabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	if _, _, err := k.GetStringValue(appName); err != nil {
		return false
	}
	// 작업 관리자의 "시작 앱"에서 끈 경우: 첫 바이트가 홀수입니다.
	if a, err := registry.OpenKey(registry.CURRENT_USER, approvedKey, registry.QUERY_VALUE); err == nil {
		defer a.Close()
		if b, _, err := a.GetBinaryValue(appName); err == nil && len(b) > 0 && b[0]&1 == 1 {
			return false
		}
	}
	return true
}

func setAutostart(on bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	// 작업 관리자에서 껐던 기록이 남아 있으면 다시 켜도 실행되지 않으므로 지웁니다.
	if a, err := registry.OpenKey(registry.CURRENT_USER, approvedKey, registry.SET_VALUE); err == nil {
		_ = a.DeleteValue(appName)
		a.Close()
	}
	if !on {
		if err := k.DeleteValue(appName); err != nil && err != registry.ErrNotExist {
			return err
		}
		return nil
	}
	cmd, err := autostartCommand()
	if err != nil {
		return err
	}
	return k.SetStringValue(appName, cmd)
}
