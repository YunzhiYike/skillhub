import { useCallback, useEffect, useRef, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Home,
  Layers,
  Folder,
  Network,
  Cloud,
  Grid2X2,
  Send,
  MessageCircle,
  Settings as SettingsIcon,
  Search,
  Upload,
  Plus,
  Bell,
  ChevronDown,
  ChevronRight,
  UserRound,
  ListTodo,
  RefreshCw,
  CheckCircle,
  AlertCircle,
  X,
  ShieldCheck,
  LoaderCircle,
  PanelLeftClose,
  PanelLeftOpen,
} from "lucide-react";
import { Button } from "../components/ui/button";
import { useLayoutPreference } from "../lib/use-layout-preference";
import { Modal } from "../components/ui/dialog";
import { Progress } from "../components/shared";
import {
  AccountDialog,
  ApplyDialog,
  CreateDialog,
  ImportDialog,
  TaskPanel,
  type ApplyOptions,
} from "../components/dialogs";
import { WorkspaceContext, type Workspace } from "../lib/workspace";
import { api } from "../bridge";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import type { Page, Skill } from "../lib/types";
import brandIcon from "../assets/brand.svg";
import Dashboard from "../features/dashboard/Dashboard";
import Skills from "../features/skills/Skills";
import Projects from "../features/projects/Projects";
import Channels from "../features/channels/Channels";
import Sync from "../features/sync/Sync";
import Marketplace from "../features/marketplace/Marketplace";
import Publications from "../features/publications/Publications";
import Messages from "../features/messages/Messages";
import SkillEditor from "../features/editor/Editor";
import Settings from "../features/settings/Settings";
import Admin from "../features/admin/Admin";

const navigation = [
  { id: "dashboard" as const, label: "工作台", icon: Home },
  { id: "skills" as const, label: "我的 Skills", icon: Layers },
  { id: "projects" as const, label: "项目管理", icon: Folder },
  { id: "channels" as const, label: "渠道管理", icon: Network },
  { id: "sync" as const, label: "云端同步", icon: Cloud },
  { id: "marketplace" as const, label: "技能广场", icon: Grid2X2 },
  { id: "publications" as const, label: "我的发布", icon: Send },
  { id: "messages" as const, label: "消息中心", icon: MessageCircle },
];
export default function App() {
  const client = useQueryClient();
  const snapshot = useQuery({
    queryKey: ["workspace"],
    queryFn: api.snapshot,
    refetchInterval: 2000,
    retry: 3,
  });
  const [page, setPage] = useState<Page>("dashboard");
  const [sidebarCollapsed, setSidebarCollapsed] = useLayoutPreference(
    "sidebar-collapsed",
    false,
  );
  const [editor, setEditor] = useState<Skill | null>(null);
  const dirty = useRef(false);
  const [pending, setPending] = useState<(() => void) | null>(null);
  const [applyOptions, setApplyOptions] = useState<ApplyOptions | null>(null);
  const [createOpen, setCreateOpen] = useState(false);
  const [importOpen, setImportOpen] = useState(false);
  const [accountOpen, setAccountOpen] = useState(false);
  const [tasksOpen, setTasksOpen] = useState(false);
  const [toast, setToast] = useState<{ text: string; error: boolean } | null>(
    null,
  );
  const toastTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const [search, setSearch] = useState("");
  const searchInput = useRef<HTMLInputElement>(null);
  const [resolvedTheme, setResolvedTheme] = useState("light");
  const refresh = useCallback(() => {
    client.invalidateQueries({ queryKey: ["workspace"] });
  }, [client]);
  const notify = useCallback((text: string, error = false) => {
    if (toastTimer.current) clearTimeout(toastTimer.current);
    setToast({ text, error });
    toastTimer.current = setTimeout(() => setToast(null), error ? 8000 : 3500);
  }, []);
  const run = useCallback(
    async <T,>(
      fn: () => Promise<T>,
      success?: string,
    ): Promise<T | undefined> => {
      try {
        const result = await fn();
        refresh();
        if (success) notify(success);
        return result;
      } catch (e) {
        notify(e instanceof Error ? e.message : String(e), true);
        return undefined;
      }
    },
    [refresh, notify],
  );
  function guard(fn: () => void) {
    if (page === "editor" && dirty.current) setPending(() => fn);
    else fn();
  }
  function navigate(next: Page) {
    guard(() => {
      dirty.current = false;
      setPage(next);
      setSearch("");
    });
  }
  function edit(skill: Skill) {
    guard(() => {
      dirty.current = false;
      setEditor(structuredClone(skill));
      setPage("editor");
      setSearch("");
    });
  }
  const onDirty = useCallback((value: boolean) => {
    dirty.current = value;
  }, []);
  useEffect(() => {
    const off = window.go?.bridge?.App
      ? EventsOn("skillhub:changed", refresh)
      : undefined;
    return () => {
      off?.();
      if (toastTimer.current) clearTimeout(toastTimer.current);
    };
  }, [refresh]);
  useEffect(() => {
    function keyboard(e: KeyboardEvent) {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        searchInput.current?.focus();
      }
      if (e.key === "Escape") setSearch("");
    }
    window.addEventListener("keydown", keyboard);
    return () => window.removeEventListener("keydown", keyboard);
  }, []);
  useEffect(() => {
    const theme = snapshot.data?.settings.theme || "system";
    const media = matchMedia("(prefers-color-scheme: dark)");
    const apply = () => {
      const value =
        theme === "system" ? (media.matches ? "dark" : "light") : theme;
      document.documentElement.dataset.theme = value;
      document.documentElement.style.colorScheme = value;
      setResolvedTheme(value);
    };
    apply();
    media.addEventListener("change", apply);
    return () => media.removeEventListener("change", apply);
  }, [snapshot.data?.settings.theme]);
  useEffect(() => {
    function leaving(e: BeforeUnloadEvent) {
      if (dirty.current) {
        e.preventDefault();
        e.returnValue = "";
      }
    }
    window.addEventListener("beforeunload", leaving);
    return () => window.removeEventListener("beforeunload", leaving);
  }, []);
  if (!snapshot.data)
    return (
      <div className="startup">
        <div className="brand-icon">
          <img src={brandIcon} alt="SkillHub" />
        </div>
        <h1>SkillHub</h1>
        {snapshot.error ? (
          <>
            <p>暂时无法连接本地工作区</p>
            <small>{snapshot.error.message}</small>
            <Button onClick={() => snapshot.refetch()}>
              <RefreshCw size={16} />
              重试连接
            </Button>
            <p className="form-hint">开发预览需要同时启动桌面开发桥接服务。</p>
          </>
        ) : (
          <p className="row">
            <LoaderCircle size={18} className="spin" />
            正在打开你的技能工作区…
          </p>
        )}
      </div>
    );
  const data = snapshot.data;
  const unread = data.notifications.filter((n) => !n.read).length;
  const activeTasks = data.tasks.filter((t) =>
    ["running", "queued"].includes(t.status),
  );
  const task = activeTasks[0];
  const query = search.trim().toLowerCase();
  const context: Workspace = {
    data,
    navigate,
    edit,
    apply: (ids, projectId, channelId, scope) =>
      setApplyOptions({ ids, projectId, channelId, scope }),
    importSkill: () => setImportOpen(true),
    create: () => setCreateOpen(true),
    showTasks: () => setTasksOpen(true),
    showAccount: () => setAccountOpen(true),
    run,
    refresh,
    notify,
  };
  return (
    <WorkspaceContext.Provider value={context}>
      <div
        className={`app-shell${sidebarCollapsed ? " sidebar-collapsed" : ""}`}
        data-theme={resolvedTheme}
      >
        <aside className="sidebar" id="main-sidebar" aria-label="主菜单">
          <button
            className="brand"
            aria-label="SkillHub 工作台"
            title="SkillHub 工作台"
            onClick={() => navigate("dashboard")}
          >
            <span className="brand-icon">
              <img src={brandIcon} alt="" />
            </span>
            <span>
              <strong>SkillHub</strong>
              <small>AI 技能管理平台</small>
            </span>
          </button>
          <button
            className="workspace-switch"
            aria-label="个人工作区"
            title="个人工作区"
            onClick={() => setAccountOpen(true)}
          >
            <UserRound size={17} />
            <span>个人工作区</span>
            <ChevronDown size={15} />
          </button>
          <nav>
            {navigation.map((n, i) => (
              <button
                key={n.id}
                aria-label={n.label}
                title={n.label}
                className={`${page === n.id || (page === "editor" && n.id === "skills") ? "active" : ""} ${i === 5 ? "nav-group-start" : ""}`}
                onClick={() => navigate(n.id)}
              >
                <n.icon size={22} />
                <span>{n.label}</span>
                {n.id === "messages" && unread > 0 && (
                  <span className="nav-count">
                    {unread > 99 ? "99+" : unread}
                  </span>
                )}
              </button>
            ))}
            {data.user?.role === "admin" && (
              <button
                aria-label="管理后台"
                title="管理后台"
                className={page === "admin" ? "active" : ""}
                onClick={() => navigate("admin")}
              >
                <ShieldCheck size={21} />
                <span>管理后台</span>
              </button>
            )}
          </nav>
          <div className="sidebar-bottom">
            <div className="connection" title="本地服务已连接">
              <i />
              <div>
                <b>本地服务已连接</b>
                <small>SkillHub Desktop · v0.1.0</small>
              </div>
              <span title="桌面界面通过 Wails 直接调用本地 Go 服务">
                <InfoIcon />
              </span>
            </div>
            <button
              className="account-switch"
              aria-label="打开账号"
              title={data.user?.name || "本地开发者"}
              onClick={() => setAccountOpen(true)}
            >
              <span className="avatar">
                {data.user?.name.slice(0, 1) || "开"}
              </span>
              <span>
                <b>{data.user?.name || "本地开发者"}</b>
                <small>{data.user ? "个人账号" : "个人工作区"}</small>
              </span>
              <ChevronDown size={14} />
            </button>
            <button
              className={`settings-nav ${page === "settings" ? "active" : ""}`}
              aria-label="账号与设置"
              title="账号与设置"
              onClick={() => navigate("settings")}
            >
              <SettingsIcon size={21} />
              <span>账号与设置</span>
              <ChevronRight size={15} />
            </button>
          </div>
        </aside>
        <header className="topbar">
          <Button
            size="icon"
            variant="ghost"
            aria-label={sidebarCollapsed ? "展开主菜单" : "收起主菜单"}
            title={sidebarCollapsed ? "展开主菜单" : "收起主菜单"}
            aria-expanded={!sidebarCollapsed}
            aria-controls="main-sidebar"
            onClick={() => setSidebarCollapsed(!sidebarCollapsed)}
          >
            {sidebarCollapsed ? (
              <PanelLeftOpen size={20} />
            ) : (
              <PanelLeftClose size={20} />
            )}
          </Button>
          <div className="global-search">
            <Search size={21} />
            <input
              ref={searchInput}
              aria-label="全局搜索"
              placeholder="搜索 Skills、项目、渠道或指令…"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
            />
            <kbd>⌘ K</kbd>
            {query && (
              <div className="search-results">
                <small>全局搜索</small>
                {data.skills
                  .filter((s) =>
                    `${s.name} ${s.description} ${s.tags.join(" ")}`
                      .toLowerCase()
                      .includes(query),
                  )
                  .slice(0, 6)
                  .map((s) => (
                    <button key={s.id} onClick={() => edit(s)}>
                      <Layers size={17} />
                      <b>{s.name}</b>
                      <span>编辑 Skill</span>
                    </button>
                  ))}
                {data.projects
                  .filter((p) => p.name.toLowerCase().includes(query))
                  .slice(0, 3)
                  .map((p) => (
                    <button key={p.id} onClick={() => navigate("projects")}>
                      <Folder size={17} />
                      <b>{p.name}</b>
                      <span>项目</span>
                    </button>
                  ))}
                {navigation
                  .filter((n) => n.label.toLowerCase().includes(query))
                  .map((n) => (
                    <button key={n.id} onClick={() => navigate(n.id)}>
                      <n.icon size={17} />
                      <b>{n.label}</b>
                      <span>页面</span>
                    </button>
                  ))}
                <button onClick={() => navigate("marketplace")}>
                  <Grid2X2 size={17} />
                  <b>前往技能广场查找</b>
                  <ChevronRight size={15} />
                </button>
              </div>
            )}
          </div>
          <span className="spacer" />
          <Button onClick={() => setImportOpen(true)}>
            <Upload size={18} />
            导入
            <ChevronDown size={14} />
          </Button>
          <Button variant="default" onClick={() => setCreateOpen(true)}>
            <Plus size={21} />
            新建 Skill
          </Button>
          <span className="separator" />
          <button
            className="notification-button"
            onClick={() => navigate("messages")}
            aria-label="打开消息中心"
          >
            <Bell size={24} />
            {unread > 0 && <i />}
          </button>
          <button
            className="avatar-button"
            onClick={() => setAccountOpen(true)}
            aria-label="我的账号"
          >
            <span className="avatar">
              {data.user?.name.slice(0, 1) || "开"}
            </span>
            <ChevronDown size={15} />
          </button>
        </header>
        <main
          className={`main-content ${page === "editor" ? "main-editor" : ""}`}
        >
          {page === "dashboard" && <Dashboard />}
          {page === "skills" && <Skills />}
          {page === "projects" && <Projects />}
          {page === "channels" && <Channels />}
          {page === "sync" && <Sync />}
          {page === "marketplace" && <Marketplace />}
          {page === "publications" && <Publications />}
          {page === "messages" && <Messages />}
          {page === "settings" && <Settings />}
          {page === "admin" && <Admin />}
          {page === "editor" && editor && (
            <SkillEditor
              theme={resolvedTheme === "dark" ? "dark" : "light"}
              skill={editor}
              onSaved={(s) => {
                dirty.current = false;
                setEditor(s);
              }}
              onDirty={onDirty}
            />
          )}
        </main>
        {page !== "editor" && (
          <footer className="task-footer">
            <button onClick={() => setTasksOpen(true)}>
              <ListTodo size={18} />
              <b>任务中心</b>
              <span className="count">{activeTasks.length}</span>
            </button>
            <span className="separator" />
            {task ? (
              <>
                <span className="row">
                  <RefreshCw size={16} className="spin" />
                  {task.title}
                </span>
                <Progress value={task.progress} />
                <span>{task.progress}%</span>
                <BadgeSmall />
              </>
            ) : (
              <span className="footer-idle">
                <CheckCircle size={16} />
                当前没有正在执行的任务
              </span>
            )}
            <span className="spacer" />
            <span className="cloud-status">
              <i className={data.cloudConnected ? "online" : ""} />
              {data.cloudConnected ? "云端已连接" : "本地工作区"}
            </span>
            <button className="text-link" onClick={() => setTasksOpen(true)}>
              查看详情 <ChevronRight size={16} />
            </button>
          </footer>
        )}
        <CreateDialog open={createOpen} close={() => setCreateOpen(false)} />
        <ImportDialog open={importOpen} close={() => setImportOpen(false)} />
        <ApplyDialog
          options={applyOptions}
          close={() => setApplyOptions(null)}
        />
        <AccountDialog open={accountOpen} close={() => setAccountOpen(false)} />
        <TaskPanel open={tasksOpen} close={() => setTasksOpen(false)} />
        <Modal
          open={!!pending}
          onClose={() => setPending(null)}
          title="离开编辑器？"
          description="当前存在未保存的修改，离开后这些修改将被丢弃。"
        >
          <div className="modal-actions">
            <Button onClick={() => setPending(null)}>继续编辑</Button>
            <Button
              variant="danger"
              onClick={() => {
                dirty.current = false;
                pending?.();
                setPending(null);
              }}
            >
              放弃修改并离开
            </Button>
          </div>
        </Modal>
        {toast && (
          <div
            className={`toast ${toast.error ? "toast-error" : ""}`}
            role="status"
          >
            {toast.error ? (
              <AlertCircle size={21} />
            ) : (
              <CheckCircle size={21} />
            )}
            <span>{toast.text}</span>
            <button onClick={() => setToast(null)} aria-label="关闭提示">
              <X size={16} />
            </button>
          </div>
        )}
      </div>
    </WorkspaceContext.Provider>
  );
}
function InfoIcon() {
  return <AlertCircle size={15} />;
}
function BadgeSmall() {
  return <span className="featured">执行中…</span>;
}
