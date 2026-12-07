// Package projectscan builds bounded, read-only project context for rule generation.
package projectscan

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	enry "github.com/go-enry/go-enry/v2"
	ignore "github.com/sabhiram/go-gitignore"
	"skillhub/contract"
)

const MaxEntries = 20000
const MaxEvidence = 64
const MaxContextBytes = 256 << 10
const MaxSnippetBytes = 12 << 10

var errLimit = errors.New("scan limit")

type rule struct {
	base     string
	matcher  *ignore.GitIgnore
	negative bool
}
type candidate struct {
	path, kind string
	rank       int
}

var excludedDirs = map[string]bool{
	".git": true, ".svn": true, ".hg": true, "node_modules": true, "vendor": true, "dist": true, "build": true,
	"target": true, ".next": true, ".nuxt": true, ".output": true, "coverage": true, ".venv": true, "venv": true,
	"__pycache__": true, ".idea": true, ".cache": true, "artifacts": true, ".data": true, "bin": true, "obj": true,
}

func sensitive(name string) bool {
	name = strings.ToLower(name)
	if strings.HasPrefix(name, ".env") || strings.HasPrefix(name, "id_rsa") || strings.HasPrefix(name, "id_ed25519") {
		return true
	}
	for _, word := range []string{"secret", "credential", "password", "token", "private-key", "private_key"} {
		if strings.Contains(name, word) {
			return true
		}
	}
	for _, ext := range []string{".pem", ".key", ".p12", ".pfx", ".db", ".sqlite", ".sqlite3", ".log", ".lock"} {
		if strings.HasSuffix(name, ext) {
			return true
		}
	}
	return name == ".npmrc" || name == ".netrc" || name == "package-lock.json" || name == "go.sum" || name == "yarn.lock" || name == "pnpm-lock.yaml"
}

func classify(p string) (string, int) {
	n := strings.ToLower(path.Base(p))
	ext := path.Ext(n)
	switch n {
	case "agents.md", "claude.md", ".cursorrules", "contributing.md", "copilot-instructions.md":
		return "规范", 0
	case "package.json", "go.mod", "go.work", "composer.json", "pyproject.toml", "requirements.txt", "cargo.toml", "pom.xml", "build.gradle", "build.gradle.kts", "gemfile", "pubspec.yaml", "mix.exs":
		return "依赖清单", 1
	case "makefile", "justfile", "taskfile.yml", "taskfile.yaml", "dockerfile", "docker-compose.yml", "compose.yaml", ".editorconfig":
		return "工程配置", 2
	case "readme.md", "development.md", "architecture.md":
		return "文档", 3
	}
	for _, prefix := range []string{"tsconfig", "eslint.config", ".eslintrc", ".prettierrc", "prettier.config", "vite.config", "next.config", "nuxt.config", "webpack.config", "vitest.config", "playwright.config", "tailwind.config", ".golangci", "phpunit.xml", "phpstan", "rustfmt", "pytest.ini", "ruff.toml", ".ruff.toml"} {
		if strings.HasPrefix(n, prefix) {
			return "工程配置", 2
		}
	}
	if ext == ".csproj" || ext == ".fsproj" {
		return "依赖清单", 1
	}
	if (strings.HasPrefix(p, ".github/workflows/") && (ext == ".yml" || ext == ".yaml")) || (strings.HasPrefix(p, ".cursor/rules/") && (ext == ".mdc" || ext == ".md")) {
		return "规范", 2
	}
	if ext == ".md" && (strings.HasPrefix(p, "docs/") || strings.HasPrefix(p, "doc/")) {
		return "文档", 4
	}
	lang, _ := enry.GetLanguageByExtension(n)
	if enry.GetLanguageType(lang) == enry.Programming || enry.GetLanguageType(lang) == enry.Markup {
		rank := 8
		if strings.Contains(n, "test") || strings.Contains(p, "/tests/") {
			rank = 7
		}
		if n == "main.go" || strings.HasPrefix(n, "main.") || strings.HasPrefix(n, "app.") || strings.Contains(p, "/controller") || strings.Contains(p, "/service") || strings.Contains(p, "/components/") {
			rank = 6
		}
		return "代码样本", rank
	}
	return "", 100
}

var privateBlock = regexp.MustCompile(`(?s)-----BEGIN [^-\r\n]*PRIVATE KEY-----.*?-----END [^-\r\n]*PRIVATE KEY-----`)
var credentialLine = regexp.MustCompile(`(?im)^.*(?:api[_-]?key|access[_-]?key|secret|password|passwd|authorization|bearer\s|(?:access|refresh)[_-]?token)\s*["']?\s*[:=].*$`)
var knownKey = regexp.MustCompile(`(?:sk-[A-Za-z0-9_-]{16,}|AIza[A-Za-z0-9_-]{20,}|gh[pousr]_[A-Za-z0-9_]{20,}|AKIA[A-Z0-9]{16})`)
var urlCredential = regexp.MustCompile(`(?i)(https?://)[^\s/@]+:[^\s/@]+@`)

func Redact(text string) (string, bool) {
	out := privateBlock.ReplaceAllString(text, "[已隐藏私钥]")
	out = credentialLine.ReplaceAllString(out, "[已隐藏凭证字段]")
	out = knownKey.ReplaceAllString(out, "[已隐藏密钥]")
	out = urlCredential.ReplaceAllString(out, "${1}[已隐藏凭证]@")
	return out, out != text
}

// readText rejects links and non-regular files, bounds reads, and stays in root.
func readText(root *os.Root, p string, max int) (string, bool, error) {
	info, err := root.Lstat(p)
	if err != nil {
		return "", false, err
	}
	if !info.Mode().IsRegular() {
		return "", false, errors.New("not a regular file")
	}
	f, err := root.Open(p)
	if err != nil {
		return "", false, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return "", false, errors.New("not a regular file")
	}
	b, err := io.ReadAll(io.LimitReader(f, int64(max+1)))
	if err != nil {
		return "", false, err
	}
	truncated := len(b) > max
	if truncated {
		b = b[:max]
		for len(b) > 0 && !utf8.Valid(b) {
			b = b[:len(b)-1]
		}
	}
	if !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0 {
		return "", false, errors.New("binary or non UTF-8")
	}
	return string(b), truncated, nil
}

func loadRules(root *os.Root, dir, name string) ([]rule, error) {
	p := path.Join(dir, name)
	text, truncated, err := readText(root, p, 32<<10)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil || truncated {
		return nil, fmt.Errorf("无法完整读取忽略规则 %s（需为不超过 32KB 的 UTF-8 普通文件），扫描已停止", p)
	}
	out := []rule{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		negative := strings.HasPrefix(line, "!")
		if negative {
			line = strings.TrimPrefix(line, "!")
		}
		if line != "" {
			out = append(out, rule{base: dir, matcher: ignore.CompileIgnoreLines(line), negative: negative})
		}
	}
	return out, nil
}

func ignored(p string, isDir bool, rules []rule) bool {
	matched := false
	for _, r := range rules {
		rel := p
		if r.base != "." && r.base != "" {
			if !strings.HasPrefix(p, r.base+"/") {
				continue
			}
			rel = strings.TrimPrefix(p, r.base+"/")
		}
		if isDir {
			rel += "/"
		}
		if r.matcher.MatchesPath(rel) {
			matched = !r.negative
		}
	}
	return matched
}

func Scan(ctx context.Context, directory string, progress func(int)) (contract.ProjectScan, error) {
	out := contract.ProjectScan{Languages: []contract.ProjectLanguage{}, Frameworks: []contract.ProjectFramework{}, Commands: []contract.ProjectCommand{}, Paths: []string{}, Files: []contract.ProjectEvidence{}, Notes: []string{}}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return out, errors.New("无法打开项目目录，请检查路径与访问权限")
	}
	defer root.Close()
	counts := map[string]int{}
	candidates := []candidate{}
	visited := 0
	custom, err := loadRules(root, ".", ".skillhubignore")
	if err != nil {
		return out, err
	}
	var walk func(string, []rule, int) error
	walk = func(dir string, inherited []rule, depth int) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if depth > 16 {
			out.Limited = true
			return nil
		}
		f, err := root.Open(dir)
		if err != nil {
			out.Skipped++
			out.Limited = true
			return nil
		}
		defer f.Close()
		localRules, err := loadRules(root, dir, ".gitignore")
		if err != nil {
			return err
		}
		patterns := append(append([]rule{}, inherited...), localRules...)
		for {
			entries, err := f.ReadDir(128)
			if err != nil && !errors.Is(err, io.EOF) {
				out.Skipped++
				out.Limited = true
				return nil
			}
			for _, entry := range entries {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				visited++
				if visited > MaxEntries {
					out.Limited = true
					return errLimit
				}
				p := path.Join(dir, entry.Name())
				name := strings.ToLower(entry.Name())
				if entry.Type()&os.ModeSymlink != 0 || sensitive(name) || (entry.IsDir() && excludedDirs[name]) || ignored(p, entry.IsDir(), patterns) || ignored(p, entry.IsDir(), custom) {
					out.Skipped++
					continue
				}
				info, er := root.Lstat(p)
				if er != nil || info.Mode()&os.ModeSymlink != 0 {
					out.Skipped++
					continue
				}
				if info.IsDir() {
					if er := walk(p, patterns, depth+1); er != nil {
						return er
					}
					continue
				}
				if !info.Mode().IsRegular() {
					out.Skipped++
					continue
				}
				out.FilesVisited++
				if len(out.Paths) < 3000 {
					out.Paths = append(out.Paths, p)
				} else {
					out.Limited = true
				}
				lang, _ := enry.GetLanguageByExtension(entry.Name())
				if lang == "" {
					lang, _ = enry.GetLanguageByFilename(entry.Name())
				}
				if lang != "" && (enry.GetLanguageType(lang) == enry.Programming || enry.GetLanguageType(lang) == enry.Markup) {
					counts[lang]++
				}
				kind, rank := classify(p)
				if kind != "" {
					candidates = append(candidates, candidate{p, kind, rank})
				}
			}
			if progress != nil {
				progress(out.FilesVisited)
			}
			if errors.Is(err, io.EOF) {
				return nil
			}
		}
	}
	if err := walk(".", nil, 0); err != nil && !errors.Is(err, errLimit) {
		return out, err
	}
	for lang, count := range counts {
		out.Languages = append(out.Languages, contract.ProjectLanguage{Name: lang, Files: count})
	}
	sort.Slice(out.Languages, func(i, j int) bool {
		if out.Languages[i].Files == out.Languages[j].Files {
			return out.Languages[i].Name < out.Languages[j].Name
		}
		return out.Languages[i].Files > out.Languages[j].Files
	})
	sort.Strings(out.Paths)
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if a.rank != b.rank {
			return a.rank < b.rank
		}
		if strings.Count(a.path, "/") != strings.Count(b.path, "/") {
			return strings.Count(a.path, "/") < strings.Count(b.path, "/")
		}
		return a.path < b.path
	})
	bytesRead := 0
	samples := map[string]int{}
	sourceCount := 0
	for _, c := range candidates {
		if ctx.Err() != nil {
			return out, ctx.Err()
		}
		if len(out.Files) >= MaxEvidence || bytesRead >= MaxContextBytes {
			out.Limited = true
			break
		}
		if c.kind == "代码样本" {
			lang, _ := enry.GetLanguageByExtension(c.path)
			parts := strings.Split(c.path, "/")
			module := parts[0]
			if len(parts) > 2 && (module == "apps" || module == "packages" || module == "services") {
				module = parts[0] + "/" + parts[1]
			}
			if sourceCount >= 18 || samples[module+":"+lang] >= 2 {
				continue
			}
			samples[module+":"+lang]++
			sourceCount++
		}
		max := min(MaxSnippetBytes, MaxContextBytes-bytesRead)
		text, truncated, err := readText(root, c.path, max)
		if err != nil {
			out.Skipped++
			continue
		}
		text, redacted := Redact(text)
		if truncated {
			out.Limited = true
		}
		if strings.Contains(text, "-----BEGIN") && strings.Contains(text, "PRIVATE KEY") {
			out.Skipped++
			continue
		}
		bytesRead += len(text)
		out.Files = append(out.Files, contract.ProjectEvidence{Path: c.path, Kind: c.kind, Content: text, Truncated: truncated, Redacted: redacted})
		analyze(&out, c.path, text)
	}
	out.Notes = append(out.Notes, "扫描仅读取文件，不执行项目命令；跳过依赖、构建目录、环境文件、密钥及符号链接。遵循各级 .gitignore 与根目录 .skillhubignore。", "语言统计基于文件名和扩展名；框架与命令来自清单/配置，代码只抽取有限样本，不代表完整语义分析。")
	if out.Limited {
		out.Notes = append(out.Notes, "扫描或参考内容已达到数量、深度或大小限制；结果为部分上下文，可缩小项目目录后重新扫描。")
	}
	if len(candidates) > len(out.Files) {
		out.Notes = append(out.Notes, "参考文件按现有规范、依赖清单、工程配置、文档与代码样本排序抽取。")
	}
	return out, nil
}
