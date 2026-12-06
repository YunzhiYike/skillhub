package application

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"skillhub/contract"
)

func (e *Engine) categories(skills []contract.Skill) ([]string, error) {
	out := []string{"开发工具", "代码质量", "内容创作", "自动化"}
	seen := map[string]bool{}
	for _, name := range out {
		seen[name] = true
	}
	var custom []string
	if err := e.Store.List(e.ctx, "categories", &custom); err != nil {
		return nil, err
	}
	for _, skill := range skills {
		custom = append(custom, skill.Category)
	}
	for _, name := range custom {
		if name != "" && !seen[name] {
			out = append(out, name)
			seen[name] = true
		}
	}
	return out, nil
}

// CreateCategory persists even empty categories independently of Skill content.
func (e *Engine) CreateCategory(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 32 {
		return "", errors.New("分类名称需为 1–32 个字符")
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return "", errors.New("分类名称不能包含换行或控制字符")
		}
	}
	if err := e.Store.Put(e.ctx, "categories", name, name); err != nil {
		return "", err
	}
	e.changed("categories")
	return name, nil
}
