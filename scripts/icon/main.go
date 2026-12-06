// Command icon prepares the user-provided SVG mark for Wails native packaging.
package main

import (
	"bytes"
	"image/png"
	"log"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	assets := filepath.Join("apps", "desktop", "frontend", "src", "assets")
	pngPath := filepath.Join(assets, "app-icon.png")
	// A checked-in PNG also supports builds on hosts without an SVG renderer.
	if renderer, err := exec.LookPath("rsvg-convert"); err == nil {
		cmd := exec.Command(renderer, "-w", "1024", "-h", "1024", filepath.Join(assets, "app-icon.svg"), "-o", pngPath)
		if output, err := cmd.CombinedOutput(); err != nil {
			log.Fatalf("render app icon: %v: %s", err, output)
		}
	}
	data, err := os.ReadFile(pngPath)
	if err != nil {
		log.Fatal(err)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width != 1024 || cfg.Height != 1024 {
		log.Fatal("app-icon.png must be a valid 1024×1024 PNG")
	}
	output := filepath.Join("apps", "desktop", "build", "appicon.png")
	if err = os.MkdirAll(filepath.Dir(output), 0755); err != nil {
		log.Fatal(err)
	}
	if err = os.WriteFile(output, data, 0644); err != nil {
		log.Fatal(err)
	}
}
