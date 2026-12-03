package main

import (
	"path/filepath"
	"testing"
)

func TestConfigRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "config.json")
	c, err := LoadConfig(p)
	if err != nil {
		t.Fatal(err)
	}
	gi := c.EnsureGroup("게임")
	g := &c.Groups[gi]
	if !g.AddItem(Item{Name: "A", Path: `C:\a.exe`}) || !g.AddItem(Item{Name: "B", Path: `C:\b.exe`}) {
		t.Fatal("add failed")
	}
	if g.AddItem(Item{Name: "dup", Path: `c:\A.EXE`}) {
		t.Fatal("duplicate path should be rejected")
	}
	if err := c.Save(); err != nil {
		t.Fatal(err)
	}
	c2, err := LoadConfig(p)
	if err != nil {
		t.Fatal(err)
	}
	if got := c2.EnsureGroup("게임"); got != 0 || len(c2.Groups[0].Items) != 2 {
		t.Fatalf("unexpected: %+v", c2.Groups)
	}
}

func TestMoveRemove(t *testing.T) {
	g := &Group{Items: []Item{{Name: "1"}, {Name: "2"}, {Name: "3"}}}
	if i := g.MoveItem(0, 1); i != 1 || g.Items[1].Name != "1" {
		t.Fatal("move down")
	}
	if i := g.MoveItem(0, -1); i != 0 {
		t.Fatal("move out of range must be no-op")
	}
	g.RemoveItem(1)
	if len(g.Items) != 2 || g.Items[1].Name != "3" {
		t.Fatalf("remove: %+v", g.Items)
	}
}
