import { useEffect, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import {
  Folder,
  FolderOpen,
  Search,
  Info,
  Upload,
  FileArchive,
  Plus,
  ArrowLeft,
  Play,
  LoaderCircle,
  Check,
  X,
} from "lucide-react";
import { Modal } from "./ui/dialog";
import { Button } from "./ui/button";
import { Badge, ChannelIcon, SkillIcon, TaskCard, Tabs, Empty } from "./shared";
import { useWorkspace } from "../lib/workspace";
import { api } from "../bridge";
import type { ApplyRequest, Project } from "../lib/types";
import { newSkill } from "../lib/types";
import { CategoryPicker } from "./category-picker";
import { OnFileDrop, OnFileDropOff } from "../../wailsjs/runtime/runtime";

const toggle = (values: string[], id: string) =>
  values.includes(id) ? values.filter((x) => x !== id) : [...values, id];
export interface ApplyOptions {
  ids?: string[];
  projectId?: string;
  channelId?: string;
  scope?: "project" | "global";
}
export function ApplyDialog({
  options,
  close,
}: {
  options: ApplyOptions | null;
  close: () => void;
}) {
  const { data, run, showTasks } = useWorkspace();
  const [request, setRequest] = useState<ApplyRequest>({
    skillIds: [],
    projectIds: [],
    channelIds: [],
    scope: "project",
    overwrite: false,
  });
  const [step, setStep] = useState(0);
  const [search, setSearch] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    if (options) {
      setRequest({
        skillIds: options.ids || [],
        projectIds: options.projectId ? [options.projectId] : [],
        channelIds: options.channelId
          ? [options.channelId]
          : ["codex", "cursor", "claude"],
        scope: options.scope || "project",
        overwrite: false,
      });
      setStep(0);
    }
  }, [options]);
  const valid =
    request.skillIds.length > 0 &&
    request.channelIds.length > 0 &&
    (request.scope === "global" || request.projectIds.length > 0);
  const plan = useQuery({
    queryKey: ["plan", request],
    queryFn: () => api.plan(request),
    enabled: !!options && step === 1 && valid,
    retry: false,
  });
  const targets =
    request.skillIds.length *
    request.channelIds.length *
    (request.scope === "global" ? 1 : request.projectIds.length);
  const conflicts =
    plan.data?.filter((t) => t.status === "conflict").length || 0;
  async function submit() {
    setBusy(true);
    const result = await run(() => api.apply(request), "应用任务已加入队列");
    setBusy(false);
    if (result) {
      close();
      showTasks();
    }
  }
  return (
    <Modal
      open={!!options}
      onClose={close}
      title={step ? "确认应用计划" : "应用 Skills"}
      description="选择应用范围、目标项目与渠道，将 Skills 应用到指定位置。"
      wide
    >
      {step === 0 ? (
        <>
          <div className="field">
            <label>
              选择 Skills{" "}
              <span className="muted">
                （已选 {request.skillIds.length} 个）
              </span>
            </label>
            <div className="skill-picker">
              {data.skills.map((s) => (
                <label
                  className={`check-chip ${request.skillIds.includes(s.id) ? "selected" : ""}`}
                  key={s.id}
                >
                  <input
                    type="checkbox"
                    checked={request.skillIds.includes(s.id)}
                    onChange={() =>
                      setRequest({
                        ...request,
                        skillIds: toggle(request.skillIds, s.id),
                      })
                    }
                  />
                  <span>{s.name}</span>
                  <small>v{s.version}</small>
                </label>
              ))}
            </div>
          </div>
          <div className="scope-options">
            <label className={request.scope === "project" ? "selected" : ""}>
              <input
                type="radio"
                name="scope"
                checked={request.scope === "project"}
                onChange={() => setRequest({ ...request, scope: "project" })}
              />
              <span>
                <b>项目范围</b>
                <small>应用到选中的一个或多个项目（推荐）</small>
              </span>
            </label>
            <label className={request.scope === "global" ? "selected" : ""}>
              <input
                type="radio"
                name="scope"
                checked={request.scope === "global"}
                onChange={() => setRequest({ ...request, scope: "global" })}
              />
              <span>
                <b>渠道全局</b>
                <small>安装到用户级目录，并设置每次新会话的技能加载</small>
              </span>
            </label>
          </div>
          <div className="target-grid">
            {request.scope === "project" && (
              <div className="picker-panel">
                <h4>
                  选择项目（{request.projectIds.length}/{data.projects.length}）
                </h4>
                <div className="input-icon">
                  <Search size={15} />
                  <input
                    placeholder="搜索项目名…"
                    value={search}
                    onChange={(e) => setSearch(e.target.value)}
                  />
                </div>
                <div className="picker-list">
                  {data.projects
                    .filter((p) => p.name.includes(search))
                    .map((p) => (
                      <label key={p.id} title={p.path}>
                        <input
                          type="checkbox"
                          checked={request.projectIds.includes(p.id)}
                          onChange={() =>
                            setRequest({
                              ...request,
                              projectIds: toggle(request.projectIds, p.id),
                            })
                          }
                        />
                        <Folder size={18} />
                        <span>{p.name}</span>
                      </label>
                    ))}
                  {!data.projects.length && (
                    <p className="muted">请先添加一个本地项目</p>
                  )}
                </div>
              </div>
            )}
            <div className="picker-panel">
              <h4>
                选择渠道（{request.channelIds.length}/{data.channels.length}）
              </h4>
              <div className="picker-list">
                {data.channels.map((c) => {
                  const unsupported =
                    request.scope === "project" ? !c.projectDir : !c.path;
                  return (
                    <label key={c.id} className={unsupported ? "disabled" : ""}>
                      <input
                        type="checkbox"
                        disabled={unsupported}
                        checked={request.channelIds.includes(c.id)}
                        onChange={() =>
                          setRequest({
                            ...request,
                            channelIds: toggle(request.channelIds, c.id),
                          })
                        }
                      />
                      <ChannelIcon id={c.id} />
                      <span>{c.name}</span>
                      {unsupported && <small>需配置</small>}
                    </label>
                  );
                })}
              </div>
            </div>
          </div>
        </>
      ) : (
        <div className="plan-list">
          {plan.isFetching ? (
            <div className="empty">
              <LoaderCircle className="spin" />
              正在检查目标目录…
            </div>
          ) : plan.error ? (
            <div className="alert alert-error">{plan.error.message}</div>
          ) : (
            plan.data?.map((p, i) => (
              <div className="plan-item" key={i}>
                <div>
                  <b>
                    {p.skillName} <span className="muted">→ {p.channelId}</span>
                  </b>
                  <small title={p.path}>{p.path}</small>
                  {p.reason && <small>{p.reason}</small>}
                  {p.startupNote && <small>{p.startupNote}</small>}
                  {p.startupFile && (
                    <small title={p.startupFile}>
                      启动规则：{p.startupFile}
                    </small>
                  )}
                </div>
                <Badge status={p.status} />
              </div>
            ))
          )}
          {conflicts > 0 && (
            <label className="overwrite-confirm">
              <input
                type="checkbox"
                checked={request.overwrite}
                onChange={(e) =>
                  setRequest({ ...request, overwrite: e.target.checked })
                }
              />
              我确认覆盖 {conflicts} 个已存在的目录，SkillHub 将保留备份
            </label>
          )}
        </div>
      )}
      <div className="alert alert-info">
        <Info size={19} />
        <div>
          <b>
            将 {request.skillIds.length} 个 Skills 应用到 {targets} 个位置
          </b>
          <small>
            {request.scope === "project"
              ? `${request.projectIds.length} 个项目 × `
              : "渠道全局 · "}
            {request.channelIds.length} 个渠道；不兼容的位置会单独报告。
          </small>
        </div>
      </div>
      <div className="modal-actions">
        {step === 1 && (
          <Button onClick={() => setStep(0)}>
            <ArrowLeft size={16} />
            上一步
          </Button>
        )}
        <span className="spacer" />
        <Button onClick={close}>取消</Button>
        {step === 0 ? (
          <Button
            variant="default"
            disabled={!valid}
            onClick={() => setStep(1)}
          >
            检查应用计划
          </Button>
        ) : (
          <Button
            variant="default"
            disabled={busy || !plan.data || (!!conflicts && !request.overwrite)}
            onClick={submit}
          >
            {busy ? (
              <LoaderCircle size={16} className="spin" />
            ) : (
              <Play size={16} />
            )}
            确认应用
          </Button>
        )}
      </div>
    </Modal>
  );
}

const skillSchema = z.object({
  name: z
    .string()
    .trim()
    .regex(
      /^([\p{L}\p{N}\p{S}]|[#*]\uFE0F?\u20E3)([\p{L}\p{N}\p{M}\p{S}_\u200D\u{E0020}-\u{E007F}-]|[#*]\uFE0F?\u20E3)*$/u,
      "支持中文、字母、数字、emoji、连字符和下划线",
    )
    .refine(
      (name) => !/[<>:"/\\|?]/u.test(name),
      "名称不能包含路径分隔符或文件名保留字符",
    )
    .refine((name) => Array.from(name).length <= 64, "名称最多 64 个字符"),
  description: z.string().min(1, "请填写技能描述"),
  category: z.string(),
});
export function CreateDialog({
  open,
  close,
}: {
  open: boolean;
  close: () => void;
}) {
  const { run, edit } = useWorkspace();
  const form = useForm<z.infer<typeof skillSchema>>({
    resolver: zodResolver(skillSchema),
    defaultValues: { name: "", description: "", category: "开发工具" },
  });
  async function submit(values: z.infer<typeof skillSchema>) {
    const s = newSkill();
    Object.assign(s, values);
    s.files[0].content = `---\nname: ${JSON.stringify(s.name)}\ndescription: ${JSON.stringify(s.description)}\n---\n\n# ${s.name}\n\n${s.description}\n\n## 使用方式\n\n请在这里完善技能说明。\n`;
    const saved = await run(() => api.saveSkill(s), "Skill 已创建");
    if (saved) {
      form.reset();
      close();
      edit(saved);
    }
  }
  return (
    <Modal
      open={open}
      onClose={close}
      title="新建 Skill"
      description="创建一个属于你的 AI 技能，随后在编辑器中完善文件。"
    >
      <form onSubmit={form.handleSubmit(submit)}>
        <div className="field">
          <label htmlFor="create-name">
            Skill 名称 <em>*</em>
          </label>
          <input
            id="create-name"
            placeholder="例如：🚀代码评审 或 AI助手🤖"
            {...form.register("name")}
          />
          {form.formState.errors.name && (
            <small className="text-red">
              {form.formState.errors.name.message}
            </small>
          )}
        </div>
        <div className="field">
          <label htmlFor="create-description">
            技能描述 <em>*</em>
          </label>
          <textarea
            id="create-description"
            placeholder="这个 Skill 能帮助你完成什么？"
            rows={3}
            {...form.register("description")}
          />
          {form.formState.errors.description && (
            <small className="text-red">
              {form.formState.errors.description.message}
            </small>
          )}
        </div>
        <div className="field">
          <label htmlFor="create-category">分类</label>
          <CategoryPicker
            id="create-category"
            value={form.watch("category")}
            onChange={(name) =>
              form.setValue("category", name, { shouldDirty: true })
            }
          />
        </div>
        <div className="modal-actions">
          <Button type="button" onClick={close}>
            取消
          </Button>
          <Button variant="default" disabled={form.formState.isSubmitting}>
            <Plus size={17} />
            创建并编辑
          </Button>
        </div>
      </form>
    </Modal>
  );
}
export function ImportDialog({
  open,
  close,
}: {
  open: boolean;
  close: () => void;
}) {
  const { run, edit, notify } = useWorkspace();
  const [path, setPath] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    if (!open || !window.go?.bridge?.App) return;
    OnFileDrop((_x, _y, paths) => {
      if (busy) return;
      if (paths.length !== 1) {
        notify("请每次拖入一个 Skill 文件夹或 ZIP 压缩包", true);
        return;
      }
      setPath(paths[0]);
    }, true);
    return () => OnFileDropOff();
  }, [open, busy, notify]);
  async function choose(kind: string) {
    try {
      const p = await api.chooseImport(kind);
      if (p) setPath(p);
    } catch (e) {
      notify((e as Error).message, true);
    }
  }
  async function submit() {
    setBusy(true);
    const skill = await run(() => api.import(path), "Skill 导入成功");
    setBusy(false);
    if (skill) {
      setPath("");
      close();
      edit(skill);
    }
  }
  return (
    <Modal
      open={open}
      onClose={close}
      title="导入 Skill"
      description="保留完整文件夹结构，支持本地文件夹与 ZIP 压缩包。"
    >
      <div className="import-drop-zone" aria-label="Skill 文件拖拽区域">
        <div className="import-options">
          <button disabled={busy} onClick={() => choose("folder")}>
            <FolderOpen size={34} />
            <b>从文件夹导入</b>
            <small>拖拽文件夹到这里，或点击选择</small>
          </button>
          <button disabled={busy} onClick={() => choose("zip")}>
            <FileArchive size={34} />
            <b>从 ZIP 导入</b>
            <small>拖拽 ZIP 到这里，或点击选择</small>
          </button>
        </div>
        <p className="drop-hint">
          <Upload size={15} />
          支持拖入包含 SKILL.md 的文件夹或 ZIP，保留完整目录结构
        </p>
      </div>
      <div className="field">
        <label htmlFor="import-path">文件夹或 ZIP 路径</label>
        <input
          id="import-path"
          placeholder="选择文件，或填写本地绝对路径"
          value={path}
          onChange={(e) => setPath(e.target.value)}
        />
      </div>
      <div className="alert alert-info">
        <Info size={17} />
        导入会检查目录结构、文件大小与路径安全，不执行其中的脚本。
      </div>
      <div className="modal-actions">
        <Button onClick={close}>取消</Button>
        <Button variant="default" disabled={!path || busy} onClick={submit}>
          <Upload size={17} />
          {busy ? "正在导入…" : "检查并导入"}
        </Button>
      </div>
    </Modal>
  );
}
export function ProjectDialog({
  project,
  open,
  close,
}: {
  project?: Project;
  open: boolean;
  close: () => void;
}) {
  const { data, run, notify } = useWorkspace();
  const [name, setName] = useState("");
  const [path, setPath] = useState("");
  const [channels, setChannels] = useState([
    "codex",
    "cursor",
    "claude",
    "devin",
  ]);
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    setName(project?.name || "");
    setPath(project?.path || "");
    setChannels(project?.channels || ["codex", "cursor", "claude", "devin"]);
  }, [project, open]);
  async function choose() {
    try {
      const p = await api.chooseProject();
      if (p) {
        setPath(p);
        if (!name) setName(p.split("/").filter(Boolean).at(-1) || "新项目");
      }
    } catch (e) {
      notify((e as Error).message, true);
    }
  }
  async function submit() {
    setBusy(true);
    const p = await run(
      () =>
        api.saveProject({
          id: project?.id || "",
          name,
          path,
          channels,
          updatedAt: "",
        }),
      "项目已保存",
    );
    setBusy(false);
    if (p) close();
  }
  return (
    <Modal
      open={open}
      onClose={close}
      title={project ? "编辑项目" : "添加项目"}
      description="选择你电脑上的项目目录，集中管理项目使用的 Skills。"
    >
      <div className="field">
        <label>项目名称</label>
        <input
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder="例如 web-console"
        />
      </div>
      <div className="field">
        <label>本地路径</label>
        <div className="row">
          <input
            value={path}
            onChange={(e) => setPath(e.target.value)}
            placeholder="项目的绝对路径"
          />
          <Button onClick={choose} aria-label="选择项目目录">
            <FolderOpen size={18} />
          </Button>
        </div>
      </div>
      <div className="field">
        <label>关联渠道</label>
        <div className="skill-picker">
          {data.channels.map((c) => (
            <label key={c.id} className="check-chip">
              <input
                type="checkbox"
                checked={channels.includes(c.id)}
                onChange={() => setChannels(toggle(channels, c.id))}
              />
              <ChannelIcon id={c.id} size={16} />
              {c.name}
            </label>
          ))}
        </div>
      </div>
      <div className="modal-actions">
        <Button onClick={close}>取消</Button>
        <Button
          variant="default"
          disabled={!name || !path || busy}
          onClick={submit}
        >
          <Check size={17} />
          保存项目
        </Button>
      </div>
    </Modal>
  );
}
export function AccountDialog({
  open,
  close,
}: {
  open: boolean;
  close: () => void;
}) {
  const { data, run } = useWorkspace();
  const [register, setRegister] = useState(false);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [name, setName] = useState("");
  const [busy, setBusy] = useState(false);
  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    const u = await run(
      () => api.authenticate({ email, password, name }, register),
      register ? "账号已创建" : "已登录云端",
    );
    setBusy(false);
    if (u) {
      setPassword("");
      close();
    }
  }
  return (
    <Modal
      open={open}
      onClose={close}
      title={
        data.user
          ? "我的账号"
          : register
            ? "创建云端账号"
            : "登录 SkillHub 云端"
      }
      description={`云端服务：${data.settings.cloudUrl}`}
    >
      {data.user ? (
        <>
          <div className="account-profile">
            <span className="avatar large">{data.user.name.slice(0, 1)}</span>
            <h2>{data.user.name}</h2>
            <p>{data.user.email}</p>
            <Badge status="synced">
              {data.user.role === "admin" ? "管理员" : "个人账号"}
            </Badge>
          </div>
          <div className="modal-actions">
            <Button onClick={close}>关闭</Button>
            <Button
              variant="danger"
              onClick={() =>
                run(api.logout, "已退出云端账号").then(() => close())
              }
            >
              退出登录
            </Button>
          </div>
        </>
      ) : (
        <form onSubmit={submit}>
          {register && (
            <div className="field">
              <label htmlFor="account-name">昵称</label>
              <input
                id="account-name"
                value={name}
                onChange={(e) => setName(e.target.value)}
              />
            </div>
          )}
          <div className="field">
            <label htmlFor="account-email">邮箱</label>
            <input
              id="account-email"
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
              placeholder="you@example.com"
              autoComplete="username"
            />
          </div>
          <div className="field">
            <label htmlFor="account-password">密码</label>
            <input
              id="account-password"
              type="password"
              minLength={10}
              maxLength={72}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
              placeholder="至少 10 位"
              autoComplete={register ? "new-password" : "current-password"}
            />
          </div>
          <p className="form-hint">
            本地管理无需账号。登录后可同步个人库、发布技能和订阅更新。
          </p>
          <div className="modal-actions">
            <Button
              type="button"
              variant="ghost"
              onClick={() => setRegister(!register)}
            >
              {register ? "已有账号，去登录" : "注册新账号"}
            </Button>
            <span className="spacer" />
            <Button variant="default" disabled={busy}>
              {busy && <LoaderCircle size={16} className="spin" />}
              {register ? "创建账号" : "登录"}
            </Button>
          </div>
        </form>
      )}
    </Modal>
  );
}
export function TaskPanel({
  open,
  close,
}: {
  open: boolean;
  close: () => void;
}) {
  const { data, run } = useWorkspace();
  const [tab, setTab] = useState("running");
  const filtered = data.tasks.filter((t) =>
    tab === "running"
      ? ["running", "queued"].includes(t.status)
      : tab === "completed"
        ? t.status === "completed"
        : ["failed", "partial", "cancelled"].includes(t.status),
  );
  if (!open) return null;
  return (
    <>
      <div className="panel-scrim" onClick={close} />
      <aside className="task-panel">
        <div className="row between">
          <h1>任务中心</h1>
          <Button
            size="icon"
            variant="ghost"
            onClick={close}
            aria-label="关闭任务中心"
          >
            <X />
          </Button>
        </div>
        <p className="muted">管理应用、同步等后台任务的执行进度与结果。</p>
        <Tabs
          value={tab}
          onChange={setTab}
          items={[
            {
              id: "running",
              label: "进行中",
              count: data.tasks.filter((t) =>
                ["running", "queued"].includes(t.status),
              ).length,
            },
            {
              id: "completed",
              label: "已完成",
              count: data.tasks.filter((t) => t.status === "completed").length,
            },
            {
              id: "failed",
              label: "失败 / 取消",
              count: data.tasks.filter((t) =>
                ["failed", "partial", "cancelled"].includes(t.status),
              ).length,
            },
          ]}
        />
        <div className="panel-scroll">
          {filtered.map((t) => (
            <TaskCard key={t.id} task={t}>
              <div className="row task-actions">
                {["failed", "partial", "cancelled"].includes(t.status) && (
                  <Button
                    size="sm"
                    variant="soft"
                    onClick={() =>
                      run(() => api.retryTask(t.id), "任务已重新加入队列")
                    }
                  >
                    重试任务
                  </Button>
                )}
                {["queued", "running"].includes(t.status) && (
                  <Button
                    size="sm"
                    onClick={() =>
                      run(() => api.cancelTask(t.id), "已请求取消")
                    }
                  >
                    取消任务
                  </Button>
                )}
              </div>
            </TaskCard>
          ))}
          {!filtered.length && (
            <Empty
              title="暂无此类任务"
              description="任务执行过程和结果都会保存在这里。"
            />
          )}
        </div>
      </aside>
    </>
  );
}
