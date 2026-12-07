import { test, expect, type Page } from "@playwright/test";
import {
  newSkill,
  type ProjectScan,
  type Snapshot,
  type Task,
} from "../src/lib/types";

const generated =
  "---\nname: project-engineering-rules\ndescription: 项目工程规范\n---\n\n# 项目工程规范\n\n## 技术栈\n\nVue 3 + TypeScript（apps/web/package.json）。\n\n## 模块边界\n\n服务端与前端分别维护，遵循 AGENTS.md。\n\n## 验证\n\n前端使用 npm run test；命令未在本次扫描中执行。\n";
const task = (id: string, kind: string, status = "completed"): Task => ({
  id,
  kind,
  status,
  title: "项目规范",
  progress: 100,
  items: [],
  error: "",
  createdAt: "",
  updatedAt: "",
});

test.beforeEach(async ({ page }) => {
  const project = {
    id: "project-fixture",
    name: "多语言工作区",
    path: "C:/isolated/project-fixture",
    channels: ["codex"],
    updatedAt: "",
  };
  const scan: ProjectScan = {
    id: "scan-fixture",
    projectId: project.id,
    projectName: project.name,
    createdAt: "2026-12-07T01:00:00Z",
    filesVisited: 240,
    skipped: 16,
    limited: false,
    languages: [
      { name: "TypeScript", files: 170 },
      { name: "Go", files: 70 },
    ],
    frameworks: [
      { name: "Vue", evidence: "apps/web/package.json → vue ^3.5.0" },
      { name: "GoFrame", evidence: "go.mod → github.com/gogf/gf/v2 v2.10.6" },
    ],
    commands: [
      {
        directory: "apps/web",
        command: "npm run test  # vitest run",
        evidence: "apps/web/package.json",
      },
    ],
    paths: [
      "AGENTS.md",
      "go.mod",
      "apps/web/package.json",
      "apps/web/src/main.ts",
    ],
    files: [
      {
        path: "AGENTS.md",
        kind: "规范",
        content: "遵循已有接口边界，不相互引用内部实现。",
        truncated: false,
        redacted: false,
      },
      {
        path: "go.mod",
        kind: "依赖清单",
        content: "module fixture\nrequire github.com/gogf/gf/v2 v2.10.6",
        truncated: false,
        redacted: false,
      },
      {
        path: "apps/web/package.json",
        kind: "依赖清单",
        content: '{"dependencies":{"vue":"^3.5.0"}}',
        truncated: false,
        redacted: false,
      },
      {
        path: "apps/web/src/main.ts",
        kind: "代码样本",
        content: "import {createApp} from 'vue'",
        truncated: true,
        redacted: true,
      },
    ],
    notes: [
      "只读扫描，跳过环境文件与密钥。",
      "语言基于扩展名识别，代码仅抽取样本。",
    ],
  };
  const snapshot: Snapshot = {
    projects: [project],
    skills: [],
    channels: [],
    categories: [],
    installations: [],
    tasks: [],
    notifications: [],
    publications: [],
    settings: {
      theme: "system",
      autoSync: false,
      cloudUrl: "http://127.0.0.1:8080",
      deviceName: "test",
    },
    user: null,
    dataDir: "isolated",
    cloudConnected: false,
    lastSync: "",
  };
  let paths: string[] = [];
  await page.route("**/local/**", async (route) => {
    const method = new URL(route.request().url()).pathname.split("/").at(-1);
    const args = route.request().postDataJSON();
    let data: unknown = [];
    if (method === "Snapshot") data = snapshot;
    if (method === "AIConfigs")
      data = [
        {
          provider: "openai",
          name: "GPT / OpenAI",
          model: "test-model",
          baseUrl: "http://localhost:8080/v1",
          hasKey: true,
        },
      ];
    if (method === "ScanProject") {
      snapshot.tasks = [task("scan-fixture", "project-scan")];
      data = task("scan-fixture", "project-scan");
    }
    if (method === "ProjectScanState")
      data = { task: task("scan-fixture", "project-scan"), scan };
    if (method === "GenerateProjectRules") {
      paths = args[0].paths;
      data = task("rules-fixture", "ai-project-rules");
      snapshot.tasks.push(task("rules-fixture", "ai-project-rules"));
    }
    if (method === "ProjectRulesState")
      data = {
        task: task("rules-fixture", "ai-project-rules"),
        result: {
          taskId: "rules-fixture",
          projectId: project.id,
          projectName: project.name,
          scanId: scan.id,
          provider: "openai",
          model: "test-model",
          content: generated,
          sources: paths,
          retrievalBytes: 2048,
          modelRounds: 2,
          promptTokens: 1200,
          completionTokens: 200,
          toolTrace: [
            {
              tool: "read_project_file",
              arguments: '{"path":"AGENTS.md","startLine":1,"lineCount":20}',
              bytes: 2048,
              error: false,
            },
          ],
        },
      };
    if (method === "SaveProjectRules") {
      const skill = {
        ...newSkill(),
        id: "saved-project-rules",
        name: args[1],
        description: "项目规范",
        hash: "generated",
        files: [{ path: "SKILL.md", content: args[2] }],
      };
      snapshot.skills = [skill];
      data = skill;
    }
    await route.fulfill({ json: { data } });
  });
  await page.goto("/");
  await page
    .locator(".sidebar")
    .getByRole("button", { name: "项目管理", exact: true })
    .click();
  await page.getByRole("button", { name: "生成规范", exact: true }).click();
});

async function scan(page: Page) {
  await page.getByRole("button", { name: "开始扫描项目", exact: true }).click();
  await expect(page.locator(".project-scan-summary")).toContainText("240");
  await expect(page.locator(".project-stack")).toContainText("Vue");
}

test("scan evidence search, review selection, generate and save editable Skill", async ({
  page,
}) => {
  let generations = 0;
  page.on("request", (r) => {
    if (r.url().endsWith("/local/GenerateProjectRules")) generations++;
  });
  await scan(page);
  expect(generations).toBe(0);
  await expect(
    page.getByRole("checkbox", { name: "参考 AGENTS.md", exact: true }),
  ).toBeChecked();
  await page.getByLabel("搜索参考文件").fill("package.json");
  await expect(page.locator(".project-evidence")).toHaveCount(1);
  await page.getByLabel("搜索参考文件").fill("");
  await page
    .getByRole("checkbox", { name: "参考 apps/web/src/main.ts", exact: true })
    .uncheck();
  await page
    .getByRole("checkbox", { name: "参考 go.mod", exact: true })
    .uncheck();
  await page.getByLabel("补充要求（可选）").fill("着重说明前后端边界");
  const outgoing = page.waitForRequest((r) =>
    r.url().endsWith("/local/GenerateProjectRules"),
  );
  await page.getByRole("button", { name: "生成项目规范", exact: true }).click();
  expect((await outgoing).postDataJSON()[0]).toMatchObject({
    scanId: "scan-fixture",
    provider: "openai",
    paths: ["AGENTS.md", "apps/web/package.json"],
    instruction: "着重说明前后端边界",
  });
  await expect(page.locator(".project-rules-result")).toContainText(
    "Vue 3 + TypeScript",
  );
  await page.emulateMedia({ colorScheme: "dark" });
  await page.screenshot({
    path: "../../../artifacts/ui/project-rules-dark.png",
  });
  await page
    .getByRole("button", { name: "编辑 Markdown", exact: true })
    .click();
  await page
    .getByLabel("项目规范 Markdown")
    .fill(generated + "\n## 补充规范\n人工审阅通过后再应用。\n");
  await page.getByLabel("Skill 名称", { exact: true }).fill("项目规范测试");
  const save = page.waitForRequest((r) =>
    r.url().endsWith("/local/SaveProjectRules"),
  );
  await page
    .getByRole("button", { name: "保存为 Skill 并编辑", exact: true })
    .click();
  expect((await save).postDataJSON()[2]).toContain("补充规范");
  await expect(page.locator(".editor-heading")).toContainText("项目规范测试");
  await expect(page.locator(".editor-preview")).toContainText(
    "人工审阅通过后再应用",
  );
});

test("project scan and generated result can be reopened after page reload", async ({
  page,
}) => {
  await scan(page);
  await page.getByRole("button", { name: "清空", exact: true }).click();
  await expect(
    page.getByRole("button", { name: "生成项目规范", exact: true }),
  ).toBeDisabled();
  await page.getByRole("button", { name: "全选", exact: true }).click();
  await page.getByRole("button", { name: "生成项目规范", exact: true }).click();
  await expect(page.locator(".project-rules-result")).toContainText("工程规范");
  await page.reload();
  await page
    .locator(".sidebar")
    .getByRole("button", { name: "项目管理", exact: true })
    .click();
  await page.getByRole("button", { name: "项目规范", exact: true }).click();
  await expect(page.locator(".project-scan-summary")).toContainText("240");
  await expect(page.locator(".project-rules-result")).toContainText(
    "Vue 3 + TypeScript",
  );
  await page.setViewportSize({ width: 1120, height: 800 });
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBeTruthy();
});
