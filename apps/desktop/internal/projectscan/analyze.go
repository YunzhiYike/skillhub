package projectscan

import (
	"encoding/json"
	"path"
	"regexp"
	"sort"
	"strings"

	"skillhub/contract"
)

var dependencyFrameworks = map[string]string{
	"react": "React", "vue": "Vue", "svelte": "Svelte", "@angular/core": "Angular", "next": "Next.js", "nuxt": "Nuxt", "astro": "Astro",
	"vite": "Vite", "webpack": "Webpack", "typescript": "TypeScript", "tailwindcss": "Tailwind CSS", "electron": "Electron",
	"express": "Express", "fastify": "Fastify", "@nestjs/core": "NestJS", "vitest": "Vitest", "@playwright/test": "Playwright", "jest": "Jest",
	"laravel/framework": "Laravel", "symfony/framework-bundle": "Symfony", "topthink/framework": "ThinkPHP", "phpunit/phpunit": "PHPUnit",
}

func addFramework(out *contract.ProjectScan, name, evidence string) {
	for _, f := range out.Frameworks {
		if f.Name == name && f.Evidence == evidence {
			return
		}
	}
	out.Frameworks = append(out.Frameworks, contract.ProjectFramework{Name: name, Evidence: evidence})
}

func addCommand(out *contract.ProjectScan, p, command string) {
	if len(out.Commands) >= 60 || strings.Contains(command, "已隐藏") {
		return
	}
	out.Commands = append(out.Commands, contract.ProjectCommand{Directory: path.Dir(p), Command: command, Evidence: p})
}

var makeTarget = regexp.MustCompile(`(?m)^([A-Za-z0-9][A-Za-z0-9_.-]*):(?:[^=]|$)`)
var dependencyLine = regexp.MustCompile(`(?m)(github\.com/[A-Za-z0-9_./-]+|gorm\.io/gorm)\s+(v[^\s]+)`)

func analyze(out *contract.ProjectScan, p, text string) {
	base := strings.ToLower(path.Base(p))
	if base == "package.json" || base == "composer.json" {
		var manifest struct {
			Dependencies    map[string]string          `json:"dependencies"`
			DevDependencies map[string]string          `json:"devDependencies"`
			Require         map[string]string          `json:"require"`
			RequireDev      map[string]string          `json:"require-dev"`
			Scripts         map[string]json.RawMessage `json:"scripts"`
		}
		if json.Unmarshal([]byte(text), &manifest) == nil {
			for _, deps := range []map[string]string{manifest.Dependencies, manifest.DevDependencies, manifest.Require, manifest.RequireDev} {
				keys := []string{}
				for dep := range deps {
					keys = append(keys, dep)
				}
				sort.Strings(keys)
				for _, dep := range keys {
					if framework := dependencyFrameworks[dep]; framework != "" {
						addFramework(out, framework, p+" → "+dep+" "+deps[dep])
					}
				}
			}
			keys := []string{}
			for script := range manifest.Scripts {
				keys = append(keys, script)
			}
			sort.Strings(keys)
			manager := "npm run "
			if base == "composer.json" {
				manager = "composer run-script "
			}
			for _, script := range keys {
				var command string
				if json.Unmarshal(manifest.Scripts[script], &command) == nil {
					addCommand(out, p, manager+script+"  # "+command)
				}
			}
		}
	}
	if base == "go.mod" {
		for _, match := range dependencyLine.FindAllStringSubmatch(text, -1) {
			dep := match[1]
			framework := ""
			switch {
			case strings.HasPrefix(dep, "github.com/gogf/gf/"):
				framework = "GoFrame"
			case strings.HasPrefix(dep, "github.com/wailsapp/wails/"):
				framework = "Wails"
			case dep == "github.com/gin-gonic/gin":
				framework = "Gin"
			case strings.HasPrefix(dep, "github.com/labstack/echo/"):
				framework = "Echo"
			case strings.HasPrefix(dep, "github.com/gofiber/fiber/"):
				framework = "Fiber"
			case dep == "gorm.io/gorm":
				framework = "GORM"
			}
			if framework != "" {
				addFramework(out, framework, p+" → "+dep+" "+match[2])
			}
		}
	}
	if base == "makefile" || base == "justfile" {
		command := "make "
		if base == "justfile" {
			command = "just "
		}
		for _, m := range makeTarget.FindAllStringSubmatch(text, -1) {
			addCommand(out, p, command+m[1])
		}
	}
	if base == "pyproject.toml" || base == "requirements.txt" || base == "cargo.toml" || base == "pom.xml" || strings.HasPrefix(base, "build.gradle") || base == "gemfile" || base == "pubspec.yaml" || strings.HasSuffix(base, ".csproj") {
		lower := strings.ToLower(text)
		for _, marker := range []struct{ value, name string }{{"fastapi", "FastAPI"}, {"django", "Django"}, {"flask", "Flask"}, {"pytest", "pytest"}, {"ruff", "Ruff"}, {"spring-boot", "Spring Boot"}, {"quarkus", "Quarkus"}, {"tokio", "Tokio"}, {"actix-web", "Actix Web"}, {"axum", "Axum"}, {"rails", "Rails"}, {"flutter", "Flutter"}, {"microsoft.aspnetcore", "ASP.NET Core"}} {
			if strings.Contains(lower, marker.value) {
				addFramework(out, marker.name, p+" → "+marker.value+"（清单匹配）")
			}
		}
	}
}
