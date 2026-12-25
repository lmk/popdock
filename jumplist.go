package main

import (
	"embed"
	"fmt"
	"hash/fnv"
	"strings"
)

// 점프 목록(작업표시줄 아이콘 우클릭 메뉴)에 넣을 내용을 정합니다.
// 실제 등록(COM 호출)은 com_windows.go 에 있습니다.

//go:embed assets/menu/*.ico
var menuIcons embed.FS

// jumpEntry 는 점프 목록의 줄 하나입니다. Args 로 popdock.exe 를 다시 실행합니다.
type jumpEntry struct {
	Title     string
	Args      []string
	IconPath  string // 실행 항목: 아이콘을 얻을 파일
	MenuIcon  string // 설정 항목: assets/menu/<이름>.ico
	Separator bool
}

func hash32(s string) string {
	h := fnv.New32a()
	h.Write([]byte(s))
	return fmt.Sprintf("%08x", h.Sum32())
}

// appID 는 그룹별 AppUserModelID 입니다. 그룹마다 달라야 작업표시줄에서 아이콘이 합쳐지지 않고,
// 점프 목록도 따로 가질 수 있습니다. 공백을 쓸 수 없어서 이름 대신 해시를 씁니다.
func appID(group string) string {
	return "lmk.PopDock." + hash32(strings.ToLower(strings.TrimSpace(group)))
}

// itemID 는 항목을 가리키는 짧은 식별자입니다. 순서가 바뀌어도 같은 항목을 가리킵니다.
func itemID(it Item) string {
	return hash32(strings.ToLower(it.Path) + "\x00" + it.Args)
}

// FindItem 은 itemID 로 항목을 찾습니다. 없으면 nil 입니다.
func (g *Group) FindItem(id string) *Item {
	for i := range g.Items {
		if itemID(g.Items[i]) == id {
			return &g.Items[i]
		}
	}
	return nil
}

// jumpItems 는 실행 항목들을 점프 목록 줄로 바꿉니다.
func jumpItems(g *Group) []jumpEntry {
	var out []jumpEntry
	for _, it := range g.Items {
		out = append(out, jumpEntry{
			Title:    it.Name,
			Args:     []string{"--group", g.Name, "--open", itemID(it)},
			IconPath: it.Path,
		})
	}
	return out
}

// jumpTasks 는 설정/정보 메뉴입니다.
func jumpTasks(g *Group) []jumpEntry {
	task := func(key, name string) jumpEntry {
		return jumpEntry{Title: T(key), Args: []string{"--group", g.Name, "--task", name}, MenuIcon: name}
	}
	auto := "menu_autostart_on"
	if autostartEnabled() {
		auto = "menu_autostart_off"
	}
	return []jumpEntry{
		task("menu_add", "add"),
		task("menu_edit", "edit"),
		task("menu_language", "language"),
		task(auto, "autostart"),
		task("menu_about", "about"),
		{Separator: true},
		task("menu_quit", "quit"),
	}
}

// pickVisible 은 사용자가 점프 목록에서 지운 항목을 빼고 최대 limit 개까지 고릅니다.
// (방금 지운 항목을 다시 넣으면 윈도우가 카테고리 전체를 거부합니다.)
func pickVisible(items []jumpEntry, removed map[string]bool, limit int) []jumpEntry {
	var out []jumpEntry
	for _, e := range items {
		if len(out) >= limit {
			break
		}
		if !removed[e.Args[len(e.Args)-1]] {
			out = append(out, e)
		}
	}
	return out
}

// jumpSignature 는 점프 목록 내용이 바뀌었는지 비교하기 위한 값입니다.
func jumpSignature(g *Group) string {
	return fmt.Sprintf("%s|%v|%q|%q", curLang, autostartEnabled(), g.Name, g.Items)
}
