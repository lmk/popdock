package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Item 은 팝업 메뉴의 항목 하나입니다.
type Item struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Args string `json:"args,omitempty"`
	Dir  string `json:"dir,omitempty"`
}

// Group 은 작업표시줄 아이콘 하나에 대응하는 항목 묶음입니다.
type Group struct {
	Name  string `json:"name"`
	Items []Item `json:"items"`
}

// Config 는 config.json 전체입니다.
type Config struct {
	// Language 는 "auto"(기본, 시스템 언어), "ko", "en" 등 locales/ 에 있는 코드입니다.
	Language string  `json:"language,omitempty"`
	Groups   []Group `json:"groups"`

	path string
}

// ConfigPath 는 설정 파일 경로를 돌려줍니다.
// 환경변수 POPDOCK_CONFIG 가 있으면 그것을 우선합니다.
func ConfigPath() (string, error) {
	if p := os.Getenv("POPDOCK_CONFIG"); p != "" {
		return p, nil
	}
	dir, err := os.UserConfigDir() // Windows: %APPDATA%
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "PopDock", "config.json"), nil
}

// LoadConfig 는 설정을 읽습니다. 파일이 없으면 빈 설정을 돌려줍니다.
func LoadConfig(path string) (*Config, error) {
	c := &Config{path: path}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return nil, err
	}
	data = []byte(strings.TrimPrefix(string(data), "\ufeff")) // 메모장이 붙이는 BOM 제거
	if err := json.Unmarshal(data, c); err != nil {
		return nil, err
	}
	return c, nil
}

// Save 는 임시 파일에 쓴 뒤 교체하는 방식으로 안전하게 저장합니다.
func (c *Config) Save() error {
	if err := os.MkdirAll(filepath.Dir(c.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp := c.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, c.path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// EnsureGroup 은 이름이 같은 그룹(대소문자 무시)의 인덱스를 돌려주고, 없으면 만듭니다.
func (c *Config) EnsureGroup(name string) int {
	for i := range c.Groups {
		if strings.EqualFold(c.Groups[i].Name, name) {
			return i
		}
	}
	c.Groups = append(c.Groups, Group{Name: name})
	return len(c.Groups) - 1
}

// groupOrDefault 는 이름이 비어 있으면 첫 그룹(없으면 "기본")의 이름을 돌려줍니다.
func (c *Config) groupOrDefault(name string) string {
	if name = strings.TrimSpace(name); name != "" {
		return name
	}
	if len(c.Groups) > 0 {
		return c.Groups[0].Name
	}
	return T("default_group")
}

// AddItem 은 항목을 끝에 추가합니다. 같은 경로가 이미 있으면 false 입니다.
func (g *Group) AddItem(it Item) bool {
	for _, e := range g.Items {
		if strings.EqualFold(e.Path, it.Path) && e.Args == it.Args {
			return false
		}
	}
	g.Items = append(g.Items, it)
	return true
}

// RemoveItem 은 i 번째 항목을 지웁니다.
func (g *Group) RemoveItem(i int) {
	if i < 0 || i >= len(g.Items) {
		return
	}
	g.Items = append(g.Items[:i], g.Items[i+1:]...)
}

// MoveItem 은 i 번째 항목을 delta 만큼 옮기고 새 인덱스를 돌려줍니다.
func (g *Group) MoveItem(i, delta int) int {
	j := i + delta
	if i < 0 || i >= len(g.Items) || j < 0 || j >= len(g.Items) {
		return i
	}
	g.Items[i], g.Items[j] = g.Items[j], g.Items[i]
	return j
}
