// Command package-server builds standalone backend source and Linux BaoTa packages.
package main

import (
	"archive/zip"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const version = "0.1.0"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(root, "apps/server/main.go")); err != nil {
		return fmt.Errorf("run from the SkillHub repository root: %w", err)
	}
	stage, err := os.MkdirTemp("", "skillhub-server-package-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	out := filepath.Join(root, "artifacts")
	if err := os.MkdirAll(out, 0755); err != nil {
		return err
	}
	source := filepath.Join(stage, "skillhub-server-source")
	codeOnly := func(path string) bool { return strings.HasSuffix(path, ".go") || strings.HasSuffix(path, ".sql") }
	for _, dir := range []string{"apps/server", "contract", "internal/bundle", "internal/demo", "internal/identity", "internal/sqlite"} {
		if err := copyTree(filepath.Join(root, dir), filepath.Join(source, dir), codeOnly); err != nil {
			return err
		}
	}
	for _, name := range []string{"go.mod", "go.sum", "docs/api.md", "apps/server/manifest/docker/Dockerfile"} {
		if err := copyFile(filepath.Join(root, name), filepath.Join(source, name), 0644); err != nil {
			return err
		}
	}
	templates := filepath.Join(root, "apps/server/manifest/baota")
	if err := copyTree(templates, filepath.Join(source, "apps/server/manifest/baota"), nil); err != nil {
		return err
	}
	if err := write(filepath.Join(source, "README.md"), sourceReadme, 0644); err != nil {
		return err
	}
	if err := write(filepath.Join(source, "Makefile"), sourceMakefile, 0644); err != nil {
		return err
	}
	// Tidy only the isolated module; desktop dependencies and repository files stay untouched.
	for _, args := range [][]string{{"mod", "tidy"}, {"test", "./..."}, {"vet", "./..."}} {
		if err := command(source, nil, "go", args...); err != nil {
			return err
		}
	}
	var artifacts []string
	for _, arch := range []string{"amd64", "arm64"} {
		name := "skillhub-server-linux-" + arch
		pkg := filepath.Join(stage, name)
		if err := copyTree(templates, pkg, nil); err != nil {
			return err
		}
		for _, dir := range []string{"bin", "data", "logs", "run"} {
			if err := os.MkdirAll(filepath.Join(pkg, dir), 0755); err != nil {
				return err
			}
		}
		for name, value := range map[string]string{"ARCH": arch + "\n", "VERSION": version + "\n"} {
			if err := write(filepath.Join(pkg, name), value, 0644); err != nil {
				return err
			}
		}
		if err := copyFile(filepath.Join(root, "docs/api.md"), filepath.Join(pkg, "docs/api.md"), 0644); err != nil {
			return err
		}
		if err := command(source, map[string]string{"CGO_ENABLED": "0", "GOOS": "linux", "GOARCH": arch, "GOAMD64": "v1"}, "go", "build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w", "-o", filepath.Join(pkg, "bin/skillhub-server"), "./apps/server"); err != nil {
			return err
		}
		if err := checksums(pkg, "SHA256SUMS", nil); err != nil {
			return err
		}
		if err := zipTree(pkg, filepath.Join(out, name+".zip")); err != nil {
			return err
		}
		artifacts = append(artifacts, name+".zip")
	}
	if err := checksums(source, "SHA256SUMS", nil); err != nil {
		return err
	}
	if err := zipTree(source, filepath.Join(out, "skillhub-server-source.zip")); err != nil {
		return err
	}
	artifacts = append(artifacts, "skillhub-server-source.zip")
	if err := checksums(out, "skillhub-server-SHA256SUMS.txt", artifacts); err != nil {
		return err
	}
	fmt.Println("Backend packages ready in", out)
	return nil
}

func command(dir string, overrides map[string]string, name string, args ...string) error {
	fmt.Println(name, strings.Join(args, " "))
	cmd := exec.Command(name, args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, os.Stdout, os.Stderr
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if _, replaced := overrides[key]; !replaced {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	for key, value := range overrides {
		cmd.Env = append(cmd.Env, key+"="+value)
	}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %v: %w", name, args, err)
	}
	return nil
}

func write(path, content string, mode fs.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), mode)
}

func copyFile(from, to string, mode fs.FileMode) error {
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return write(to, string(data), mode)
}

func copyTree(from, to string, include func(string) bool) error {
	return filepath.WalkDir(from, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to package symlink: %s", path)
		}
		if include != nil && !include(path) {
			return nil
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		mode := fs.FileMode(0644)
		if strings.HasSuffix(path, ".sh") {
			mode = 0755
		} else if strings.HasSuffix(path, ".env.example") {
			mode = 0600
		}
		return copyFile(path, filepath.Join(to, rel), mode)
	})
}

func checksums(root, filename string, names []string) error {
	if names == nil {
		if err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			rel, err := filepath.Rel(root, path)
			if err == nil && rel != filename {
				names = append(names, rel)
			}
			return err
		}); err != nil {
			return err
		}
	}
	var sums strings.Builder
	for _, name := range names {
		file, err := os.Open(filepath.Join(root, name))
		if err != nil {
			return err
		}
		hash := sha256.New()
		_, err = io.Copy(hash, file)
		closeErr := file.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
		fmt.Fprintf(&sums, "%x  %s\n", hash.Sum(nil), filepath.ToSlash(name))
	}
	return write(filepath.Join(root, filename), sums.String(), 0644)
}

func zipTree(root, destination string) error {
	file, err := os.Create(destination + ".tmp")
	if err != nil {
		return err
	}
	defer os.Remove(destination + ".tmp")
	archive := zip.NewWriter(file)
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(filepath.Dir(root), path)
		if err != nil {
			return err
		}
		header.Name = filepath.ToSlash(rel)
		if entry.IsDir() {
			header.Name += "/"
		} else {
			header.Method = zip.Deflate
		}
		writer, err := archive.CreateHeader(header)
		if err != nil || entry.IsDir() {
			return err
		}
		input, err := os.Open(path)
		if err != nil {
			return err
		}
		_, err = io.Copy(writer, input)
		closeErr := input.Close()
		if err != nil {
			return err
		}
		return closeErr
	})
	zipErr := archive.Close()
	closeErr := file.Close()
	for _, failure := range []error{err, zipErr, closeErr} {
		if failure != nil {
			return failure
		}
	}
	return os.Rename(destination+".tmp", destination)
}

const sourceReadme = `# SkillHub 独立后端源码

仅含 GoFrame API 服务及必需的共享包，无桌面端和 Node 依赖。
需要 Go 1.26 或更高兼容版本。依赖版本已由 go.mod/go.sum 锁定。

验证：make check
本机启动：make run（通过环境变量传入管理员邮箱、密码和数据目录）
Linux x86_64 编译：make linux-amd64
Linux ARM64 编译：make linux-arm64

编译结果位于 bin/；数据库迁移和 SQLite 引擎均编入可执行文件。
启动前设置 SKILLHUB_SERVER_DATA 为独立持久化目录；不要使用源码目录存生产数据。
管理员初始化变量为 SKILLHUB_ADMIN_EMAIL / SKILLHUB_ADMIN_PASSWORD。
二进制不会自动读取 .env；请用进程管理器传入环境变量，或采用宝塔模板脚本。

宝塔部署及 OSS、HTTPS、WebSocket、备份说明：apps/server/manifest/baota/README.md。
将对应二进制和模板放入同一部署目录，并写入 ARCH（amd64/arm64）与 VERSION 文件。
现成的 Linux 发行 ZIP 已包含这些文件；直接部署建议使用预编译包。
接口文档：docs/api.md。
`

const sourceMakefile = `.PHONY: check run linux-amd64 linux-arm64
check:
	go vet ./...
	go test ./...
run:
	go run ./apps/server
linux-amd64:
	mkdir -p bin
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 go build -trimpath -buildvcs=false -ldflags="-s -w" -o bin/skillhub-server-linux-amd64 ./apps/server
linux-arm64:
	mkdir -p bin
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -buildvcs=false -ldflags="-s -w" -o bin/skillhub-server-linux-arm64 ./apps/server
`
