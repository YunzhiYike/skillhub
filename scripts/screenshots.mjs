// Capture real UI screens from an explicitly isolated demo workspace.
import { createRequire } from "node:module";
import { mkdir } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

const require = createRequire(new URL("../apps/desktop/frontend/package.json", import.meta.url));
const { chromium } = require("@playwright/test");
const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const base = "http://127.0.0.1:5173";
const output = path.join(root, "docs/images");
await mkdir(output, { recursive: true });

async function local(method, ...args) {
  const response = await fetch(`${base}/local/${method}`, { method: "POST", headers: { "Content-Type": "application/json", "X-SkillHub-Preview": "1" }, body: JSON.stringify(args) });
  const result = await response.json();
  if (!response.ok) throw new Error(result.error || `${method}: ${response.status}`);
  return result.data;
}

const state = await local("Snapshot");
const demo = path.join(root, ".data/readme-showcase");
if (path.resolve(state.dataDir) !== demo || state.user || state.skills.length !== 6 || state.projects.length !== 6 || state.skills.some((s) => s.source !== "starter") || state.projects.some((p) => !p.path.startsWith(path.join(demo, "examples/projects") + path.sep))) {
  throw new Error("Screenshots require a signed-out .data/readme-showcase workspace initialized with -examples.");
}
await local("SaveSettings", { ...state.settings, theme: "system", autoSync: false, deviceName: "SkillHub 演示设备" });
// Demo config paths are for display only; no global installation is performed.
for (const c of state.channels) {
  if (!["codex", "cursor", "claude", "devin"].includes(c.id)) continue;
  const home = "/Users/demo";
  const defaults = {
    codex: [".agents/skills", ".codex/AGENTS.md"],
    cursor: [".cursor/skills", ""],
    claude: [".claude/skills", ".claude/CLAUDE.md"],
    devin: [".config/devin/skills", ".config/devin/AGENTS.md"],
  }[c.id];
  await local("ConfigureChannel", { ...c, path: path.posix.join(home, defaults[0]), startupFile: defaults[1] ? path.posix.join(home, defaults[1]) : "" });
}
if (state.installations.length === 0) {
  const task = await local("Apply", { skillIds: state.skills.slice(0, 2).map((s) => s.id), projectIds: state.projects.slice(0, 2).map((p) => p.id), channelIds: ["codex", "cursor"], scope: "project", overwrite: false });
  for (let attempt = 0; attempt < 40; attempt++) {
    const snapshot = await local("Snapshot");
    const job = snapshot.tasks.find((j) => j.id === task.id);
    if (job?.status === "completed") break;
    if (["failed", "partial", "cancelled"].includes(job?.status)) throw new Error(`Demo installation failed: ${job.error}`);
    if (attempt === 39) throw new Error("Demo installation timed out");
    await new Promise((resolve) => setTimeout(resolve, 250));
  }
}

const browser = await chromium.launch(process.env.SKILLHUB_CHROME ? { executablePath: process.env.SKILLHUB_CHROME } : { channel: "chrome" });
try {
  const context = await browser.newContext({ viewport: { width: 1586, height: 992 }, deviceScaleFactor: 1, colorScheme: "light" });
  const page = await context.newPage();
  await page.goto(base);
  await page.getByRole("heading", { name: "工作台", exact: true }).waitFor();
  await page.evaluate(() => document.fonts.ready);
  const nav = page.locator(".sidebar");
  async function capture(filename) {
    await page.locator("main").evaluate((element) => element.scrollTo(0, 0));
    await page.screenshot({ path: path.join(output, filename), animations: "disabled" });
    console.log(filename);
  }
  await capture("dashboard-light.png");
  await page.emulateMedia({ colorScheme: "dark" });
  await page.locator('html[data-theme="dark"]').waitFor();
  await capture("dashboard-dark.png");
  await page.emulateMedia({ colorScheme: "light" });
  await page.locator('html[data-theme="light"]').waitFor();
  await nav.getByRole("button", { name: "我的 Skills", exact: true }).click();
  await page.getByRole("heading", { name: "我的 Skills", exact: true }).waitFor();
  await capture("skills.png");
  await nav.getByRole("button", { name: "渠道管理", exact: true }).click();
  await page.getByRole("heading", { name: "渠道管理", exact: true }).waitFor();
  await page.emulateMedia({ colorScheme: "dark" });
  await page.locator('html[data-theme="dark"]').waitFor();
  await capture("channels-dark.png");
  await page.emulateMedia({ colorScheme: "light" });
  await page.locator('html[data-theme="light"]').waitFor();
  await nav.getByRole("button", { name: "技能广场", exact: true }).click();
  await page.locator(".market-card").first().waitFor();
  await capture("marketplace.png");
  await nav.getByRole("button", { name: "工作台", exact: true }).click();
  await page.getByRole("button", { name: "应用到项目 将 Skill 配置并应用到项目" }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByLabel(/code-review/).check();
  await dialog.getByLabel(/web-console/).check();
  await dialog.getByLabel("Claude", { exact: true }).uncheck();
  await capture("apply-skills.png");
  await dialog.getByRole("button", { name: "取消", exact: true }).click();
  await nav.getByRole("button", { name: "我的 Skills", exact: true }).click();
  await page.locator('.skill-detail').getByRole("button", { name: "编辑", exact: true }).click();
  await page.locator(".monaco-editor").waitFor();
  await capture("editor.png");
} finally { await browser.close(); }
