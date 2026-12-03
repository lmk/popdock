//go:build !windows

package main

import (
	"errors"
	"fmt"
	"os"
)

func showMessage(title, text string) { fmt.Fprintf(os.Stderr, "%s: %s\n", title, text) }

func runPopup(*Config, *Group, func()) error {
	return errors.New("PopDock 는 Windows 에서만 실행됩니다")
}

func makeShortcut(string, string, string) (string, error) {
	return "", errors.New("Windows 에서만 지원됩니다")
}
