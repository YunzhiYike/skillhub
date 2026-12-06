package main

import (
	"context"
	"embed"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"skillhub/apps/desktop/internal/application"
	"skillhub/apps/desktop/internal/bridge"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	preview := flag.Bool("preview", false, "start loopback development bridge without a window")
	noExamples := flag.Bool("empty", false, "start without example skills and projects")
	examples := flag.Bool("examples", false, "initialize an explicit demo workspace with example skills and projects")
	flag.Parse()
	dir := os.Getenv("SKILLHUB_DESKTOP_DATA")
	if dir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			slog.Error("user data directory", "error", err)
			os.Exit(1)
		}
		dir = filepath.Join(base, "SkillHub")
	}
	if *preview {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		engine, err := application.New(ctx, dir, *examples && !*noExamples, nil)
		if err != nil {
			slog.Error("initialize desktop", "error", err)
			os.Exit(1)
		}
		defer engine.Close()
		if err = bridge.PreviewServer(ctx, &bridge.App{Engine: engine}); err != nil {
			slog.Error("preview", "error", err)
			os.Exit(1)
		}
		return
	}
	app := &bridge.App{}
	err := wails.Run(&options.App{Title: "SkillHub · AI 技能管理平台", Width: 1586, Height: 1000, MinWidth: 1120, MinHeight: 720, DragAndDrop: &options.DragAndDrop{EnableFileDrop: true, DisableWebViewDrop: true}, BackgroundColour: options.NewRGBA(250, 250, 253, 255), AssetServer: &assetserver.Options{Assets: assets}, Mac: &mac.Options{TitleBar: mac.TitleBarDefault()}, OnStartup: func(ctx context.Context) {
		app.Context = ctx
		engine, err := application.New(ctx, dir, *examples && !*noExamples, func(kind string) { runtime.EventsEmit(ctx, "skillhub:changed", kind) })
		if err != nil {
			slog.Error("initialize desktop", "error", err)
			runtime.MessageDialog(ctx, runtime.MessageDialogOptions{Type: runtime.ErrorDialog, Title: "启动失败", Message: err.Error()})
			runtime.Quit(ctx)
			return
		}
		app.Engine = engine
	}, OnShutdown: func(ctx context.Context) {
		if app.Engine != nil {
			if err := app.Engine.Close(); err != nil {
				slog.Error("close desktop", "error", err)
			}
		}
	}, Bind: []any{app}})
	if err != nil {
		slog.Error("desktop", "error", err)
		os.Exit(1)
	}
}
