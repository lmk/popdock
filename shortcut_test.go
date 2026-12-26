package main

import "testing"

func TestShortcutNamesKeepLaunchName(t *testing.T) {
	launch, file, err := shortcutNames("  게임  ")
	if err != nil || launch != "게임" || file != "게임" {
		t.Fatalf("plain: %q %q %v", launch, file, err)
	}
	aLaunch, aFile, err := shortcutNames("게임:1")
	if err != nil || aLaunch != "게임:1" {
		t.Fatalf("launch name changed: %q %v", aLaunch, err)
	}
	_, bFile, err := shortcutNames("게임1")
	if err != nil {
		t.Fatal(err)
	}
	if aFile == bFile {
		t.Fatalf("다른 그룹이 같은 파일 이름을 씁니다: %q", aFile)
	}
	if _, _, err := shortcutNames("   "); err == nil {
		t.Fatal("빈 이름은 거부해야 합니다")
	}
}
