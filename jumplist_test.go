package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestAppID(t *testing.T) {
	a, b := appID("게임"), appID("업무")
	if a == b {
		t.Fatal("그룹마다 AppUserModelID 가 달라야 합니다")
	}
	if appID("Games") != appID(" games ") {
		t.Fatal("대소문자/앞뒤 공백은 무시해야 합니다")
	}
	if strings.Contains(a, " ") || len(a) > 128 {
		t.Fatalf("형식 오류: %q", a)
	}
}

func TestFindItemSurvivesReorder(t *testing.T) {
	g := &Group{Name: "g", Items: []Item{{Name: "A", Path: `C:\a.exe`}, {Name: "A2", Path: `C:\a.exe`, Args: "-x"}}}
	id := itemID(g.Items[1])
	g.MoveItem(1, -1)
	if it := g.FindItem(id); it == nil || it.Name != "A2" {
		t.Fatalf("got %+v", it)
	}
	if g.FindItem("none") != nil {
		t.Fatal("없는 항목은 nil 이어야 합니다")
	}
}

// 모든 설정 항목에는 내장 아이콘이 있어야 합니다.
func TestTasksHaveIcons(t *testing.T) {
	tasks := jumpTasks(&Group{Name: "g"})
	if len(tasks) != 1 {
		t.Errorf("점프 목록의 설정 항목은 하나여야 합니다: %d개", len(tasks))
	}
	for _, e := range tasks {
		if e.Separator {
			continue
		}
		if _, err := menuIcons.ReadFile("assets/menu/" + e.MenuIcon + ".ico"); err != nil {
			t.Errorf("%s: %v", e.Title, err)
		}
	}
}

func TestPickVisible(t *testing.T) {
	g := &Group{Name: "g"}
	for _, p := range []string{"a", "b", "c", "d"} {
		g.AddItem(Item{Name: p, Path: p})
	}
	got := pickVisible(jumpItems(g), map[string]bool{itemID(g.Items[1]): true}, 2)
	if len(got) != 2 || got[0].Title != "a" || got[1].Title != "c" {
		t.Fatalf("got %+v", got)
	}
}

// 소개 창의 버전과 exe 파일 정보의 버전이 어긋나지 않게 합니다.
func TestVersionInfoMatches(t *testing.T) {
	data, err := os.ReadFile("versioninfo.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		StringFileInfo struct{ FileVersion, ProductVersion string }
	}
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}
	if v.StringFileInfo.FileVersion != version || v.StringFileInfo.ProductVersion != version {
		t.Errorf("versioninfo.json %+v, about.go %s", v.StringFileInfo, version)
	}
	syso, err := os.ReadFile("rsrc_windows_amd64.syso")
	if err != nil {
		t.Fatal(err)
	}
	var want []byte
	for _, c := range []byte(version) {
		want = append(want, c, 0)
	}
	if !bytes.Contains(syso, want) {
		t.Error("rsrc_windows_amd64.syso 를 다시 만들어야 합니다")
	}
}
