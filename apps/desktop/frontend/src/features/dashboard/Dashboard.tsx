import {
  Layers,
  Folder,
  Network,
  RefreshCw,
  Upload,
  Plus,
  Play,
  Grid2X2,
  ChevronRight,
  Activity,
  Clock3,
  MoreHorizontal,
  FileText,
  Cloud,
  ArrowUpRight,
} from "lucide-react";
import { Button } from "../../components/ui/button";
import {
  Badge,
  ChannelTags,
  Empty,
  Progress,
  SkillIcon,
} from "../../components/shared";
import { useWorkspace } from "../../lib/workspace";
import { fmt } from "../../lib/types";
export default function Dashboard() {
  const { data, navigate, create, importSkill, apply, showTasks, run } =
    useWorkspace();
  const pending = data.skills.filter((s) =>
    ["pending", "conflict"].includes(s.syncStatus),
  ).length;
  const task = data.tasks.find((t) => ["running", "queued"].includes(t.status));
  const recent = [...data.skills]
    .sort((a, b) =>
      (b.lastUsedAt || b.updatedAt).localeCompare(a.lastUsedAt || a.updatedAt),
    )
    .slice(0, 3);
  return (
    <div className="page dashboard">
      <div className="row between">
        <h1>工作台</h1>
        <span className="muted">
          {new Date().toLocaleDateString("zh-CN", {
            month: "long",
            day: "numeric",
            weekday: "long",
          })}
        </span>
      </div>
      <div className="welcome">
        <h2>
          你好，{data.user?.name || "开发者"} <span>👋</span>
        </h2>
        <p>
          欢迎回到 SkillHub，你的 AI 技能管理平台。管理、复用和分发你的 AI
          技能，提升开发与协作效率。
        </p>
      </div>
      <div className="stats-grid">
        {[
          {
            title: "我的 Skills",
            value: data.skills.length,
            icon: Layers,
            page: "skills" as const,
          },
          {
            title: "已应用项目",
            value: new Set(
              data.installations
                .filter((i) => i.projectId)
                .map((i) => i.projectId),
            ).size,
            icon: Folder,
            page: "projects" as const,
          },
          {
            title: "可直接应用渠道",
            value: `${data.channels.filter((c) => c.capability !== "export").length} / ${data.channels.length}`,
            icon: Network,
            page: "channels" as const,
          },
          {
            title: "待同步",
            value: pending,
            icon: RefreshCw,
            page: "sync" as const,
          },
        ].map((s) => (
          <button
            className="stat-card"
            key={s.title}
            onClick={() => navigate(s.page)}
          >
            <span className="stat-icon">
              <s.icon size={29} />
            </span>
            <div>
              <span>{s.title}</span>
              <strong>{s.value}</strong>
            </div>
            <ChevronRight size={19} />
          </button>
        ))}
      </div>
      <div className="dashboard-columns">
        <div className="dashboard-main">
          <section className="card">
            <h3>快捷操作</h3>
            <div className="quick-grid">
              {[
                {
                  label: "导入 Skill",
                  desc: "从文件夹或 ZIP 导入技能",
                  icon: Upload,
                  fn: importSkill,
                },
                {
                  label: "新建 Skill",
                  desc: "创建一个新的 AI 技能",
                  icon: Plus,
                  fn: create,
                },
                {
                  label: "应用到项目",
                  desc: "将 Skill 配置并应用到项目",
                  icon: Play,
                  fn: () => apply(),
                },
                {
                  label: "浏览广场",
                  desc: "发现和复用优质技能",
                  icon: Grid2X2,
                  fn: () => navigate("marketplace"),
                },
              ].map((a, i) => (
                <button
                  className={`quick-action ${i === 1 ? "primary" : i === 0 ? "soft" : ""}`}
                  key={a.label}
                  onClick={a.fn}
                >
                  <b>
                    <a.icon size={24} />
                    {a.label}
                  </b>
                  <small>{a.desc}</small>
                </button>
              ))}
            </div>
          </section>
          <section className="card recent-card">
            <div className="row between">
              <h3>最近使用</h3>
              <button className="text-link" onClick={() => navigate("skills")}>
                查看全部 <ChevronRight size={16} />
              </button>
            </div>
            <div className="table-scroll">
              <table>
                <thead>
                  <tr>
                    <th>Skill 名称</th>
                    <th>描述</th>
                    <th>兼容渠道</th>
                    <th>应用项目</th>
                    <th>状态</th>
                    <th>最近使用</th>
                  </tr>
                </thead>
                <tbody>
                  {recent.map((s) => (
                    <tr key={s.id} onClick={() => navigate("skills")}>
                      <td>
                        <div className="row">
                          <SkillIcon name={s.name} small />
                          <div>
                            <b>{s.name}</b>
                            <span className="version">v{s.version}</span>
                          </div>
                        </div>
                      </td>
                      <td>
                        <p className="description-cell">{s.description}</p>
                      </td>
                      <td>
                        <ChannelTags ids={s.channels.slice(0, 2)} />
                      </td>
                      <td>
                        <span className="row no-wrap">
                          <Folder size={14} className="text-purple" />
                          {
                            new Set(
                              data.installations
                                .filter(
                                  (i) => i.skillId === s.id && i.projectId,
                                )
                                .map((i) => i.projectId),
                            ).size
                          }{" "}
                          个项目
                        </span>
                      </td>
                      <td>
                        <Badge status={s.syncStatus} />
                      </td>
                      <td>
                        <small>{s.lastUsedAt ? fmt(s.lastUsedAt) : "—"}</small>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            {!recent.length && (
              <Empty
                title="创建你的第一个 Skill"
                action={<Button onClick={create}>新建 Skill</Button>}
              />
            )}
          </section>
          <section className="card project-shortcuts">
            <div className="row between">
              <h3>我的项目</h3>
              <button
                className="text-link"
                onClick={() => navigate("projects")}
              >
                管理项目 <ArrowUpRight size={15} />
              </button>
            </div>
            <div className="project-tiles">
              {data.projects.slice(0, 3).map((p) => (
                <button key={p.id} onClick={() => navigate("projects")}>
                  <Folder size={22} />
                  <b>{p.name}</b>
                  <small>
                    {
                      data.installations.filter((i) => i.projectId === p.id)
                        .length
                    }{" "}
                    个应用位置
                  </small>
                </button>
              ))}
            </div>
          </section>
        </div>
        <div className="dashboard-aside">
          <section className="card task-summary">
            <div className="section-bar">
              <Clock3 size={20} className="text-purple" />
              <h3>任务中心 · {task ? "进行中" : "已就绪"}</h3>
            </div>
            {task ? (
              <div className="task-summary-body">
                <div className="row between">
                  <div>
                    <b>{task.title}</b>
                    <p>正在处理 {task.items.length} 个操作…</p>
                  </div>
                  <strong>{task.progress}%</strong>
                </div>
                <Progress value={task.progress} />
                <button className="text-link" onClick={showTasks}>
                  查看执行详情 <ChevronRight size={15} />
                </button>
              </div>
            ) : (
              <div className="task-idle">
                <span className="success-circle">
                  <Cloud size={23} />
                </span>
                <div>
                  <b>所有操作井然有序</b>
                  <p>应用和同步任务将在这里显示</p>
                </div>
              </div>
            )}
            {pending > 0 && (
              <div className="pending-alert">
                <div>
                  <b>有 {pending} 个 Skill 待同步</b>
                  <small>本地存在尚未同步到云端的变更</small>
                </div>
                <Button
                  size="sm"
                  variant="soft"
                  onClick={() => navigate("sync")}
                >
                  前往同步
                </Button>
              </div>
            )}
          </section>
          <section className="card">
            <div className="row between">
              <h3 className="row">
                <Activity size={20} />
                最近动态
              </h3>
              <button
                className="text-link"
                onClick={() => navigate("messages")}
              >
                查看全部 <ChevronRight size={16} />
              </button>
            </div>
            <div className="activity-list">
              {data.notifications.slice(0, 4).map((n) => (
                <div key={n.id}>
                  <span className="activity-icon">
                    <RefreshCw size={20} />
                  </span>
                  <div>
                    <b>{n.title}</b>
                    <p>{n.body}</p>
                  </div>
                  <small>{fmt(n.createdAt)}</small>
                </div>
              ))}
              {!data.notifications.length &&
                recent.map((s) => (
                  <div key={s.id}>
                    <span className="activity-icon">
                      <FileText size={20} />
                    </span>
                    <div>
                      <b>已添加 Skill：{s.name}</b>
                      <p>已保存版本 v{s.version}</p>
                    </div>
                    <small>{fmt(s.updatedAt)}</small>
                  </div>
                ))}
            </div>
          </section>
        </div>
      </div>
    </div>
  );
}
