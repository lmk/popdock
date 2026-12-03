package main

import (
	"reflect"
	"regexp"
	"strings"
	"testing"
)

var verbRe = regexp.MustCompile(`%[-+# 0-9.]*[a-zA-Z%]`)

func TestPacksLoaded(t *testing.T) {
	for _, want := range []string{"ko", "en"} {
		if _, ok := packs[want]; !ok {
			t.Fatalf("locales/%s.json 이 없습니다", want)
		}
	}
	if !sortedStrings(langCodes) {
		t.Fatalf("langCodes 가 정렬되어 있지 않습니다: %v", langCodes)
	}
}

func sortedStrings(a []string) bool {
	for i := 1; i < len(a); i++ {
		if a[i-1] > a[i] {
			return false
		}
	}
	return true
}

// 모든 언어팩은 영어(기준)와 키가 같아야 하고, 서식 지정자(%s 등)도 같아야 합니다.
func TestPacksHaveSameKeysAndVerbs(t *testing.T) {
	base := packs[langFallback]
	for code, pack := range packs {
		for k, v := range pack {
			if strings.TrimSpace(v) == "" {
				t.Errorf("[%s] %q 가 비어 있습니다", code, k)
			}
			bv, ok := base[k]
			if !ok {
				t.Errorf("[%s] %q 키가 %s 에 없습니다", code, k, langFallback)
				continue
			}
			if got, want := verbRe.FindAllString(v, -1), verbRe.FindAllString(bv, -1); !reflect.DeepEqual(got, want) {
				t.Errorf("[%s] %q 서식 지정자 불일치: %v != %v", code, k, got, want)
			}
		}
		for k := range base {
			if _, ok := pack[k]; !ok {
				t.Errorf("[%s] %q 번역이 없습니다", code, k)
			}
		}
		if pack[nameKey] == "" {
			t.Errorf("[%s] %q(언어 표시 이름)가 없습니다", code, nameKey)
		}
	}
}

func TestTranslate(t *testing.T) {
	defer SetLang(curLang)

	SetLang("ko")
	if got := T("menu_close"); got != "닫기 (Esc)" {
		t.Fatalf("ko: %q", got)
	}
	SetLang("en")
	if got := T("menu_close"); got != "Close (Esc)" {
		t.Fatalf("en: %q", got)
	}
	if got := T("err_launch", `C:\a.exe`); !strings.Contains(got, `C:\a.exe`) {
		t.Fatalf("인자 치환 실패: %q", got)
	}
	if got := T("no_such_key"); got != "no_such_key" {
		t.Fatalf("없는 키는 키 자체를 돌려줘야 합니다: %q", got)
	}
	SetLang("xx") // 지원하지 않는 언어 → 영어
	if curLang != langFallback {
		t.Fatalf("curLang=%q", curLang)
	}
}

func TestNormalizeAndResolveLang(t *testing.T) {
	cases := map[string]string{
		"ko": "ko", "KO": "ko", "ko-KR": "ko", "ko_KR.UTF-8": "ko", " en-US ": "en",
		"auto": "", "": "", "xx": "", "fr-FR": "",
	}
	for in, want := range cases {
		if got := normalizeLang(in); got != want {
			t.Errorf("normalizeLang(%q)=%q, want %q", in, got, want)
		}
	}
	if got := ResolveLang("en"); got != "en" {
		t.Errorf("ResolveLang(en)=%q", got)
	}
	if got := ResolveLang("ko-KR"); got != "ko" {
		t.Errorf("ResolveLang(ko-KR)=%q", got)
	}
	if got := ResolveLang("auto"); packs[got] == nil {
		t.Errorf("ResolveLang(auto)=%q: 사용할 수 없는 언어", got)
	}
}

func TestAboutText(t *testing.T) {
	defer SetLang(curLang)
	for _, code := range langCodes {
		SetLang(code)
		for _, withPrompt := range []bool{false, true} {
			s := aboutText(withPrompt)
			for _, must := range []string{appName, version, repoURL} {
				if !strings.Contains(s, must) {
					t.Errorf("[%s] 소개 문구에 %q 가 없습니다:\n%s", code, must, s)
				}
			}
			if hasPrompt := strings.Contains(s, T("about_open_prompt")); hasPrompt != withPrompt {
				t.Errorf("[%s] withPrompt=%v 인데 질문 포함=%v", code, withPrompt, hasPrompt)
			}
		}
	}
	if !strings.HasPrefix(repoURL, "https://github.com/") {
		t.Errorf("repoURL=%q", repoURL)
	}
}
