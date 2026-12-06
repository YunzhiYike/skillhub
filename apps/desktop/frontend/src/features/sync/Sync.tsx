import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import {
  Cloud,
  Check,
  RefreshCw,
  Monitor,
  Clock3,
  Info,
  AlertCircle,
  Code2,
  GitBranch,
  ArrowRight,
  Copy,
  Laptop,
  LoaderCircle,
} from "lucide-react";
import { Button } from "../../components/ui/button";
import { Badge, Empty, PageTitle, Tabs } from "../../components/shared";
import { useWorkspace } from "../../lib/workspace";
import { api } from "../../bridge";
import { fmt } from "../../lib/types";
export default function Sync() {
  const { data, run, showTasks, showAccount } = useWorkspace();
  const [tab, setTab] = useState("records");
  const [selected, setSelected] = useState("");
  const [choice, setChoice] = useState("local");
  const [busy, setBusy] = useState(false);
  const conflicts = useQuery({
    queryKey: ["conflicts", data.skills.map((s) => s.syncStatus).join(",")],
    queryFn: api.conflicts,
  });
  const conflict =
    conflicts.data?.find((c) => c.id === selected) || conflicts.data?.[0];
  async function sync() {
    if (!data.user) {
      showAccount();
      return;
    }
    const task = await run(api.sync, "同步任务已加入队列");
    if (task) showTasks();
  }
  async function resolve() {
    if (!conflict) return;
    setBusy(true);
    const done = await run(async () => {
      await api.resolveConflict(conflict.id, choice);
      return true;
    }, "冲突已处理，正在同步");
    setBusy(false);
    if (done) {
      conflicts.refetch();
      showTasks();
    }
  }
  return (
    <div className="page">
      <PageTitle
        title="云端同步"
        description="在本地设备与云端之间同步你的 Skills 与元数据，保持多设备间内容一致。"
      />
      <section className="card sync-overview">
        <span
          className={`sync-state ${data.skills.some((s) => s.syncStatus === "conflict") ? "warning" : ""}`}
        >
          <Check size={32} />
        </span>
        <div className="sync-title">
          <h2>
            {!data.user
              ? "本地工作区"
              : conflict
                ? "有冲突待处理"
                : "同步已就绪"}
          </h2>
          <p>
            {data.user
              ? "个人库同步与渠道安装独立进行"
              : "登录账号即可启用跨设备云端同步"}
          </p>
        </div>
        <div className="sync-metric">
          <label>
            <Monitor size={19} />
            当前设备
          </label>
          <b>{data.settings.deviceName}</b>
        </div>
        <div className="sync-metric">
          <label>
            <Cloud size={19} />
            云端状态
          </label>
          <Badge status={data.cloudConnected ? "synced" : "local"}>
            {data.cloudConnected ? "已连接" : "未连接"}
          </Badge>
        </div>
        <div className="sync-metric">
          <label>
            <Clock3 size={19} />
            最后同步时间
          </label>
          <b>{fmt(data.lastSync)}</b>
        </div>
        <label className="switch-label">
          自动同步
          <input
            type="checkbox"
            className="switch"
            checked={data.settings.autoSync}
            onChange={(e) =>
              run(() =>
                api.saveSettings({
                  ...data.settings,
                  autoSync: e.target.checked,
                }),
              )
            }
          />
        </label>
        <Button variant="default" onClick={sync}>
          <RefreshCw size={17} />
          立即同步
        </Button>
      </section>
      <div className="sync-layout">
        <section>
          <Tabs
            value={tab}
            onChange={setTab}
            items={[
              { id: "records", label: "同步记录" },
              {
                id: "conflicts",
                label: "冲突处理",
                count: conflicts.data?.length || 0,
              },
              { id: "devices", label: "设备管理" },
            ]}
          />
          {tab === "devices" ? (
            <div className="card">
              <div className="row device-card">
                <Laptop size={38} className="text-purple" />
                <div>
                  <h3>{data.settings.deviceName}</h3>
                  <p>当前设备 · {data.user?.email || "尚未登录云端"}</p>
                  <code>{data.dataDir}</code>
                </div>
                <span className="spacer" />
                <Badge status="active">本机</Badge>
              </div>
              <p className="muted">
                在其他电脑安装 SkillHub
                并登录同一账号，即可同步个人库。各电脑的项目路径与安装记录独立保留。
              </p>
              <Button
                onClick={() =>
                  data.user
                    ? run(api.logout, "当前设备已退出云端")
                    : showAccount()
                }
              >
                {data.user ? "撤销当前设备登录" : "连接云端账号"}
              </Button>
            </div>
          ) : (
            <div className="card sync-table">
              <table>
                <thead>
                  <tr>
                    <th>Skill 名称</th>
                    <th>同步方向</th>
                    <th>同步状态</th>
                    <th>更新时间</th>
                  </tr>
                </thead>
                <tbody>
                  {data.skills
                    .filter(
                      (s) => tab !== "conflicts" || s.syncStatus === "conflict",
                    )
                    .map((s) => (
                      <tr
                        key={s.id}
                        className={
                          s.syncStatus === "conflict" ? "conflict-row" : ""
                        }
                        onClick={() => {
                          setSelected(s.id);
                          setChoice("local");
                        }}
                      >
                        <td>
                          <span className="row">
                            <Code2 size={20} />
                            <b>{s.name}</b>
                          </span>
                        </td>
                        <td>
                          <span className="row no-wrap">
                            {s.syncStatus === "synced" ? "本地" : "本地"}
                            <ArrowRight size={15} />
                            云端
                          </span>
                        </td>
                        <td>
                          <Badge status={s.syncStatus} />
                        </td>
                        <td>{fmt(s.updatedAt)}</td>
                      </tr>
                    ))}
                </tbody>
              </table>
              {!data.skills.length && <Empty title="暂无可同步内容" />}
              {tab === "conflicts" && !conflicts.data?.length && (
                <Empty
                  title="没有同步冲突"
                  description="本地与云端同时修改的内容会在这里等待处理。"
                />
              )}
            </div>
          )}
        </section>
        {conflict ? (
          <aside className="card conflict-detail">
            <h3 className="row">
              <AlertCircle size={22} className="text-red" />
              同步冲突详情
            </h3>
            <p>
              检测到「{conflict.local.name}
              」在本地和云端存在不同版本，请确认如何处理。
            </p>
            <div className="conflict-versions">
              <div>
                <h4>
                  <Monitor size={18} />
                  本地版本{" "}
                  <span className="version">v{conflict.local.version}</span>
                </h4>
                <small>更新时间：{fmt(conflict.local.updatedAt)}</small>
                <small>修改者：本机（{data.settings.deviceName}）</small>
              </div>
              <div>
                <h4>
                  <Cloud size={18} />
                  云端版本{" "}
                  <span className="version">
                    v{conflict.remote.skill.version}
                  </span>
                </h4>
                <small>更新时间：{fmt(conflict.remote.updatedAt)}</small>
                <small>云端修订号：{conflict.remote.revision}</small>
              </div>
            </div>
            <h4>请选择冲突处理方式</h4>
            <div className="conflict-choices">
              {[
                {
                  id: "local",
                  title: `保留本地（v${conflict.local.version}）`,
                  desc: "将本地内容作为新的云端修订，保留历史版本",
                },
                {
                  id: "remote",
                  title: `使用云端（v${conflict.remote.skill.version}）`,
                  desc: "用云端内容更新个人库，渠道安装不会自动改变",
                },
                {
                  id: "both",
                  title: "保留两个版本",
                  desc: "将本地内容另存为独立 Skill，再同步云端版本",
                },
              ].map((c) => (
                <label key={c.id}>
                  <input
                    type="radio"
                    name="conflict"
                    checked={choice === c.id}
                    onChange={() => setChoice(c.id)}
                  />
                  <span>
                    <b>{c.title}</b>
                    <small>{c.desc}</small>
                  </span>
                </label>
              ))}
            </div>
            <details className="diff-disclosure">
              <summary>查看 SKILL.md 内容差异</summary>
              <div className="diff-columns">
                <pre>
                  {
                    conflict.local.files.find((f) => f.path === "SKILL.md")
                      ?.content
                  }
                </pre>
                <pre>
                  {
                    conflict.remote.skill.files.find(
                      (f) => f.path === "SKILL.md",
                    )?.content
                  }
                </pre>
              </div>
            </details>
            <div className="alert alert-info">
              <Info size={19} />
              <span>
                <b>影响确认</b>
                <small>
                  保留的内容将成为个人库当前版本。安装到项目的副本需要单独更新。
                </small>
              </span>
            </div>
            <div className="modal-actions">
              <Button variant="default" disabled={busy} onClick={resolve}>
                {busy && <LoaderCircle className="spin" size={17} />}确认处理
              </Button>
            </div>
          </aside>
        ) : (
          <aside className="card sync-help">
            <span className="empty-icon">
              <Cloud size={36} />
            </span>
            <h2>你的技能，随处可用</h2>
            <p>将个人 Skills 安全同步到云端，在另一台电脑登录即可继续使用。</p>
            <div>
              <Check size={17} />
              完整保留技能目录与附件
            </div>
            <div>
              <Check size={17} />
              基于内容哈希识别变更
            </div>
            <div>
              <Check size={17} />
              冲突由你决定，保留历史
            </div>
            <div>
              <Check size={17} />
              个人同步内容保持私有
            </div>
            {!data.user && (
              <Button variant="default" onClick={showAccount}>
                登录并启用同步
              </Button>
            )}
          </aside>
        )}
      </div>
    </div>
  );
}
