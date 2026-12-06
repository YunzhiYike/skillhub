import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { MarkdownView } from "../../components/markdown";
import {
  Folder,
  ChevronRight,
  Star,
  Clock3,
  List,
  Grid2X2,
  Play,
  Pencil,
  X,
  MoreHorizontal,
  Trash2,
  Download,
  Send,
  File,
  ChevronDown,
  Plus,
  Layers,
  Check,
} from "lucide-react";
import { Button } from "../../components/ui/button";
import { CategoryPicker } from "../../components/category-picker";
import { Modal } from "../../components/ui/dialog";
import {
  Badge,
  ChannelTags,
  Empty,
  MainFile,
  PageTitle,
  Select,
  SkillIcon,
  Tabs,
} from "../../components/shared";
import { api } from "../../bridge";
import { useWorkspace } from "../../lib/workspace";
import { fmt, type Skill } from "../../lib/types";
export default function Skills() {
  const { data, apply, edit, run, create, navigate } = useWorkspace();
  const categories = data.categories || [];
  const [tab, setTab] = useState("all");
  const [category, setCategory] = useState("全部 Skills");
  const [source, setSource] = useState("all");
  const [sync, setSync] = useState("all");
  const [sort, setSort] = useState("updated");
  const [grid, setGrid] = useState(false);
  const [selected, setSelected] = useState<string[]>([]);
  const [detailId, setDetailId] = useState<string | null>(null);
  const [detailOpen, setDetailOpen] = useState(true);
  const [detailTab, setDetailTab] = useState("overview");
  const [file, setFile] = useState<string | null>(null);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [moveOpen, setMoveOpen] = useState(false);
  const [categoryOpen, setCategoryOpen] = useState(false);
  const [categoryName, setCategoryName] = useState("");
  const [categoryBusy, setCategoryBusy] = useState(false);
  const [moveCategory, setMoveCategory] = useState("开发工具");
  const filtered = data.skills
    .filter(
      (s) =>
        (tab !== "favorites" || s.favorite) &&
        (tab !== "recent" || !!s.lastUsedAt) &&
        (category === "全部 Skills" || s.category === category) &&
        (source === "all" || s.source === source) &&
        (sync === "all" || s.syncStatus === sync),
    )
    .sort((a, b) =>
      sort === "name"
        ? a.name.localeCompare(b.name)
        : b.updatedAt.localeCompare(a.updatedAt),
    );
  const skill = data.skills.find((s) => s.id === detailId) || filtered[0];
  const installs = data.installations.filter((i) => i.skillId === skill?.id);
  const versions = useQuery({
    queryKey: ["versions", skill?.id, skill?.hash],
    queryFn: () => api.versions(skill!.id),
    enabled: !!skill && detailTab === "versions",
  });
  function choose(s: Skill) {
    setDetailId(s.id);
    setDetailOpen(true);
    setFile(null);
  }
  function toggle(id: string) {
    setSelected(
      selected.includes(id)
        ? selected.filter((x) => x !== id)
        : [...selected, id],
    );
  }
  async function remove() {
    const result = await run(async () => {
      await api.deleteSkills(selected);
      return true;
    }, "已从本地个人库删除，云端副本保留");
    if (result) {
      setSelected([]);
      setDeleteOpen(false);
    }
  }
  async function move() {
    const result = await run(async () => {
      for (const id of selected) {
        const s = data.skills.find((s) => s.id === id);
        if (s) await api.saveSkill({ ...s, category: moveCategory });
      }
      return true;
    }, "已更新分类");
    if (result) setMoveOpen(false);
  }
  async function createCategory() {
    setCategoryBusy(true);
    const saved = await run(
      () => api.createCategory(categoryName),
      "分类已创建",
    );
    setCategoryBusy(false);
    if (saved) {
      setCategory(saved);
      setCategoryName("");
      setCategoryOpen(false);
    }
  }
  return (
    <div className="page skills-page">
      <PageTitle
        title="我的 Skills"
        description="管理个人技能库，并将 Skills 应用到项目或渠道全局。"
      />
      <Tabs
        value={tab}
        onChange={setTab}
        items={[
          { id: "all", label: "全部 Skills", count: data.skills.length },
          {
            id: "favorites",
            label: "收藏",
            count: data.skills.filter((s) => s.favorite).length,
            icon: <Star size={17} />,
          },
          { id: "recent", label: "最近使用", icon: <Clock3 size={17} /> },
        ]}
      />
      <div className="library-toolbar">
        <Select
          label="分类"
          value={category}
          onChange={setCategory}
          options={[
            { value: "全部 Skills", label: "分类　全部分类" },
            ...categories.map((c) => ({ value: c, label: c })),
          ]}
        />
        <Select
          label="来源"
          value={source}
          onChange={setSource}
          options={[
            { value: "all", label: "来源　全部来源" },
            { value: "personal", label: "自己创建" },
            { value: "import", label: "文件导入" },
            { value: "marketplace", label: "技能广场" },
            { value: "starter", label: "入门示例" },
          ]}
        />
        <Select
          label="同步状态"
          value={sync}
          onChange={setSync}
          options={[
            { value: "all", label: "同步　全部状态" },
            { value: "synced", label: "已同步" },
            { value: "pending", label: "待同步" },
            { value: "conflict", label: "同步冲突" },
          ]}
        />
        <span className="spacer" />
        <div className="view-switch">
          <button
            aria-label="列表视图"
            className={!grid ? "active" : ""}
            onClick={() => setGrid(false)}
          >
            <List size={18} />
          </button>
          <button
            aria-label="卡片视图"
            className={grid ? "active" : ""}
            onClick={() => setGrid(true)}
          >
            <Grid2X2 size={17} />
          </button>
        </div>
        <Select
          label="排序"
          value={sort}
          onChange={setSort}
          options={[
            { value: "updated", label: "更新时间 ↓" },
            { value: "name", label: "名称 A–Z" },
          ]}
        />
      </div>
      <div
        className={`library-layout ${detailOpen && skill ? "" : "no-detail"}`}
      >
        <aside className="category-tree">
          <button
            className={category === "全部 Skills" ? "active" : ""}
            onClick={() => setCategory("全部 Skills")}
          >
            <Folder size={18} />
            <b>全部 Skills</b>
            <span>{data.skills.length}</span>
          </button>
          {categories.map((c) => (
            <button
              className={category === c ? "active" : ""}
              key={c}
              onClick={() => setCategory(c)}
            >
              <ChevronRight size={13} />
              <Folder size={16} />
              {c}
              <span>{data.skills.filter((s) => s.category === c).length}</span>
            </button>
          ))}
          <button className="text-purple category-create" onClick={create}>
            <Plus size={18} />
            新建 Skill
          </button>
          <button
            className="text-purple category-create"
            onClick={() => setCategoryOpen(true)}
          >
            <Plus size={18} />
            新建分类
          </button>
        </aside>
        <div className="library-list">
          {grid ? (
            <div className="library-cards">
              {filtered.map((s) => (
                <button
                  key={s.id}
                  className={`card mini-skill ${skill?.id === s.id ? "selected" : ""}`}
                  onClick={() => choose(s)}
                >
                  <SkillIcon name={s.name} />
                  <b>{s.name}</b>
                  <p>{s.description}</p>
                  <div className="row between">
                    <span className="version">v{s.version}</span>
                    <Badge status={s.syncStatus} />
                  </div>
                </button>
              ))}
            </div>
          ) : (
            <div className="table-scroll">
              <table className="skill-table">
                <thead>
                  <tr>
                    <th className="check-cell">
                      <input
                        type="checkbox"
                        aria-label="全选 Skills"
                        checked={
                          filtered.length > 0 &&
                          filtered.every((s) => selected.includes(s.id))
                        }
                        onChange={(e) =>
                          setSelected(
                            e.target.checked ? filtered.map((s) => s.id) : [],
                          )
                        }
                      />
                    </th>
                    <th>技能名称</th>
                    <th>版本</th>
                    <th>应用范围</th>
                    <th>同步状态</th>
                    <th>更新时间 ↓</th>
                    <th />
                  </tr>
                </thead>
                <tbody>
                  {filtered.map((s) => (
                    <tr
                      key={s.id}
                      className={`${selected.includes(s.id) ? "checked" : ""} ${skill?.id === s.id && detailOpen ? "focused" : ""}`}
                      onClick={() => choose(s)}
                    >
                      <td
                        className="check-cell"
                        onClick={(e) => e.stopPropagation()}
                      >
                        <input
                          type="checkbox"
                          aria-label={`选择 ${s.name}`}
                          checked={selected.includes(s.id)}
                          onChange={() => toggle(s.id)}
                        />
                      </td>
                      <td>
                        <div className="row skill-name">
                          <b>{s.name}</b>
                          <button
                            className={`star-button ${s.favorite ? "favorite" : ""}`}
                            aria-label={`收藏 ${s.name}`}
                            onClick={(e) => {
                              e.stopPropagation();
                              run(() => api.favorite(s.id, !s.favorite));
                            }}
                          >
                            <Star
                              size={15}
                              fill={s.favorite ? "currentColor" : "none"}
                            />
                          </button>
                        </div>
                        <p className="cell-description">{s.description}</p>
                      </td>
                      <td>
                        <span className="version">v{s.version}</span>
                      </td>
                      <td>
                        <ChannelTags ids={s.channels} />
                        <small className="row muted">
                          <Folder size={12} />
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
                        </small>
                      </td>
                      <td>
                        <Badge status={s.syncStatus} />
                      </td>
                      <td>
                        <small>{fmt(s.updatedAt)}</small>
                      </td>
                      <td>
                        <Button
                          size="icon"
                          variant="ghost"
                          aria-label={`编辑 ${s.name}`}
                          onClick={(e) => {
                            e.stopPropagation();
                            edit(s);
                          }}
                        >
                          <MoreHorizontal size={17} />
                        </Button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
          {!filtered.length && (
            <Empty
              title="没有符合条件的 Skills"
              description="调整筛选条件，或创建一个新的 AI 技能。"
              action={
                <Button onClick={create}>
                  <Plus size={16} />
                  新建 Skill
                </Button>
              }
            />
          )}
          {selected.length > 0 && (
            <div className="batch-bar">
              <input
                type="checkbox"
                checked
                onChange={() => setSelected([])}
                aria-label="取消全部选择"
              />
              <b>选中 {selected.length} 项</b>
              <span className="separator" />
              <Button size="sm" onClick={() => apply(selected)}>
                <Play size={16} />
                应用
                <ChevronDown size={13} />
              </Button>
              <Button size="sm" onClick={() => setMoveOpen(true)}>
                <Folder size={16} />
                移动
              </Button>
              <Button
                size="sm"
                variant="danger"
                onClick={() => setDeleteOpen(true)}
              >
                <Trash2 size={15} />
                删除
              </Button>
            </div>
          )}
        </div>
        {detailOpen && skill && (
          <aside className="detail-panel skill-detail">
            <div className="row between">
              <div className="row">
                <SkillIcon name={skill.name} />
                <div>
                  <h2>
                    {skill.name}{" "}
                    {skill.favorite && (
                      <Star
                        size={17}
                        className="favorite"
                        fill="currentColor"
                      />
                    )}
                  </h2>
                  <span className="version">v{skill.version}</span>
                </div>
              </div>
              <Button
                size="icon"
                variant="ghost"
                onClick={() => setDetailOpen(false)}
                aria-label="关闭详情"
              >
                <X size={18} />
              </Button>
            </div>
            <p className="detail-description">{skill.description}</p>
            <div className="detail-actions">
              <Button variant="default" onClick={() => apply([skill.id])}>
                <Play size={16} />
                应用到项目
              </Button>
              <Button
                onClick={() =>
                  apply([skill.id], undefined, undefined, "global")
                }
              >
                <Layers size={16} />
                应用到渠道全局
              </Button>
              <Button onClick={() => edit(skill)}>
                <Pencil size={16} />
                编辑
              </Button>
              <Button
                onClick={() => run(() => api.export(skill.id), "Skill 已导出")}
              >
                <Download size={16} />
                导出
              </Button>
            </div>
            <Tabs
              value={detailTab}
              onChange={(v) => {
                setDetailTab(v);
                setFile(null);
              }}
              items={[
                { id: "overview", label: "概览" },
                { id: "files", label: "文件" },
                { id: "versions", label: "版本" },
                { id: "installs", label: "应用记录" },
              ]}
            />
            <div className="detail-scroll">
              {detailTab === "overview" && (
                <div className="markdown">
                  <MarkdownView files={skill.files}>
                    {skill.files
                      .find((f) => f.path === "SKILL.md")
                      ?.content.replace(/^---\n[\s\S]*?\n---\n?/, "") || ""}
                  </MarkdownView>
                </div>
              )}
              {detailTab === "files" && (
                <>
                  <div className="file-tree">
                    <div>
                      <ChevronDown size={15} />
                      <Folder size={18} />
                      <b>{skill.name}/</b>
                    </div>
                    {skill.files.map((f) => (
                      <button
                        key={f.path}
                        className={file === f.path ? "active" : ""}
                        onClick={() => setFile(f.path)}
                      >
                        <File size={15} />
                        <span>{f.path}</span>
                        <small>
                          {(
                            new TextEncoder().encode(f.content).length / 1024
                          ).toFixed(1)}{" "}
                          KB
                        </small>
                      </button>
                    ))}
                  </div>
                  {file && (
                    <pre className="file-preview">
                      {skill.files.find((f) => f.path === file)?.encoding
                        ? "二进制附件，导出后查看"
                        : skill.files.find((f) => f.path === file)?.content}
                    </pre>
                  )}
                </>
              )}
              {detailTab === "versions" && (
                <div className="version-list">
                  {versions.data?.map((v) => (
                    <div key={v.hash}>
                      <span className="timeline-dot" />
                      <div>
                        <b>v{v.version}</b>
                        <small>{fmt(v.updatedAt)}</small>
                        <p>{v.changeNote || "保存技能内容"}</p>
                        {v.hash === skill.hash ? (
                          <Badge status="synced">当前版本</Badge>
                        ) : (
                          <Button
                            size="sm"
                            onClick={() =>
                              edit({ ...v, cloudRevision: skill.cloudRevision })
                            }
                          >
                            在编辑器中恢复
                          </Button>
                        )}
                      </div>
                    </div>
                  ))}
                </div>
              )}
              {detailTab === "installs" && (
                <>
                  {installs.map((i) => (
                    <div className="installation-item" key={i.id}>
                      <b>
                        {data.projects.find((p) => p.id === i.projectId)
                          ?.name || "渠道全局"}{" "}
                        · {i.channelId}
                      </b>
                      <small title={i.path}>{i.path}</small>
                      <span className="version">v{i.version}</span>
                    </div>
                  ))}
                  {!installs.length && (
                    <Empty
                      title="尚未应用"
                      description="选择项目或渠道全局，开始使用这个技能。"
                    />
                  )}
                </>
              )}
            </div>
            <div className="detail-footer">
              <Button
                variant="soft"
                onClick={() => {
                  navigate("publications");
                }}
              >
                <Send size={16} />
                管理发布
              </Button>
            </div>
          </aside>
        )}
      </div>
      <Modal
        open={deleteOpen}
        onClose={() => setDeleteOpen(false)}
        title="删除所选 Skills？"
        description="仅从本地个人库移除，云端副本保留。存在应用位置的技能需要先卸载。"
      >
        <p>
          将删除 {selected.length} 个 Skills。文件版本记录会保留在本地数据目录。
        </p>
        <div className="modal-actions">
          <Button onClick={() => setDeleteOpen(false)}>取消</Button>
          <Button variant="danger" onClick={remove}>
            确认删除
          </Button>
        </div>
      </Modal>
      <Modal
        open={categoryOpen}
        onClose={() => setCategoryOpen(false)}
        title="新建分类"
        description="给你的技能分门别类，支持中文名称。"
      >
        <form
          onSubmit={(e) => {
            e.preventDefault();
            void createCategory();
          }}
        >
          <div className="field">
            <label htmlFor="category-name">分类名称</label>
            <input
              id="category-name"
              placeholder="例如：日常办公"
              value={categoryName}
              onChange={(e) => setCategoryName(e.target.value)}
              maxLength={64}
              autoFocus
            />
            <small>最多 32 个字符，创建后即可用于 Skills 分类。</small>
          </div>
          <div className="modal-actions">
            <Button type="button" onClick={() => setCategoryOpen(false)}>
              取消
            </Button>
            <Button
              variant="default"
              disabled={!categoryName.trim() || categoryBusy}
            >
              创建分类
            </Button>
          </div>
        </form>
      </Modal>
      <Modal
        open={moveOpen}
        onClose={() => setMoveOpen(false)}
        title="移动到分类"
      >
        <div className="field">
          <label>目标分类</label>
          <CategoryPicker
            label="目标分类"
            value={moveCategory}
            onChange={setMoveCategory}
          />
        </div>
        <div className="modal-actions">
          <Button onClick={() => setMoveOpen(false)}>取消</Button>
          <Button variant="default" onClick={move}>
            移动 {selected.length} 项
          </Button>
        </div>
      </Modal>
    </div>
  );
}
