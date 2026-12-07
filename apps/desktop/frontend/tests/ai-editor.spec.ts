import { test, expect, type Page } from "@playwright/test";
import {
  newSkill,
  type AIConfig,
  type AIOptimizationRequest,
  type Snapshot,
  type Task,
} from "../src/lib/types";

const source =
  "---\nname: ai-test\n---\n\n# 文档标题\n\n保留前文。\n需要优化的段落。\n保留后文。\n";
const replacement = "优化后的清晰段落。";

test("missing key is explained and configuring inside optimization preserves the draft", async ({
  page,
}) => {
  const config: AIConfig = {
    provider: "openai",
    name: "GPT / OpenAI",
    baseUrl: "http://192.0.2.10:8080/v1",
    model: "custom-model",
    hasKey: false,
  };
  await page.route("**/local/AIConfigs", (route) =>
    route.fulfill({ json: { data: [config] } }),
  );
  await page.route("**/local/SaveAIConfig", async (route) => {
    const input = route.request().postDataJSON()[0];
    if (!input.apiKey) {
      await route.fulfill({
        status: 400,
        json: { error: "当前 API 地址尚未保存 API Key，请填写后再保存" },
      });
      return;
    }
    config.hasKey = true;
    await route.fulfill({ json: { data: null } });
  });
  await openEditor(page);
  await page.locator(".monaco-editor").click({ position: { x: 160, y: 120 } });
  await page.keyboard.press("Control+End");
  await page.keyboard.insertText("\n未保存的编辑内容。");
  await page.getByRole("button", { name: "优化全文", exact: true }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog).toContainText("当前 AI 服务缺少 API Key");
  await dialog
    .getByRole("button", { name: "前往 AI 配置", exact: true })
    .click();
  await expect(dialog).toContainText("缺少 Key");
  await expect(dialog.getByLabel("API Key", { exact: true })).toHaveAttribute(
    "placeholder",
    "当前地址尚未保存 Key，请填写",
  );
  await dialog
    .getByRole("button", { name: "保存 AI 配置", exact: true })
    .click();
  await expect(page.locator(".toast")).toContainText("尚未保存 API Key");
  await dialog.getByLabel("API Key", { exact: true }).fill("fake-test-key");
  await dialog
    .getByRole("button", { name: "保存 AI 配置", exact: true })
    .click();
  await expect(dialog.getByRole("group", { name: "AI 服务商" })).toContainText(
    "已配置",
  );
  await dialog.getByRole("button", { name: "返回优化", exact: true }).click();
  await expect(
    dialog.getByLabel("AI 服务 / 模型", { exact: true }),
  ).toContainText("custom-model");
  await expect(
    dialog.getByRole("button", { name: "开始优化", exact: true }),
  ).toBeEnabled();
  await dialog.getByRole("button", { name: "关闭", exact: true }).click();
  await expect(page.locator(".editor-preview")).toContainText(
    "未保存的编辑内容。",
  );
});

test("failed and cancelled AI requests leave the document unchanged", async ({
  page,
}) => {
  let cancelled = false;
  await page.route("**/local/AIOptimizationState", async (route) => {
    await route.fulfill({
      json: {
        data: {
          task: {
            id: "failed-ai",
            kind: "ai-optimize",
            status: cancelled ? "running" : "failed",
            error: "AI 请求失败（HTTP 429）：请求受限或额度不足",
          },
        },
      },
    });
  });
  await openEditor(page);
  await page.getByRole("button", { name: "优化全文", exact: true }).click();
  let dialog = page.getByRole("dialog");
  await dialog.getByRole("button", { name: "开始优化", exact: true }).click();
  await expect(dialog.getByRole("alert")).toContainText("429");
  await expect(
    dialog.getByRole("button", { name: "应用优化", exact: true }),
  ).toHaveCount(0);
  await dialog.getByRole("button", { name: "关闭", exact: true }).click();
  await expect(page.locator(".editor-preview")).toContainText(
    "需要优化的段落。",
  );
  cancelled = true;
  await page.getByRole("button", { name: "优化全文", exact: true }).click();
  dialog = page.getByRole("dialog");
  await dialog.getByRole("button", { name: "开始优化", exact: true }).click();
  const cancel = page.waitForRequest((r) =>
    r.url().endsWith("/local/CancelTask"),
  );
  await dialog.getByRole("button", { name: "取消优化", exact: true }).click();
  await cancel;
  await expect(dialog).not.toBeVisible();
  await expect(page.locator(".editor-preview")).toContainText(
    "需要优化的段落。",
  );
});

async function openEditor(page: Page) {
  await page.locator(".global-search input").fill("AI 文档测试");
  await page
    .locator(".search-results")
    .getByRole("button", { name: /AI 文档测试/ })
    .click();
  await expect(page.locator(".monaco-editor")).toBeVisible();
}

test.beforeEach(async ({ page }) => {
  const skill = {
    ...newSkill(),
    id: "ai-test",
    name: "AI 文档测试",
    hash: "original",
    files: [
      { path: "SKILL.md", content: source },
      { path: "other.md", content: "# 其他文件\n保持原样" },
    ],
  };
  const snapshot: Snapshot = {
    skills: [skill],
    categories: ["开发工具"],
    channels: [],
    projects: [],
    installations: [],
    tasks: [],
    notifications: [],
    publications: [],
    user: null,
    dataDir: "isolated-ai-test",
    cloudConnected: false,
    lastSync: "",
    settings: {
      theme: "system",
      autoSync: false,
      cloudUrl: "http://127.0.0.1:8080",
      deviceName: "UI test",
    },
  };
  const configs: AIConfig[] = [
    {
      provider: "openai",
      name: "GPT / OpenAI",
      baseUrl: "https://api.openai.com/v1",
      model: "test-gpt",
      hasKey: true,
    },
    {
      provider: "deepseek",
      name: "DeepSeek",
      baseUrl: "https://api.deepseek.com",
      model: "test-deepseek",
      hasKey: true,
    },
    {
      provider: "gemini",
      name: "Gemini",
      baseUrl: "https://generativelanguage.googleapis.com/v1beta/openai",
      model: "test-gemini",
      hasKey: true,
    },
  ];
  let request: AIOptimizationRequest | undefined;
  let task: Task | undefined;
  await page.route("**/local/**", async (route) => {
    const method = new URL(route.request().url()).pathname.split("/").at(-1);
    const args = route.request().postDataJSON();
    let data: unknown = [];
    if (method === "Snapshot") data = snapshot;
    if (method === "AIConfigs") data = configs;
    if (method === "SaveAIConfig") {
      const c = configs.find((c) => c.provider === args[0].provider)!;
      c.baseUrl = args[0].baseUrl;
      c.model = args[0].model;
      c.hasKey = !args[0].clearKey;
    }
    if (method === "OptimizeDocument") {
      request = args[0];
      task = {
        id: `task-${Date.now()}`,
        kind: "ai-optimize",
        title: "AI 优化",
        status: "completed",
        progress: 100,
        items: [],
        error: "",
        createdAt: "",
        updatedAt: "",
      };
      snapshot.tasks = [task];
      data = task;
    }
    if (method === "AIOptimizationState")
      data = {
        task,
        result: {
          taskId: task!.id,
          provider: request!.provider,
          model: configs.find((c) => c.provider === request!.provider)!.model,
          original: request!.content,
          content:
            request!.scope === "selection"
              ? replacement
              : source.replace("需要优化的段落。", replacement),
        },
      };
    await route.fulfill({ json: { data } });
  });
  await page.goto("/");
});

test("AI config supports all providers and HTTP IP endpoints", async ({
  page,
}) => {
  await page
    .locator(".sidebar")
    .getByRole("button", { name: "账号与设置", exact: true })
    .click();
  await expect(
    page.getByRole("heading", { name: "AI 配置", exact: true }),
  ).toBeVisible();
  for (const name of ["DeepSeek", "Gemini", "GPT / OpenAI"]) {
    await page
      .getByRole("group", { name: "AI 服务商" })
      .getByRole("button", { name: new RegExp(name.replace("/", "\\/")) })
      .click();
    await expect(page.getByLabel("模型名称", { exact: true })).toBeVisible();
  }
  await page
    .getByLabel("API 基础地址", { exact: true })
    .fill("http://156.238.229.100:8080/v1");
  await page.getByLabel("模型名称", { exact: true }).fill("custom-gpt-model");
  await page.getByLabel("API Key", { exact: true }).fill("test-fake-key");
  const save = page.waitForRequest((r) =>
    r.url().endsWith("/local/SaveAIConfig"),
  );
  await page.getByRole("button", { name: "保存 AI 配置", exact: true }).click();
  expect((await save).postDataJSON()[0]).toMatchObject({
    baseUrl: "http://156.238.229.100:8080/v1",
    model: "custom-gpt-model",
    apiKey: "test-fake-key",
  });
  await expect(page.getByLabel("API Key", { exact: true })).toHaveValue("");
});

test("selected text optimization preserves surrounding text and supports undo and redo", async ({
  page,
}) => {
  await openEditor(page);
  await expect(
    page.getByRole("button", { name: "优化选区", exact: true }),
  ).toBeDisabled();
  await page.locator(".monaco-editor").click({ position: { x: 160, y: 120 } });
  await page.keyboard.press("Control+Home");
  for (let i = 0; i < 7; i++) await page.keyboard.press("ArrowDown");
  await page.keyboard.press("Home");
  await page.keyboard.press("Shift+End");
  await expect(
    page.getByRole("button", { name: "优化选区", exact: true }),
  ).toBeEnabled();
  await page.getByRole("button", { name: "优化选区", exact: true }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog.locator(".ai-source pre")).toHaveText("需要优化的段落。");
  await dialog
    .getByLabel("AI 服务 / 模型", { exact: true })
    .selectOption("deepseek");
  const outgoing = page.waitForRequest((r) =>
    r.url().endsWith("/local/OptimizeDocument"),
  );
  await dialog.getByRole("button", { name: "开始优化", exact: true }).click();
  expect((await outgoing).postDataJSON()[0]).toMatchObject({
    provider: "deepseek",
    scope: "selection",
    content: "需要优化的段落。",
  });
  await expect(dialog.locator(".ai-comparison")).toContainText(replacement);
  await expect(page.locator(".editor-preview")).toContainText(
    "需要优化的段落。",
  );
  await page.screenshot({
    path: "../../../artifacts/ui/ai-selection-comparison.png",
  });
  await dialog.getByRole("button", { name: "应用优化", exact: true }).click();
  await expect(dialog).not.toBeVisible();
  const preview = page.locator(".editor-preview");
  await expect(preview).toContainText("保留前文。");
  await expect(preview).toContainText(replacement);
  await expect(preview).toContainText("保留后文。");
  await page.getByRole("button", { name: "撤销", exact: true }).click();
  await expect(preview).toContainText("需要优化的段落。");
  await page.getByRole("button", { name: "重做", exact: true }).click();
  await expect(preview).toContainText(replacement);
});

test("full file optimization can be dismissed, applied, undone, and redone", async ({
  page,
}) => {
  await openEditor(page);
  await page.getByRole("button", { name: "优化全文", exact: true }).click();
  let dialog = page.getByRole("dialog");
  await expect(dialog.locator(".ai-source pre")).toHaveText(source);
  await dialog.getByRole("button", { name: "开始优化", exact: true }).click();
  await expect(
    dialog.getByRole("button", { name: "应用优化", exact: true }),
  ).toBeVisible();
  await dialog.getByRole("button", { name: "关闭", exact: true }).click();
  await expect(page.locator(".editor-preview")).toContainText(
    "需要优化的段落。",
  );
  await page.getByRole("button", { name: "优化全文", exact: true }).click();
  dialog = page.getByRole("dialog");
  await dialog
    .getByLabel("AI 服务 / 模型", { exact: true })
    .selectOption("gemini");
  await dialog.getByRole("button", { name: "开始优化", exact: true }).click();
  await dialog.getByRole("button", { name: "应用优化", exact: true }).click();
  await expect(page.locator(".editor-preview")).toContainText(replacement);
  await page.getByRole("button", { name: "撤销", exact: true }).click();
  await expect(page.locator(".editor-preview")).toContainText(
    "需要优化的段落。",
  );
  await page.getByRole("button", { name: "重做", exact: true }).click();
  await expect(page.locator(".editor-preview")).toContainText(replacement);
  await page
    .locator(".editor-tree")
    .getByRole("button", { name: "other.md", exact: true })
    .click();
  await expect(page.locator(".editor-preview")).toContainText("保持原样");
});
