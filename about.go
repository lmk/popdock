package main

import "strings"

const (
	appName = "PopDock"
	repoURL = "https://github.com/lmk/popdock"
)

// version 은 프로그램 버전입니다. 릴리스할 때 이 값을 올리면 소개 창과 --version 에 반영됩니다.
// 탐색기와 작업 관리자에 보이는 버전은 versioninfo.json 에 있으므로 함께 바꿔야 합니다(README 참고).
// 빌드할 때 -ldflags "-X main.version=1.2.3" 으로 덮어쓸 수도 있습니다.
var version = "0.3.2"

// aboutText 는 소개 창/--about 에 보여 줄 문구를 만듭니다.
// withPrompt 가 true 면 끝에 "GitHub 페이지를 여시겠습니까?" 질문을 붙입니다.
func aboutText(withPrompt bool) string {
	var b strings.Builder
	b.WriteString(appName + "\n\n")
	b.WriteString(T("about_description") + "\n\n")
	b.WriteString(T("about_version", version) + "\n")
	b.WriteString(T("about_github", repoURL))
	if withPrompt {
		b.WriteString("\n\n" + T("about_open_prompt"))
	}
	return b.String()
}
