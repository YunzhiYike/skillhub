package main

import (
	"log"
	"os"
	"path/filepath"
)

func main() {
	file := filepath.Join("apps", "desktop", "frontend", "dist", "index.html")
	if _, err := os.Stat(file); err == nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(`<!doctype html><html lang="zh-CN"><body>SkillHub 正在构建界面</body></html>`), 0644); err != nil {
		log.Fatal(err)
	}
}
