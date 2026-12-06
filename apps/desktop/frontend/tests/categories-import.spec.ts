import { test, expect } from '@playwright/test';
import { mkdtemp, mkdir, writeFile, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import path from 'node:path';

test('Chinese names, custom categories, theme styling and file-drop import', async ({ page }) => {
  // Emulate the native runtime boundary; all data operations still use the real Go bridge.
  // Actual Finder/Explorer dragging remains a native desktop check.
  await page.addInitScript(() => {
    const host = window as unknown as Record<string, any>;
    host.go = { bridge: { App: new Proxy({}, { get: (_target, method) => async (...args: unknown[]) => {
      const response = await fetch(`/local/${String(method)}`, { method: 'POST', headers: { 'Content-Type': 'application/json', 'X-SkillHub-Preview': '1' }, body: JSON.stringify(args) });
      const body = await response.json();
      if (!response.ok) throw new Error(body.error);
      return body.data;
    } }) } };
    host.runtime = {
      EventsOn: () => () => {},
      EventsOnMultiple: () => () => {},
      OnFileDrop: (callback: unknown) => { host.testDrop = callback; },
      OnFileDropOff: () => { delete host.testDrop; },
    };
  });
  const name = `👩🏽‍💻中文技能🚀-${Date.now()}`;
  const category = `日常办公-${Date.now()}`;
  const shots = path.resolve(process.cwd(), '../../../artifacts/ui');
  await page.goto('/');
  await page.locator('.topbar').getByRole('button', { name: '新建 Skill', exact: true }).click();
  let dialog = page.getByRole('dialog');
  await dialog.getByLabel('Skill 名称').fill(name);
  await dialog.getByLabel('技能描述').fill('验证中文技能名称及自定义分类');
  await dialog.getByRole('button', { name: '分类', exact: true }).click();
  await dialog.getByRole('combobox').fill(category);
  await page.screenshot({ path: path.join(shots, 'create-category-light.png') });
  await dialog.getByRole('button', { name: `新建分类「${category}」` }).click();
  await expect(dialog.getByRole('button', { name: '分类', exact: true })).toContainText(category);
  await dialog.getByRole('button', { name: '创建并编辑' }).click();
  await expect(page.locator('.editor-heading h2')).toContainText(name);
  await page.locator('.sidebar').getByRole('button', { name: '我的 Skills', exact: true }).click();
  await expect(page.locator('.category-tree').getByRole('button', { name: new RegExp(category) })).toBeVisible();
  await page.reload();
  await page.locator('.sidebar').getByRole('button', { name: '我的 Skills', exact: true }).click();
  await expect(page.locator('.category-tree').getByRole('button', { name: new RegExp(category) })).toBeVisible();
  await page.locator('.topbar').getByRole('button', { name: '新建 Skill', exact: true }).click();
  await page.getByRole('dialog').getByRole('button', { name: '分类', exact: true }).click();
  await page.emulateMedia({ colorScheme: 'dark' });
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
  await page.screenshot({ path: path.join(shots, 'create-category-dark.png') });
  await page.getByRole('combobox').press('Escape');
  await expect(page.getByRole('dialog')).toBeVisible();
  await page.getByRole('dialog').getByRole('button', { name: '取消', exact: true }).click();

  const directory = await mkdtemp(path.join(tmpdir(), 'skillhub-drop-'));
  const folder = path.join(directory, '中文导入技能');
  await mkdir(folder);
  await writeFile(path.join(folder, 'SKILL.md'), '---\nname: 🤖中文拖拽技能\ndescription: 从拖拽目录导入\n---\n\n# 中文技能\n');
  await page.locator('.topbar').getByRole('button', { name: '导入', exact: true }).click();
  dialog = page.getByRole('dialog');
  await expect.poll(() => page.evaluate(() => typeof (window as any).testDrop)).toBe('function');
  await page.evaluate((p) => (window as any).testDrop(200, 200, [p, p]), folder);
  await expect(page.locator('.toast')).toContainText('请每次拖入一个');
  await page.evaluate((p) => (window as any).testDrop(200, 200, [p]), folder);
  await expect(dialog.getByLabel('文件夹或 ZIP 路径')).toHaveValue(folder);
  await page.screenshot({ path: path.join(shots, 'import-drop-dark.png') });
  await dialog.getByRole('button', { name: '检查并导入' }).click();
  await expect(page.locator('.editor-heading h2')).toContainText('🤖中文拖拽技能');
  await expect.poll(() => page.evaluate(() => typeof (window as any).testDrop)).toBe('undefined');
  await rm(directory, { recursive: true, force: true });
});
