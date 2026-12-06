// Package startup manages only marked SkillHub sections in global instruction files.
package startup

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"skillhub/contract"
	"skillhub/internal/identity"
)

const markerPrefix = "<!-- skillhub:autoload:"
const maxReadBytes = 1 << 20

type Change struct {
	Path, Key, Hash    string
	before, after      []byte
	oldBlock, newBlock string
	existed            bool
	mode               fs.FileMode
}

func Key(in contract.Installation) string {
	hash := sha256.Sum256([]byte(in.ChannelID + "\x00" + in.SkillID + "\x00" + in.Path))
	return hex.EncodeToString(hash[:12])
}
func hash(data string) string { sum := sha256.Sum256([]byte(data)); return hex.EncodeToString(sum[:]) }

func Text(name, mainFile, content string) (string, error) {
	if strings.Contains(content, markerPrefix) {
		return "", errors.New("SKILL.md 包含保留的 SkillHub 启动规则标记")
	}
	return fmt.Sprintf("## SkillHub 全局技能：%s\n\n本节在每次新会话开始时加载。处理任务前阅读并遵循以下技能说明；与其他指令冲突时遵循宿主工具的指令优先级。\n\n技能资源目录：%q（附带文件按需读取）。\n\n%s\n", name, filepath.Dir(mainFile), strings.TrimSpace(content)), nil
}
func Budget(channelID string) int {
	if channelID == "codex" {
		return 24 << 10
	} // Reserve room below Codex's default 32 KiB instruction budget.
	return 64 << 10
}
func markers(key string) (string, string) {
	return markerPrefix + key + ":begin -->", markerPrefix + key + ":end -->"
}
func segment(data, key string) (string, error) {
	begin, end := markers(key)
	b, e := strings.Count(data, begin), strings.Count(data, end)
	if b == 0 && e == 0 {
		return "", nil
	}
	if b != 1 || e != 1 {
		return "", errors.New("启动规则标记重复或不完整，请先修复，未覆盖原文件")
	}
	start, finish := strings.Index(data, begin), strings.Index(data, end)
	if finish < start {
		return "", errors.New("启动规则标记顺序无效")
	}
	return data[start : finish+len(end)], nil
}
func read(filename string) ([]byte, bool, fs.FileMode, error) {
	if !filepath.IsAbs(filename) {
		return nil, false, 0, errors.New("启动规则必须是绝对文件路径")
	}
	root, err := os.OpenRoot(filepath.Dir(filename))
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, 0600, nil
	}
	if err != nil {
		return nil, false, 0, err
	}
	defer root.Close()
	name := filepath.Base(filename)
	info, err := root.Lstat(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, 0600, nil
	}
	if err != nil {
		return nil, false, 0, err
	}
	if !info.Mode().IsRegular() {
		return nil, false, 0, errors.New("启动规则文件不是普通文件；不会修改符号链接或目录")
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, false, 0, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxReadBytes+1))
	if len(data) > maxReadBytes {
		return nil, false, 0, errors.New("现有启动规则文件过大，未修改")
	}
	return data, true, info.Mode().Perm(), err
}

// Prepare validates a change without writing either the Skill or global instructions.
func Prepare(filename, key, text, expectedHash string, budget int) (*Change, error) {
	before, existed, mode, err := read(filename)
	if err != nil {
		return nil, err
	}
	old, err := segment(string(before), key)
	if err != nil {
		return nil, err
	}
	begin, end := markers(key)
	block := ""
	if text != "" {
		block = begin + "\n" + text + "\n" + end
	}
	// A prior process may have committed this exact new block before recording
	// its hash. Recognize that replay without accepting unrelated user edits.
	if expectedHash != "" && (old == "" || hash(old) != expectedHash) && (old == "" || old != block) {
		return nil, errors.New("全局技能启动规则已被修改或删除，请先核对；不会覆盖用户修改")
	}
	if old != "" && expectedHash == "" && old != block {
		return nil, errors.New("存在未记录的同名启动规则，请先核对")
	}
	after := string(before)
	if old != "" {
		after = strings.Replace(after, old, block, 1)
	} else if block != "" {
		if after != "" && !strings.HasSuffix(after, "\n") {
			after += "\n"
		}
		after += block + "\n"
	}
	if budget > 0 && len(after) > budget {
		return nil, fmt.Errorf("启动规则总量超过 %d KiB，无法保证完整加载，请精简全局技能；未修改原文件", budget>>10)
	}
	if existed && mode&0200 == 0 && string(before) != after {
		return nil, errors.New("启动规则文件只读，未修改")
	}
	return &Change{Path: filename, Key: key, Hash: hash(block), before: before, after: []byte(after), oldBlock: old, newBlock: block, existed: existed, mode: mode}, nil
}

func (c *Change) Apply() error {
	current, exists, _, err := read(c.Path)
	if err != nil {
		return err
	}
	if exists != c.existed || !bytes.Equal(current, c.before) {
		return errors.New("启动规则在确认后发生变化，请重试")
	}
	if bytes.Equal(c.before, c.after) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(c.Path), 0700); err != nil {
		return err
	}
	root, err := os.OpenRoot(filepath.Dir(c.Path))
	if err != nil {
		return err
	}
	defer root.Close()
	if c.existed {
		if err := root.MkdirAll(".skillhub-startup-backups", 0700); err != nil {
			return err
		}
		if err := root.WriteFile(filepath.Join(".skillhub-startup-backups", identity.New()+".bak"), c.before, 0600); err != nil {
			return err
		}
	}
	stage := ".skillhub-startup-" + identity.New()
	defer root.Remove(stage)
	file, err := root.OpenFile(stage, os.O_WRONLY|os.O_CREATE|os.O_EXCL, c.mode)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(c.after)
	syncErr, closeErr := file.Sync(), file.Close()
	for _, err := range []error{writeErr, syncErr, closeErr} {
		if err != nil {
			return err
		}
	}
	// Recheck before rename so edits made during staging do not get overwritten.
	current, exists, _, err = read(c.Path)
	if err != nil {
		return err
	}
	if exists != c.existed || !bytes.Equal(current, c.before) {
		return errors.New("启动规则在写入期间发生变化，请重试")
	}
	return root.Rename(stage, filepath.Base(c.Path))
}

// Rollback restores just this managed section, preserving unrelated later edits.
func (c *Change) Rollback() error {
	current, _, _, err := read(c.Path)
	if err != nil {
		return err
	}
	block, err := segment(string(current), c.Key)
	if err != nil {
		return err
	}
	if block != c.newBlock {
		return errors.New("启动规则已变化，不能安全回滚")
	}
	expected := ""
	if block != "" {
		expected = hash(block)
	}
	change, err := Prepare(c.Path, c.Key, "", expected, 0)
	if err != nil {
		return err
	}
	if bytes.Equal(current, c.after) {
		change.after = c.before
	} else if block == "" {
		change.after = append(append([]byte(nil), current...), []byte(c.oldBlock)...)
	} else {
		change.after = []byte(strings.Replace(string(current), block, c.oldBlock, 1))
	}
	return change.Apply()
}

func Verify(filename, key, expectedHash string) error {
	data, _, _, err := read(filename)
	if err != nil {
		return err
	}
	block, err := segment(string(data), key)
	if err != nil {
		return err
	}
	if block == "" || hash(block) != expectedHash {
		return errors.New("启动规则缺失或已修改")
	}
	return nil
}

func ExistingHash(filename, key string) (string, error) {
	data, _, _, err := read(filename)
	if err != nil {
		return "", err
	}
	block, err := segment(string(data), key)
	if err != nil || block == "" {
		return "", err
	}
	return hash(block), nil
}
