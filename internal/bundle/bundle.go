// Package bundle validates, hashes and transports Skill directory contents.
package bundle

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"skillhub/contract"
)

const MaxBytes = 32 << 20
const MaxFileBytes = 8 << 20
const MaxFiles = 512

// Marks, joiners and tag characters preserve composed emoji (skin tones, families,
// flags and keycaps). Separators and controls never become valid Skill names.
var namePattern = regexp.MustCompile(`^([\p{L}\p{N}\p{S}]|[#*]\x{FE0F}?\x{20E3})([\p{L}\p{N}\p{M}\p{S}_\x{200D}\x{E0020}-\x{E007F}-]|[#*]\x{FE0F}?\x{20E3})*$`)
var idPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

func ValidPath(p string) bool {
	return p != "" && !strings.ContainsAny(p, "\\:\x00") && fs.ValidPath(p) && p != "." && !strings.HasPrefix(p, "/")
}
func Bytes(f contract.File) ([]byte, error) {
	if f.Encoding == "base64" {
		return base64.StdEncoding.DecodeString(f.Content)
	}
	if f.Encoding != "" {
		return nil, errors.New("不支持的文件编码")
	}
	return []byte(f.Content), nil
}
func file(name string, b []byte) contract.File {
	f := contract.File{Path: name, Content: string(b)}
	if !utf8.Valid(b) {
		f.Content = base64.StdEncoding.EncodeToString(b)
		f.Encoding = "base64"
	}
	return f
}
func Validate(s contract.Skill) error {
	if s.ID != "" && !idPattern.MatchString(s.ID) {
		return errors.New("无效技能标识")
	}
	if !utf8.ValidString(s.Name) || utf8.RuneCountInString(s.Name) > 64 || strings.ContainsAny(s.Name, "<>:\"/\\|?") || !namePattern.MatchString(s.Name) {
		return errors.New("技能名称需为 1–64 个字符，支持中文、字母、数字、emoji、连字符和下划线，不可包含路径分隔符或控制字符")
	}
	if strings.TrimSpace(s.Description) == "" || len(s.Description) > 4000 {
		return errors.New("请填写不超过 4000 字节的技能描述")
	}
	if len(s.Version) > 64 || s.Version == "" {
		return errors.New("请填写有效版本号")
	}
	if len(s.Files) == 0 || len(s.Files) > MaxFiles {
		return errors.New("Skill 需要包含 1–512 个文件")
	}
	seen := map[string]bool{}
	total := 0
	main := false
	for _, f := range s.Files {
		if f.Path == ".skillhub-install.json" {
			return errors.New("文件名 .skillhub-install.json 由 SkillHub 保留")
		}
		if !ValidPath(f.Path) || seen[f.Path] {
			return fmt.Errorf("无效或重复的文件路径：%s", f.Path)
		}
		seen[f.Path] = true
		b, err := Bytes(f)
		if err != nil {
			return err
		}
		total += len(b)
		if len(b) > MaxFileBytes || total > MaxBytes {
			return errors.New("单文件不得超过 8 MB，Skill 总大小不得超过 32 MB")
		}
		if f.Path == "SKILL.md" {
			main = true
			if f.Encoding != "" || strings.TrimSpace(f.Content) == "" {
				return errors.New("SKILL.md 必须是非空文本")
			}
		}
	}
	if !main {
		return errors.New("缺少 SKILL.md")
	}
	return nil
}

// DirectoryName keeps normal names intact and uses a stable suffix when a name
// needs shortening or contains the asterisk in a keycap emoji, for portable paths.
func DirectoryName(name string) string {
	if len(name) <= 212 && !strings.Contains(name, "*") {
		return name
	}
	base := strings.ReplaceAll(name, "*", "-")
	for len(base) > 180 {
		_, size := utf8.DecodeLastRuneInString(base)
		base = base[:len(base)-size]
	}
	hash := sha256.Sum256([]byte(name))
	return base + "-" + hex.EncodeToString(hash[:6])
}
func Hash(s contract.Skill) string {
	files := append([]contract.File(nil), s.Files...)
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	b, _ := json.Marshal(struct {
		Name, Description, Version, Category string
		Tags, Channels                       []string
		Files                                []contract.File
	}{s.Name, s.Description, s.Version, s.Category, s.Tags, s.Channels, files})
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
func ReadDirectory(dir string) ([]contract.File, error) {
	var files []contract.File
	total := 0
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == dir {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("不允许符号链接：%s", p)
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return errors.New("仅支持普通文件")
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		total += int(info.Size())
		if info.Size() > MaxFileBytes || total > MaxBytes || len(files) >= MaxFiles {
			return errors.New("文件数量或大小超出限制")
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		files = append(files, file(filepath.ToSlash(rel), b))
		return nil
	})
	return files, err
}
func ReadZIP(p string) ([]contract.File, error) {
	r, err := zip.OpenReader(p)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	if len(r.File) > MaxFiles*2 {
		return nil, errors.New("压缩包文件过多")
	}
	var files []contract.File
	total := 0
	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if !ValidPath(f.Name) || f.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("不安全的压缩路径：%s", f.Name)
		}
		if f.UncompressedSize64 > MaxFileBytes {
			return nil, errors.New("解压文件过大")
		}
		rd, err := f.Open()
		if err != nil {
			return nil, err
		}
		b, e := io.ReadAll(io.LimitReader(rd, MaxFileBytes+1))
		closeErr := rd.Close()
		if e != nil {
			return nil, e
		}
		if closeErr != nil {
			return nil, closeErr
		}
		total += len(b)
		if len(b) > MaxFileBytes || total > MaxBytes || len(files) >= MaxFiles {
			return nil, errors.New("压缩包超出资源限制")
		}
		files = append(files, file(f.Name, b))
	}
	// Accept a ZIP with one containing directory as well as a flat Skill ZIP.
	root := ""
	hasMain := false
	for _, f := range files {
		if f.Path == "SKILL.md" {
			hasMain = true
		}
		if path.Base(f.Path) == "SKILL.md" {
			root = strings.TrimSuffix(f.Path, "SKILL.md")
		}
	}
	if !hasMain && root != "" {
		for i := range files {
			if !strings.HasPrefix(files[i].Path, root) {
				return nil, errors.New("压缩包必须只包含一个 Skill")
			}
			files[i].Path = strings.TrimPrefix(files[i].Path, root)
		}
	}
	return files, nil
}
func ZIP(s contract.Skill) ([]byte, error) {
	if err := Validate(s); err != nil {
		return nil, err
	}
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for _, f := range s.Files {
		out, err := w.Create(f.Path)
		if err != nil {
			return nil, err
		}
		data, err := Bytes(f)
		if err != nil {
			return nil, err
		}
		if _, err = out.Write(data); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
