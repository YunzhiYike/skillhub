import { useEffect, useState } from "react";
import {
  Monitor,
  Moon,
  Sun,
  Save,
  Cloud,
  Folder,
  User,
  ShieldCheck,
  Copy,
  RefreshCw,
  Info,
} from "lucide-react";
import { Button } from "../../components/ui/button";
import { Badge, PageTitle } from "../../components/shared";
import { useWorkspace } from "../../lib/workspace";
import { api } from "../../bridge";
import AISettings from "./AISettings";
export default function Settings() {
  const { data, run, showAccount, notify } = useWorkspace();
  const [settings, setSettings] = useState(data.settings);
  const [busy, setBusy] = useState(false);
  useEffect(() => setSettings(data.settings), [data.settings]);
  async function save() {
    setBusy(true);
    await run(() => api.saveSettings(settings), "设置已保存");
    setBusy(false);
  }
  return (
    <div className="page settings-page">
      <PageTitle
        title="账号与设置"
        description="配置 AI 服务、工作区外观、云端连接和同步偏好。"
        action={
          <Button variant="default" onClick={save} disabled={busy}>
            <Save size={17} />
            {busy ? "保存中…" : "保存设置"}
          </Button>
        }
      />
      <AISettings />
      <div className="settings-columns">
        <div>
          <section className="card settings-card">
            <h3 className="row">
              <Monitor size={20} />
              外观主题
            </h3>
            <p>浅色、深色或跟随系统，所有页面使用统一主题。</p>
            <div className="theme-options">
              {[
                { id: "light" as const, label: "浅色", icon: Sun },
                { id: "dark" as const, label: "深色", icon: Moon },
                { id: "system" as const, label: "跟随系统", icon: Monitor },
              ].map((t) => (
                <button
                  key={t.id}
                  className={`theme-option ${settings.theme === t.id ? "selected" : ""}`}
                  onClick={() => {
                    setSettings({ ...settings, theme: t.id });
                    run(() =>
                      api.saveSettings({ ...data.settings, theme: t.id }),
                    );
                  }}
                >
                  <div className={`theme-preview theme-preview-${t.id}`}>
                    <span />
                    <span />
                    <div>
                      <i />
                      <i />
                      <i />
                    </div>
                  </div>
                  <span>
                    <t.icon size={17} />
                    {t.label}
                  </span>
                </button>
              ))}
            </div>
          </section>
          <section className="card settings-card">
            <h3 className="row">
              <Cloud size={21} />
              云端连接
            </h3>
            <div className="field">
              <label htmlFor="cloud-url">服务地址</label>
              <input
                id="cloud-url"
                value={settings.cloudUrl}
                onChange={(e) =>
                  setSettings({ ...settings, cloudUrl: e.target.value })
                }
              />
              <small>本机开发可使用 HTTP；远程服务必须通过 HTTPS 连接。</small>
            </div>
            <div className="field">
              <label htmlFor="device-name">当前设备名称</label>
              <input
                id="device-name"
                value={settings.deviceName}
                onChange={(e) =>
                  setSettings({ ...settings, deviceName: e.target.value })
                }
              />
            </div>
            <label className="settings-toggle">
              <div>
                <b>自动同步个人 Skills</b>
                <p>登录后定期同步变更，冲突需要手动处理。</p>
              </div>
              <input
                type="checkbox"
                className="switch"
                checked={settings.autoSync}
                onChange={(e) =>
                  setSettings({ ...settings, autoSync: e.target.checked })
                }
              />
            </label>
            <div className="alert alert-info">
              <Info size={17} />
              更换云端地址后需要使用对应服务的账号重新登录。
            </div>
          </section>
        </div>
        <div>
          <section className="card settings-card">
            <h3 className="row">
              <User size={20} />
              我的账号
            </h3>
            <div className="settings-profile">
              <span className="avatar large">
                {data.user?.name.slice(0, 1) || "开"}
              </span>
              <div>
                <h2>{data.user?.name || "本地开发者"}</h2>
                <p>{data.user?.email || "离线个人工作区"}</p>
                <Badge status={data.user ? "synced" : "local"}>
                  {data.user ? "已登录云端" : "无需登录即可本地使用"}
                </Badge>
              </div>
            </div>
            <Button onClick={showAccount}>
              {data.user ? "管理账号" : "登录 / 注册云端账号"}
            </Button>
          </section>
          <section className="card settings-card">
            <h3 className="row">
              <Folder size={20} />
              本地数据
            </h3>
            <p>技能文件、历史版本、项目记录和任务存储在此目录。</p>
            <div className="path-box">
              <code>{data.dataDir}</code>
              <button
                aria-label="复制数据目录"
                onClick={() =>
                  api.copyText(data.dataDir).then(() => notify("目录已复制"))
                }
              >
                <Copy size={17} />
              </button>
            </div>
            <div className="settings-data">
              <span>
                Skills <b>{data.skills.length}</b>
              </span>
              <span>
                项目 <b>{data.projects.length}</b>
              </span>
              <span>
                应用位置 <b>{data.installations.length}</b>
              </span>
            </div>
          </section>
          <section className="card settings-card">
            <h3 className="row">
              <ShieldCheck size={20} />
              SkillHub
            </h3>
            <p>版本 0.1.0 · Wails + GoFrame</p>
            <p>
              云端凭证保存在操作系统凭证存储中。导入或安装 Skill
              不会自动执行其中的脚本。
            </p>
          </section>
        </div>
      </div>
    </div>
  );
}
