import { useState } from "react";
import {
  Folder,
  Plus,
  Search,
  Copy,
  Pencil,
  Trash2,
  Play,
  ExternalLink,
  FileClock,
  Sparkles,
} from "lucide-react";
import { Button } from "../../components/ui/button";
import { Modal } from "../../components/ui/dialog";
import {
  Badge,
  ChannelTags,
  Empty,
  PageTitle,
  Tabs,
} from "../../components/shared";
import { ProjectDialog } from "../../components/dialogs";
import { useWorkspace } from "../../lib/workspace";
import { api } from "../../bridge";
import { fmt, type Installation, type Project } from "../../lib/types";
import ProjectRules from "./ProjectRules";
export default function Projects() {
  const { data, apply, run, notify } = useWorkspace();
  const [id, setId] = useState("");
  const [search, setSearch] = useState("");
  const [tab, setTab] = useState("skills");
  const [adding, setAdding] = useState(false);
  const [editing, setEditing] = useState<Project>();
  const [removing, setRemoving] = useState<Installation[] | null>(null);
  const [deleteProject, setDeleteProject] = useState(false);
  const project = data.projects.find((p) => p.id === id) || data.projects[0];
  const installs = data.installations.filter(
    (i) => i.projectId === project?.id,
  );
  const grouped = [...new Set(installs.map((i) => i.skillId))].map(
    (skillId) => ({
      skill: data.skills.find((s) => s.id === skillId),
      items: installs.filter((i) => i.skillId === skillId),
    }),
  );
  async function uninstall() {
    const ok = await run(async () => {
      for (const i of removing || []) await api.uninstall(i.id);
      return true;
    }, "已卸载所选应用位置");
    if (ok) setRemoving(null);
  }
  return (
    <div className="page">
      <PageTitle
        title="项目管理"
        description="管理项目并应用 Skills，按项目维度组织和复用你的 AI 技能。"
      />
      <div className="project-layout">
        <aside className="card project-sidebar">
          <div className="row between">
            <h3>项目列表（{data.projects.length}）</h3>
            <Button
              size="icon"
              variant="ghost"
              aria-label="添加项目"
              onClick={() => {
                setEditing(undefined);
                setAdding(true);
              }}
            >
              <Plus size={21} />
            </Button>
          </div>
          <div className="input-icon">
            <Search size={16} />
            <input
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder="搜索项目名…"
              aria-label="搜索项目"
            />
          </div>
          <div className="project-nav">
            {data.projects
              .filter((p) =>
                p.name.toLowerCase().includes(search.toLowerCase()),
              )
              .map((p) => (
                <button
                  key={p.id}
                  className={project?.id === p.id ? "active" : ""}
                  onClick={() => setId(p.id)}
                >
                  <Folder size={19} />
                  <span>{p.name}</span>
                  <small>
                    {data.installations.filter((i) => i.projectId === p.id)
                      .length || ""}
                  </small>
                </button>
              ))}
          </div>
          <div className="sidebar-hint">
            项目操作直接作用于本地目录。示例项目位于 SkillHub 数据目录中。
          </div>
        </aside>
        {project ? (
          <section className="card project-detail">
            <div className="project-info">
              <div className="row between">
                <h2 className="row">
                  <Folder size={28} className="text-purple" />
                  {project.name}
                </h2>
                <div className="row">
                  <Button
                    size="icon"
                    variant="ghost"
                    title="编辑项目"
                    onClick={() => {
                      setEditing(project);
                      setAdding(true);
                    }}
                  >
                    <Pencil size={17} />
                  </Button>
                  <Button
                    size="icon"
                    variant="ghost"
                    title="移除项目"
                    onClick={() => setDeleteProject(true)}
                  >
                    <Trash2 size={17} />
                  </Button>
                </div>
              </div>
              <div className="project-path">
                <Folder size={14} />
                <span title={project.path}>本地路径：{project.path}</span>
                <button
                  aria-label="复制项目路径"
                  onClick={() =>
                    api.copyText(project.path).then(() => notify("路径已复制"))
                  }
                >
                  <Copy size={15} />
                </button>
                <button
                  aria-label="打开项目目录"
                  onClick={() => run(() => api.openProject(project.id))}
                >
                  <ExternalLink size={15} />
                </button>
                <span className="separator" />
                <span>已关联渠道：</span>
                <ChannelTags ids={project.channels} />
              </div>
            </div>
            <div className="project-tabs">
              <Tabs
                value={tab}
                onChange={setTab}
                items={[
                  { id: "skills", label: `已应用 Skills（${grouped.length}）` },
                  { id: "history", label: "应用记录" },
                  { id: "rules", label: "项目规范" },
                ]}
              />
              <div className="row">
                <Button
                  size="sm"
                  variant="soft"
                  onClick={() => setTab("rules")}
                >
                  <Sparkles size={16} />
                  生成规范
                </Button>
                <Button
                  variant="default"
                  size="sm"
                  onClick={() => apply([], project.id)}
                >
                  <Play size={16} />
                  应用 Skills
                </Button>
              </div>
            </div>
            {tab === "rules" ? (
              <ProjectRules key={project.id} project={project} />
            ) : tab === "skills" ? (
              <>
                <div className="table-scroll">
                  <table>
                    <thead>
                      <tr>
                        <th>Skill 名称</th>
                        <th>版本</th>
                        <th>应用渠道</th>
                        <th>状态</th>
                        <th>最近更新</th>
                        <th>操作</th>
                      </tr>
                    </thead>
                    <tbody>
                      {grouped.map((g) => (
                        <tr key={g.items[0].skillId}>
                          <td>
                            <b>{g.skill?.name || g.items[0].name}</b>
                          </td>
                          <td>
                            <span className="version">
                              v{g.items[0].version}
                            </span>
                          </td>
                          <td>
                            <ChannelTags
                              ids={g.items.map((i) => i.channelId)}
                            />
                          </td>
                          <td>
                            <Badge status="active">已生效</Badge>
                          </td>
                          <td>{fmt(g.items[0].updatedAt)}</td>
                          <td>
                            <button
                              className="text-link"
                              onClick={() => setRemoving(g.items)}
                            >
                              卸载
                            </button>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
                {!grouped.length && (
                  <Empty
                    title="这个项目还没有 Skills"
                    description="从个人库选择技能，一次应用到多个渠道。"
                    action={
                      <Button
                        variant="default"
                        onClick={() => apply([], project.id)}
                      >
                        <Plus size={17} />
                        应用第一个 Skill
                      </Button>
                    }
                  />
                )}
                <div className="inherited-section">
                  <h3>渠道全局 Skills</h3>
                  <p className="muted">
                    以下技能安装在用户级目录中，实际加载规则由对应渠道决定。
                  </p>
                  {data.installations
                    .filter(
                      (i) =>
                        i.scope === "global" &&
                        project.channels.includes(i.channelId),
                    )
                    .map((i) => (
                      <div className="installation-item" key={i.id}>
                        <b>{i.name}</b>
                        <ChannelTags ids={[i.channelId]} />
                        <span className="version">v{i.version}</span>
                      </div>
                    ))}
                  {!data.installations.some(
                    (i) =>
                      i.scope === "global" &&
                      project.channels.includes(i.channelId),
                  ) && <p className="muted">暂无已记录的全局应用。</p>}
                </div>
              </>
            ) : (
              <div className="project-history">
                {data.tasks
                  .filter(
                    (t) =>
                      t.kind === "apply" &&
                      t.items.some((i) => i.label.includes(project.path)),
                  )
                  .map((t) => (
                    <div className="installation-item" key={t.id}>
                      <FileClock size={19} />
                      <b>{t.title}</b>
                      <Badge status={t.status} />
                      <small>{fmt(t.updatedAt)}</small>
                    </div>
                  ))}
                {!data.tasks.some((t) =>
                  t.items.some((i) => i.label.includes(project.path)),
                ) && <Empty title="暂无应用记录" />}
              </div>
            )}
          </section>
        ) : (
          <Empty
            title="添加第一个项目"
            action={
              <Button onClick={() => setAdding(true)}>
                <Plus size={17} />
                添加项目
              </Button>
            }
          />
        )}
      </div>
      <ProjectDialog
        open={adding}
        project={editing}
        close={() => setAdding(false)}
      />
      <Modal
        open={!!removing}
        onClose={() => setRemoving(null)}
        title="卸载 Skill？"
        description="仅删除 SkillHub 管理且未经修改的文件；如果存在覆盖前备份，将恢复备份。"
      >
        <div className="paths-list">
          {removing?.map((i) => (
            <code key={i.id}>{i.path}</code>
          ))}
        </div>
        <div className="modal-actions">
          <Button onClick={() => setRemoving(null)}>取消</Button>
          <Button variant="danger" onClick={uninstall}>
            确认卸载
          </Button>
        </div>
      </Modal>
      <Modal
        open={deleteProject}
        onClose={() => setDeleteProject(false)}
        title="移除项目？"
        description="只移除管理记录，不删除项目目录。存在安装记录时，需要先卸载 Skills。"
      >
        <p>{project?.name}</p>
        <div className="modal-actions">
          <Button onClick={() => setDeleteProject(false)}>取消</Button>
          <Button
            variant="danger"
            onClick={() =>
              run(async () => {
                await api.deleteProject(project.id);
                setDeleteProject(false);
              }, "项目已移除")
            }
          >
            确认移除
          </Button>
        </div>
      </Modal>
    </div>
  );
}
