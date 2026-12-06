import { lazy, Suspense, useEffect, useState } from "react";
import { MarkdownView } from "../../components/markdown";
import {
  Save,
  CloudUpload,
  Folder,
  FileText,
  Plus,
  Trash2,
  ChevronDown,
  ChevronRight,
  X,
  CheckCircle,
  Cloud,
  Info,
  Layers,
} from "lucide-react";
import { CategoryPicker } from "../../components/category-picker";
import { Button } from "../../components/ui/button";
import { Modal } from "../../components/ui/dialog";
import { Empty, SkillIcon, Tabs } from "../../components/shared";
import { useWorkspace } from "../../lib/workspace";
import { api } from "../../bridge";
import { type Skill, type SkillFile } from "../../lib/types";
const CodeEditor = lazy(() => import("./CodeEditor"));
export default function SkillEditor({
  skill,
  onSaved,
  onDirty,
}: {
  skill: Skill;
  onSaved: (s: Skill) => void;
  onDirty: (dirty: boolean) => void;
}) {
  const { run, navigate, data } = useWorkspace();
  const [draft, setDraft] = useState<Skill>(structuredClone(skill));
  const [active, setActive] = useState("SKILL.md");
  const [tab, setTab] = useState("preview");
  const [addOpen, setAddOpen] = useState(false);
  const [newPath, setNewPath] = useState("");
  const [versionOpen, setVersionOpen] = useState(false);
  const [version, setVersion] = useState(skill.version);
  const [note, setNote] = useState("");
  const [busy, setBusy] = useState(false);
  const [deletePath, setDeletePath] = useState("");
  useEffect(() => {
    setDraft(structuredClone(skill));
    setVersion(skill.version);
  }, [skill.id, skill.hash]);
  const dirty = JSON.stringify(draft) !== JSON.stringify(skill);
  useEffect(() => {
    onDirty(dirty);
  }, [dirty, onDirty]);
  const file = draft.files.find((f) => f.path === active) || draft.files[0];
  function update(part: Partial<Skill>) {
    setDraft({ ...draft, ...part });
  }
  function content(text: string) {
    update({
      files: draft.files.map((f) =>
        f.path === file.path ? { ...f, content: text } : f,
      ),
    });
  }
  async function save(newVersion = false) {
    setBusy(true);
    const saved = await run(
      () =>
        api.saveSkill(
          newVersion ? { ...draft, version, changeNote: note } : draft,
        ),
      newVersion ? "新版本已保存" : "草稿已保存",
    );
    setBusy(false);
    if (saved) {
      onSaved(saved);
      setVersionOpen(false);
    }
  }
  function addFile() {
    if (
      !newPath ||
      newPath.startsWith("/") ||
      newPath.includes("..") ||
      newPath.includes("\\") ||
      draft.files.some((f) => f.path === newPath)
    )
      return;
    update({ files: [...draft.files, { path: newPath, content: "" }] });
    setActive(newPath);
    setNewPath("");
    setAddOpen(false);
  }
  return (
    <div className="editor-page">
      <div className="breadcrumbs">
        <button onClick={() => navigate("skills")}>我的 Skills</button>
        <span>/</span>
        <span>{draft.name}</span>
        <span>/</span>
        <b>编辑</b>
      </div>
      <div className="editor-heading">
        <div className="row">
          <SkillIcon name={draft.name} />
          <div>
            <h2>
              {draft.name} {dirty && <span className="unsaved">未保存</span>}
            </h2>
            <p>{draft.description}</p>
          </div>
        </div>
        <div className="row">
          <Button disabled={busy || !dirty} onClick={() => save()}>
            <Save size={17} />
            保存草稿
          </Button>
          <Button
            variant="default"
            disabled={busy}
            onClick={() => {
              setVersion(draft.version);
              setVersionOpen(true);
            }}
          >
            <CloudUpload size={18} />
            保存新版本
          </Button>
        </div>
      </div>
      <div className="editor-workspace">
        <aside className="editor-files">
          <div className="row between">
            <h4>文件</h4>
            <div className="row">
              <Button
                size="icon"
                variant="ghost"
                aria-label="新建文件"
                onClick={() => setAddOpen(true)}
              >
                <Plus size={17} />
              </Button>
              <Button
                size="icon"
                variant="ghost"
                aria-label="删除当前文件"
                disabled={file?.path === "SKILL.md"}
                onClick={() => setDeletePath(file.path)}
              >
                <Trash2 size={15} />
              </Button>
            </div>
          </div>
          <div className="editor-root">
            <ChevronDown size={14} />
            <Folder size={17} />
            {draft.name}
          </div>
          <FileTree
            files={draft.files}
            active={file.path}
            onSelect={setActive}
          />
        </aside>
        <section className="editor-code">
          <div className="editor-file-tabs">
            {draft.files
              .filter((f) => f.path === active || f.path === "SKILL.md")
              .map((f) => (
                <button
                  key={f.path}
                  className={file.path === f.path ? "active" : ""}
                  onClick={() => setActive(f.path)}
                >
                  {f.path.split("/").at(-1)}
                  {file.path === f.path && <span>×</span>}
                </button>
              ))}
          </div>
          <div className="editor-monaco">
            {file.encoding ? (
              <Empty
                title="二进制附件"
                description="文件会完整保留，导出后可使用相应应用查看。"
              />
            ) : (
              <Suspense
                fallback={
                  <div className="code-loading">正在加载本地编辑器…</div>
                }
              >
                <CodeEditor
                  path={`${draft.id}/${file.path}`}
                  value={file.content}
                  onChange={content}
                  dark={document.documentElement.dataset.theme === "dark"}
                />
              </Suspense>
            )}
          </div>
        </section>
        <section className="editor-right">
          <Tabs
            value={tab}
            onChange={setTab}
            items={[
              { id: "preview", label: "预览" },
              { id: "info", label: "基本信息" },
              { id: "versions", label: "版本管理" },
            ]}
          />
          {tab === "preview" ? (
            <div className="editor-preview-layout">
              <div className="markdown editor-preview">
                <MarkdownView files={draft.files}>
                  {(file.path.endsWith(".md")
                    ? file.content
                    : draft.files.find((f) => f.path === "SKILL.md")?.content ||
                      ""
                  ).replace(/^---\r?\n[\s\S]*?\r?\n---\r?\n?/, "")}
                </MarkdownView>
              </div>
              <div className="editor-metadata">
                <Metadata draft={draft} update={update} />
              </div>
            </div>
          ) : tab === "info" ? (
            <div className="editor-metadata full">
              <Metadata draft={draft} update={update} />
              <div className="field">
                <label>兼容渠道</label>
                <div className="skill-picker">
                  {data.channels.map((c) => (
                    <label className="check-chip" key={c.id}>
                      <input
                        type="checkbox"
                        checked={draft.channels.includes(c.id)}
                        onChange={() =>
                          update({
                            channels: draft.channels.includes(c.id)
                              ? draft.channels.filter((x) => x !== c.id)
                              : [...draft.channels, c.id],
                          })
                        }
                      />
                      {c.name}
                    </label>
                  ))}
                </div>
              </div>
            </div>
          ) : (
            <div className="editor-metadata full">
              <h3>当前编辑版本 v{draft.version}</h3>
              <p className="muted">
                保存草稿会保留本地历史，公开发布的版本不会随草稿改变。
              </p>
              <div className="alert alert-info">
                <Info size={18} />
                新版本保存后，可在“我的发布”中提交审核。
              </div>
              <Button onClick={() => setVersionOpen(true)}>
                <Layers size={17} />
                保存新的版本快照
              </Button>
            </div>
          )}
        </section>
      </div>
      <div className="editor-status">
        <span>
          <CheckCircle size={17} className="text-green" />
          包含 SKILL.md
        </span>
        <span>{draft.files.length} 个文件</span>
        <span>
          当前状态：
          <b className={dirty ? "text-amber" : "text-green"}>
            {dirty ? "未保存（有修改）" : "已保存"}
          </b>
        </span>
        <span className="spacer" />
        <span>
          <Cloud size={17} />
          {skill.syncStatus === "synced" ? "已同步到云端" : "本地版本 · 待同步"}
        </span>
      </div>
      <Modal
        open={addOpen}
        onClose={() => setAddOpen(false)}
        title="新建文件"
        description="可以使用相对路径创建子目录，例如 references/guide.md。"
      >
        <div className="field">
          <label>文件路径</label>
          <input
            value={newPath}
            onChange={(e) => setNewPath(e.target.value)}
            placeholder="references/guide.md"
            autoFocus
          />
        </div>
        <div className="modal-actions">
          <Button onClick={() => setAddOpen(false)}>取消</Button>
          <Button
            variant="default"
            onClick={addFile}
            disabled={!newPath || draft.files.some((f) => f.path === newPath)}
          >
            创建文件
          </Button>
        </div>
      </Modal>
      <Modal
        open={versionOpen}
        onClose={() => setVersionOpen(false)}
        title="保存新版本"
      >
        <div className="field">
          <label>版本号</label>
          <input
            value={version}
            onChange={(e) => setVersion(e.target.value)}
            placeholder="例如 1.5.0"
          />
        </div>
        <div className="field">
          <label>变更说明</label>
          <textarea
            rows={4}
            value={note}
            onChange={(e) => setNote(e.target.value)}
            placeholder="描述本次更新的内容"
          />
        </div>
        <div className="modal-actions">
          <Button onClick={() => setVersionOpen(false)}>取消</Button>
          <Button
            variant="default"
            disabled={busy || !version || version === skill.version}
            onClick={() => save(true)}
          >
            保存新版本
          </Button>
        </div>
        {version === skill.version && (
          <small className="muted">请填写与当前版本不同的版本号。</small>
        )}
      </Modal>
      <Modal
        open={!!deletePath}
        onClose={() => setDeletePath("")}
        title="删除文件？"
      >
        <p>{deletePath}</p>
        <div className="modal-actions">
          <Button onClick={() => setDeletePath("")}>取消</Button>
          <Button
            variant="danger"
            onClick={() => {
              update({
                files: draft.files.filter((f) => f.path !== deletePath),
              });
              setActive("SKILL.md");
              setDeletePath("");
            }}
          >
            确认删除
          </Button>
        </div>
      </Modal>
    </div>
  );
}
function Metadata({
  draft,
  update,
}: {
  draft: Skill;
  update: (p: Partial<Skill>) => void;
}) {
  return (
    <>
      <div className="field">
        <label>
          Skill 名称 <em>*</em>
        </label>
        <input
          value={draft.name}
          onChange={(e) => update({ name: e.target.value })}
        />
      </div>
      <div className="field">
        <label>
          描述 <em>*</em>
        </label>
        <textarea
          value={draft.description}
          onChange={(e) => update({ description: e.target.value })}
          rows={3}
        />
      </div>
      <div className="field">
        <label>
          分类 <em>*</em>
        </label>
        <CategoryPicker
          value={draft.category}
          onChange={(category) => update({ category })}
        />
      </div>
      <div className="field">
        <label>标签</label>
        <div className="tag-list">
          {draft.tags.map((t) => (
            <span key={t}>
              {t}
              <button
                aria-label={`移除标签 ${t}`}
                onClick={() =>
                  update({ tags: draft.tags.filter((x) => x !== t) })
                }
              >
                ×
              </button>
            </span>
          ))}
        </div>
        <input
          placeholder="输入标签后按回车"
          onKeyDown={(e) => {
            if (e.key === "Enter") {
              const v = e.currentTarget.value.trim();
              if (v && !draft.tags.includes(v))
                update({ tags: [...draft.tags, v] });
              e.currentTarget.value = "";
            }
          }}
        />
      </div>
      <div className="field">
        <label>版本号</label>
        <input
          value={draft.version}
          onChange={(e) => update({ version: e.target.value })}
        />
      </div>
      <div className="field">
        <label>变更说明</label>
        <textarea
          rows={3}
          value={draft.changeNote}
          onChange={(e) => update({ changeNote: e.target.value })}
        />
      </div>
    </>
  );
}
function FileTree({
  files,
  active,
  onSelect,
}: {
  files: SkillFile[];
  active: string;
  onSelect: (s: string) => void;
}) {
  const roots = [...new Set(files.map((f) => f.path.split("/")[0]))];
  return (
    <div className="editor-tree">
      {roots.map((root) => {
        const children = files.filter((f) => f.path.startsWith(`${root}/`));
        return children.length ? (
          <details key={root} open>
            <summary>
              <Folder size={16} />
              {root}
            </summary>
            {children.map((f) => (
              <button
                key={f.path}
                className={active === f.path ? "active" : ""}
                onClick={() => onSelect(f.path)}
              >
                <FileText size={15} />
                {f.path.slice(root.length + 1)}
              </button>
            ))}
          </details>
        ) : (
          <button
            key={root}
            className={active === root ? "active" : ""}
            onClick={() => onSelect(root)}
          >
            <FileText size={15} />
            {root}
          </button>
        );
      })}
    </div>
  );
}
