package main

import (
	"errors"
	"strings"
)

// shortcutNames 는 바로가기가 실행할 그룹 이름과 .lnk 파일 이름(확장자 제외)을 돌려줍니다.
// 실행 이름은 사용자가 준 이름을 그대로 쓰고, 파일 이름만 윈도우에서 쓸 수 있게 바꿉니다.
// 파일 이름이 달라지면 해시를 붙여, 서로 다른 그룹이 같은 파일을 덮어쓰지 않게 합니다.
func shortcutNames(group string) (launch, file string, err error) {
	launch = strings.TrimSpace(group)
	if launch == "" {
		return "", "", errors.New("empty group")
	}
	file = strings.TrimSpace(strings.NewReplacer(
		`"`, "", `'`, "", `\`, "", `/`, "", `:`, "", `*`, "", `?`, "", `<`, "", `>`, "", `|`, "",
	).Replace(launch))
	file = strings.TrimRight(file, " .")
	if file == "" {
		file = "group"
	}
	if file != launch {
		file += "-" + hash32(strings.ToLower(launch))
	}
	return launch, file, nil
}
