import { test, expect } from '@playwright/test';
import { mkdtemp, writeFile, readFile, rm, stat } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import path from 'node:path';

test('global installation writes startup context and reports manual channels truthfully', async ({ page, request }) => {
  const directory = await mkdtemp(path.join(tmpdir(), 'skillhub-global-startup-'));
  const startupFile = path.join(directory, 'AGENTS.md');
  await writeFile(startupFile, '# My personal rules\nKeep this text.\n');
  async function local(method: string, args: unknown[] = []) {
    const response = await request.post(`/local/${method}`, { headers: { 'X-SkillHub-Preview': '1' }, data: args });
    expect(response.ok(), await response.text()).toBeTruthy();
    return (await response.json()).data;
  }
  const snapshot = await local('Snapshot');
  for (const installation of snapshot.installations) {
    if (installation.scope === 'global' && installation.name.startsWith('全局自动加载-') && installation.path.includes('skillhub-global-startup-')) {
      await local('Uninstall', [installation.id]);
    }
  }
  for (const id of ['codex', 'cursor']) {
    const c = snapshot.channels.find((c: { id: string }) => c.id === id);
    await local('ConfigureChannel', [{ ...c, path: path.join(directory, id, 'skills'), autoLoadMode: id === 'codex' ? 'file' : 'manual', startupFile: id === 'codex' ? startupFile : '' }]);
  }
  const name = `全局自动加载-${Date.now()}`;
  await page.goto('/');
  await page.locator('.topbar').getByRole('button', { name: '新建 Skill', exact: true }).click();
  let dialog = page.getByRole('dialog');
  await dialog.getByLabel('Skill 名称').fill(name);
  await dialog.getByLabel('技能描述').fill('完整技能正文应进入新会话的启动上下文。');
  await dialog.getByRole('button', { name: '创建并编辑' }).click();
  await expect(page.locator('.editor-heading h2')).toContainText(name);
  await page.locator('.sidebar').getByRole('button', { name: '渠道管理', exact: true }).click();
  for (const channel of ['Codex', 'Cursor']) {
    await page.locator('.channel-table tbody tr').filter({ hasText: channel }).click();
    await page.locator('.channel-bottom').getByRole('button', { name: '应用 Skills', exact: true }).click();
    dialog = page.getByRole('dialog');
    await dialog.getByLabel(new RegExp(name)).check();
    await dialog.getByRole('button', { name: '检查应用计划' }).click();
    if (channel === 'Codex') await expect(dialog.getByText(`启动规则：${startupFile}`, { exact: true })).toBeVisible();
    else await expect(dialog.getByText(/尚不能确认每次对话自动加载/)).toBeVisible();
    await dialog.getByRole('button', { name: '确认应用' }).click();
    await expect.poll(async () => {
      const data = await local('Snapshot');
      const installation = data.installations.find((i: { name: string; channelId: string }) => i.name === name && i.channelId === channel.toLowerCase());
      return installation?.activationStatus;
    }).toBe(channel === 'Codex' ? 'enabled' : 'manual');
    await page.getByRole('button', { name: '关闭任务中心' }).click();
    if (channel === 'Codex') {
      await expect(page.locator('.channel-detail').getByText('规则已写入', { exact: true })).toBeVisible();
      const data = await readFile(startupFile, 'utf8');
      expect(data).toContain('Keep this text.');
      expect(data).toContain(name);
      expect(data).toContain('## 使用方式');
    } else {
      await expect(page.locator('.channel-detail').getByText('待粘贴规则', { exact: true })).toBeVisible();
      expect(await local('GlobalStartupText', ['cursor'])).toContain(name);
    }
    await page.getByRole('button', { name: `卸载 ${name}`, exact: true }).click();
    await page.getByRole('dialog').getByRole('button', { name: '确认卸载' }).click();
    await expect(page.getByRole('dialog')).not.toBeVisible();
    await expect.poll(async () => { try { await stat(path.join(directory, channel.toLowerCase(), 'skills', name)); return false; } catch { return true; } }).toBeTruthy();
  }
  const finalText = await readFile(startupFile, 'utf8');
  expect(finalText).toContain('Keep this text.');
  expect(finalText).not.toContain(name);
  await rm(directory, { recursive: true, force: true });
});
