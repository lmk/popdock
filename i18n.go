package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"path"
	"sort"
	"strings"
)

// 언어팩: locales/<코드>.json (예: ko.json, en.json) 을 exe 에 포함합니다.
// 새 언어를 추가하려면 en.json 을 복사해 번역하고 "_name"(메뉴에 보일 언어 이름)을 채운 뒤
// 다시 빌드하면 됩니다. 우클릭 → 언어 메뉴에 자동으로 나타납니다.

//go:embed locales/*.json
var localeFS embed.FS

const (
	langAuto     = "auto" // config.language 값: 시스템 언어를 따릅니다.
	langFallback = "en"   // 키가 없을 때 대신 쓰는 언어
	nameKey      = "_name"
)

var (
	packs     = map[string]map[string]string{} // 언어 코드 → (키 → 문자열)
	langCodes []string                         // 사용 가능한 언어 코드(정렬됨)
	curLang   = langFallback
)

func init() {
	entries, err := localeFS.ReadDir("locales")
	if err != nil {
		panic(err)
	}
	for _, e := range entries {
		code := strings.TrimSuffix(e.Name(), ".json")
		data, err := localeFS.ReadFile(path.Join("locales", e.Name()))
		if err != nil {
			panic(err)
		}
		m := map[string]string{}
		if err := json.Unmarshal(data, &m); err != nil {
			panic(fmt.Sprintf("locales/%s: %v", e.Name(), err))
		}
		packs[code] = m
		langCodes = append(langCodes, code)
	}
	sort.Strings(langCodes)
}

// T 는 현재 언어의 문자열을 돌려줍니다. 키가 없으면 영어, 그것도 없으면 키 자체를 돌려줍니다.
// args 가 있으면 fmt.Sprintf 로 채웁니다.
func T(key string, args ...any) string {
	s, ok := packs[curLang][key]
	if !ok {
		if s, ok = packs[langFallback][key]; !ok {
			s = key
		}
	}
	if len(args) > 0 {
		return fmt.Sprintf(s, args...)
	}
	return s
}

// SetLang 은 현재 언어를 바꿉니다. 지원하지 않는 코드면 영어를 씁니다.
func SetLang(code string) {
	if _, ok := packs[code]; !ok {
		code = langFallback
	}
	curLang = code
}

// langName 은 언어 코드에 해당하는 표시 이름(자기 언어 표기)을 돌려줍니다.
func langName(code string) string {
	if n := packs[code][nameKey]; n != "" {
		return n
	}
	return code
}

// normalizeLang 은 "ko", "ko-KR", "ko_KR.UTF-8" 같은 값을 사용 가능한 언어 코드로 바꿉니다.
// 지원하지 않거나 "auto"/빈 값이면 "" 를 돌려줍니다.
func normalizeLang(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if i := strings.IndexAny(s, "-_.@"); i >= 0 {
		s = s[:i]
	}
	if _, ok := packs[s]; ok {
		return s
	}
	return ""
}

// ResolveLang 은 설정값(config.language)을 실제 언어 코드로 풀어 줍니다.
// "ko"/"en" 처럼 지원하는 코드면 그대로, 그 외(빈 값, "auto")는 시스템 언어를 따릅니다.
func ResolveLang(setting string) string {
	if c := normalizeLang(setting); c != "" {
		return c
	}
	if c := normalizeLang(detectSystemLang()); c != "" {
		return c
	}
	return langFallback
}
