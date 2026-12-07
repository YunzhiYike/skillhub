import { test, expect, type Page } from "@playwright/test";
import { newSkill, type Snapshot } from "../src/lib/types";

const markdown = [
  "---",
  "name: editor-layout",
  "description: 布局验证",
  "---",
  "",
  "# Markdown 编辑体验",
  "",
  "正文与 **重点**、*强调*、`inline code`。",
  "",
  "| 模式 | 使用场景 | 项目示例 |",
  "| --- | --- | --- |",
  "| 策略 / 分发 | 多渠道、多层级差异 | PHP `level_handler` 配置分发 |",
  "",
  "```javascript",
  "const greeting = 'Hello SkillHub';",
  "console.log(greeting);",
  "```",
].join("\n");

async function openEditor(page: Page) {
  await page.locator(".global-search input").fill("布局测试");
  await page
    .locator(".search-results")
    .getByRole("button", { name: /布局测试/ })
    .click();
  await expect(page.locator(".monaco-editor")).toBeVisible();
}

test.beforeEach(async ({ page }) => {
  const skill = {
    ...newSkill(),
    id: "layout-fixture",
    name: "布局测试",
    hash: "fixture-hash",
    description: "仅用于界面测试，不写入个人工作区",
    files: [{ path: "SKILL.md", content: markdown }],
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
    dataDir: "isolated-ui-fixture",
    cloudConnected: false,
    lastSync: "",
    settings: {
      theme: "system",
      autoSync: false,
      cloudUrl: "http://127.0.0.1:8080",
      deviceName: "UI test",
    },
  };
  // Keep the entire test in an isolated browser context; no local bridge writes.
  await page.route("**/local/**", async (route) => {
    const method = new URL(route.request().url()).pathname.split("/").at(-1);
    await route.fulfill({
      json: method === "Snapshot" ? { data: snapshot } : { data: [] },
    });
  });
  await page.goto("/");
  await openEditor(page);
});

test("collapsible panels, pointer and keyboard resizing, and persisted layout", async ({
  page,
}) => {
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  const separator = page.getByRole("separator", { name: "调整编辑与预览宽度" });
  await expect(separator).toHaveAttribute("aria-valuenow", "50");
  const start = await page.locator(".editor-code").boundingBox();
  const handle = (await separator.boundingBox())!;
  await page.mouse.move(
    handle.x + handle.width / 2,
    handle.y + handle.height / 2,
  );
  await page.mouse.down();
  await page.mouse.move(handle.x + 110, handle.y + handle.height / 2, {
    steps: 8,
  });
  await page.mouse.up();
  await expect
    .poll(async () => (await page.locator(".editor-code").boundingBox())!.width)
    .toBeGreaterThan(start!.width + 70);
  const ratio = Number(await separator.getAttribute("aria-valuenow"));
  await separator.focus();
  await page.keyboard.press("ArrowLeft");
  await expect(separator).toHaveAttribute("aria-valuenow", String(ratio - 2));
  await separator.dblclick();
  await expect(separator).toHaveAttribute("aria-valuenow", "50");
  await separator.press("ArrowRight");

  await page.getByRole("button", { name: "收起主菜单", exact: true }).click();
  await expect(page.locator(".sidebar")).toHaveCSS("width", "68px");
  await expect(
    page
      .locator(".sidebar")
      .getByRole("button", { name: "我的 Skills", exact: true }),
  ).toBeVisible();
  await page.getByRole("button", { name: "收起文件树", exact: true }).click();
  await page.getByRole("button", { name: "收起属性面板", exact: true }).click();
  await expect(page.locator(".editor-files")).toHaveCSS("width", "36px");
  await expect(page.locator(".editor-properties")).toHaveCSS("width", "36px");
  await page.reload();
  await openEditor(page);
  await expect(
    page.getByRole("button", { name: "展开主菜单", exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("button", { name: "展开文件树", exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("button", { name: "展开属性面板", exact: true }),
  ).toBeVisible();
  await expect(separator).toHaveAttribute("aria-valuenow", "52");
  await page.getByRole("button", { name: "打开文件树", exact: true }).click();
  await page.getByRole("button", { name: "打开属性面板", exact: true }).click();
  await expect(page.locator(".editor-tree")).toBeVisible();
  await expect(page.locator(".editor-properties input").first()).toHaveValue(
    "布局测试",
  );
  await page.setViewportSize({ width: 1120, height: 800 });
  await expect(page.locator(".editor-preview")).toBeVisible();
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBeTruthy();
  expect(errors).toEqual([]);
});

test("editor and Markdown preview follow theme changes without losing edits", async ({
  page,
}) => {
  const editor = page.locator(".monaco-editor");
  const preview = page.locator(".editor-preview");
  const editorBackground = () =>
    editor.evaluate((node) => getComputedStyle(node).backgroundColor);
  const previewBackground = () =>
    page
      .locator(".editor-right")
      .evaluate((node) => getComputedStyle(node).backgroundColor);
  await expect.poll(editorBackground).toBe("rgb(255, 255, 255)");
  await expect.poll(previewBackground).toBe("rgb(255, 255, 255)");
  await expect(preview.locator(".hljs-keyword")).toContainText("const");
  await expect(preview.locator(".markdown-table-scroll")).toBeVisible();

  await editor.click({ position: { x: 170, y: 110 } });
  await page.keyboard.press("Control+End");
  await page.keyboard.insertText("\n\n收展面板后保留的未保存内容。");
  await expect(preview).toContainText("收展面板后保留的未保存内容。");
  await page.getByRole("button", { name: "收起文件树", exact: true }).click();
  await page.getByRole("button", { name: "收起属性面板", exact: true }).click();
  await page.emulateMedia({ colorScheme: "dark" });
  await expect.poll(editorBackground).toBe("rgb(28, 30, 40)");
  await expect.poll(previewBackground).toBe("rgb(28, 30, 40)");
  await expect(preview).toContainText("收展面板后保留的未保存内容。");
  await expect(page.locator(".editor-heading")).toContainText("未保存");
  await page.screenshot({
    path: "../../../artifacts/ui/editor-layout-dark.png",
  });
  await page.emulateMedia({ colorScheme: "light" });
  await expect.poll(editorBackground).toBe("rgb(255, 255, 255)");
  await page.screenshot({
    path: "../../../artifacts/ui/editor-layout-light.png",
  });
});
