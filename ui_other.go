//go:build !windows

package main

import (
	"errors"
	"fmt"
	"os"
)

func showMessage(title, text string) { fmt.Fprintf(os.Stderr, "%s: %s\n", title, text) }

func runPopup(*Config, *Group, func()) error {
	return errors.New(T("err_windows_only"))
}

func makeShortcut(string, string, string) (string, error) {
	return "", errors.New(T("err_windows_only_short"))
}

// detectSystemLang 은 환경변수(LC_ALL, LC_MESSAGES, LANG)에서 언어를 찾습니다.
func detectSystemLang() string {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(k); v != "" && v != "C" && v != "POSIX" {
			return v
		}
	}
	return ""
}
