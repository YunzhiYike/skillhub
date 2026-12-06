import { useState } from "react";
import {
  Plug,
  Search,
  Folder,
  Copy,
  Play,
  Trash2,
  RefreshCw,
  Save,
  Info,
} from "lucide-react";
import { Button } from "../../components/ui/button";
import { Modal } from "../../components/ui/dialog";
import {
  Badge,
  ChannelIcon,
  Empty,
  PageTitle,
  Select,
  SkillIcon,
  Tabs,
} from "../../components/shared";
import { useWorkspace } from "../../lib/workspace";
import { api } from "../../bridge";
import { fmt } from "../../lib/types";
export default function Channels() {
  const { data, apply, run, notify, showTasks } = useWorkspace();
  const [id, setId] = useState("codex");
  const [search, setSearch] = useState("");
  const [status, setStatus] = useState("all");
  const [tab, setTab] = useState("skills");
  const [configPath, setConfigPath] = useState("");
  const [projectDir, setProjectDir] = useState("");
  const [startupFile, setStartupFile] = useState("");
  const [autoLoadMode, setAutoLoadMode] = useState<"file" | "manual">("manual");
  const [remove, setRemove] = useState("");
  const channel = data.channels.find((c) => c.id === id) || data.channels[0];
  const globals = data.installations.filter(
    (i) => i.channelId === channel?.id && i.scope === "global",
  );
  function configure() {
    setConfigPath(channel.path);
    setProjectDir(channel.projectDir);
    setStartupFile(channel.startupFile || "");
    setAutoLoadMode(channel.autoLoadMode || "manual");
    setTab("config");
  }
  return (
    <div className="page">
      <PageTitle
        title="渠道管理"
        description="配置 AI 渠道与 Skills 全局应用范围。"
      />
      <div className="channel-layout">
        <section className="channel-list">
          <div className="filter-bar">
            <div className="input-icon grow">
              <Search size={18} />
              <input
                placeholder="搜索渠道名称…"
                value={search}
                onChange={(e) => setSearch(e.target.value)}
              />
            </div>
            <Select
              label="渠道状态"
              value={status}
              onChange={setStatus}
              options={[
                { value: "all", label: "全部状态" },
                { value: "native", label: "可直接应用" },
                { value: "export", label: "需要配置" },
              ]}
            />
          </div>
          <div className="card channel-table">
            <table>
              <thead>
                <tr>
                  <th>渠道</th>
                  <th>状态</th>
                  <th>全局 Skills</th>
                  <th>版本</th>
                  <th>操作</th>
                </tr>
              </thead>
              <tbody>
                {data.channels
                  .filter(
                    (c) =>
                      c.name.toLowerCase().includes(search.toLowerCase()) &&
                      (status === "all" ||
                        (status === "export"
                          ? c.capability === "export"
                          : c.capability !== "export")),
                  )
                  .map((c) => (
                    <tr
                      key={c.id}
                      className={channel?.id === c.id ? "selected-row" : ""}
                      onClick={() => {
                        setId(c.id);
                        setTab("skills");
                      }}
                    >
                      <td>
                        <div className="row">
                          <ChannelIcon id={c.id} size={38} />
                          <b>{c.name}</b>
                        </div>
                      </td>
                      <td>
                        <Badge status={c.status} />
                      </td>
                      <td>
                        {
                          data.installations.filter(
                            (i) => i.channelId === c.id && i.scope === "global",
                          ).length
                        }
                      </td>
                      <td>{c.version || "—"}</td>
                      <td>
                        <Button
                          size="sm"
                          onClick={(ev) => {
                            ev.stopPropagation();
                            setId(c.id);
                            setConfigPath(c.path);
                            setProjectDir(c.projectDir);
                            setStartupFile(c.startupFile || "");
                            setAutoLoadMode(c.autoLoadMode || "manual");
                            setTab("config");
                          }}
                        >
                          管理
                        </Button>
                      </td>
                    </tr>
                  ))}
              </tbody>
            </table>
            <div className="channel-note">
              <Info size={16} />
              <p>
                检测状态表示目录可用；DeepSeek
                等模型渠道需配置实际客户端目录后才能直接安装。
              </p>
            </div>
          </div>
        </section>
        {channel && (
          <aside className="card channel-detail">
            <div className="row channel-header">
              <ChannelIcon id={channel.id} size={56} />
              <div>
                <div className="row">
                  <h2>{channel.name}</h2>
                  <Badge status={channel.status} />
                </div>
                <p>{channel.description}</p>
              </div>
            </div>
            <Tabs
              value={tab}
              onChange={(v) => {
                if (v === "config") configure();
                else setTab(v);
              }}
              items={[
                { id: "skills", label: "全局 Skills" },
                { id: "config", label: "渠道配置" },
                { id: "history", label: "应用记录" },
              ]}
            />
            {tab === "skills" && (
              <>
                <div className="field channel-path">
                  <label className="row">
                    <Folder size={17} />
                    本地配置路径
                  </label>
                  <div className="path-box">
                    <code>{channel.path || "尚未配置全局目录"}</code>
                    {channel.path && (
                      <button
                        aria-label="复制渠道路径"
                        onClick={() =>
                          api
                            .copyText(channel.path)
                            .then(() => notify("路径已复制"))
                        }
                      >
                        <Copy size={16} />
                      </button>
                    )}
                  </div>
                </div>
                <div className="alert alert-info startup-guidance">
                  <Info size={17} />
                  <div>
                    <b>
                      {channel.autoLoadMode === "file"
                        ? "每次新对话加载"
                        : "需要配置全局 User Rules"}
                    </b>
                    <p>
                      {channel.autoLoadMode === "file"
                        ? "应用时同时写入完整技能说明，保留已有个人规则。更新与卸载同步维护；已经打开的对话需要重新开启。"
                        : "Skill 文件已安装不代表每次对话都会加载。复制当前全部全局技能的启动规则，粘贴到渠道设置的全局 User Rules，并在修改、卸载后替换旧内容。"}
                    </p>
                    {channel.autoLoadMode === "file" && (
                      <code>{channel.startupFile}</code>
                    )}
                    {!!globals.length && (
                      <div className="row" style={{ marginTop: 10 }}>
                        {channel.autoLoadMode === "file" && (
                          <Button
                            size="sm"
                            onClick={async () => {
                              const task = await run(
                                () => api.enableGlobalAutoload(channel.id),
                                "启动规则任务已加入队列",
                              );
                              if (task) showTasks();
                            }}
                          >
                            启用 / 更新启动规则
                          </Button>
                        )}
                        <Button
                          size="sm"
                          onClick={() =>
                            run(async () => {
                              const text = await api.globalStartupText(
                                channel.id,
                              );
                              await api.copyText(text);
                              return true;
                            }, "全局启动规则已复制，请在渠道 User Rules 中替换旧的 SkillHub 内容")
                          }
                        >
                          复制全局启动规则
                        </Button>
                      </div>
                    )}
                  </div>
                </div>
                <h3>已应用的 Skills（{globals.length}）</h3>
                <div className="table-scroll">
                  <table>
                    <thead>
                      <tr>
                        <th>Skill 名称</th>
                        <th>版本</th>
                        <th>状态</th>
                        <th>启动加载</th>
                        <th />
                      </tr>
                    </thead>
                    <tbody>
                      {globals.map((i) => (
                        <tr key={i.id}>
                          <td>
                            <span className="row">
                              <SkillIcon name={i.name} small />
                              {i.name}
                            </span>
                          </td>
                          <td>v{i.version}</td>
                          <td>
                            <Badge status="active">已应用</Badge>
                          </td>
                          <td title={i.startupError || i.startupFile}>
                            <Badge
                              status={
                                i.activationStatus === "enabled"
                                  ? "completed"
                                  : i.activationStatus === "error"
                                    ? "failed"
                                    : "pending"
                              }
                            >
                              {i.activationStatus === "enabled"
                                ? "规则已写入"
                                : i.activationStatus === "error"
                                  ? "启动规则异常"
                                  : i.activationStatus === "manual"
                                    ? "待粘贴规则"
                                    : "未启用启动加载"}
                            </Badge>
                          </td>
                          <td>
                            <button
                              className="icon-button"
                              aria-label={`卸载 ${i.name}`}
                              onClick={() => setRemove(i.id)}
                            >
                              <Trash2 size={16} />
                            </button>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
                {!globals.length && (
                  <Empty
                    title="暂无全局 Skills"
                    description="将个人技能应用到此渠道的全局目录。"
                  />
                )}
                <div className="channel-bottom">
                  <Button
                    variant="default"
                    disabled={!channel.path}
                    onClick={() => apply([], undefined, channel.id, "global")}
                  >
                    <Play size={18} />
                    应用 Skills
                  </Button>
                  <Button onClick={configure}>配置目录</Button>
                </div>
              </>
            )}
            {tab === "config" && (
              <div className="channel-config">
                <div className="field">
                  <label>全局 Skills 目录</label>
                  <input
                    value={configPath}
                    onChange={(e) => setConfigPath(e.target.value)}
                    placeholder="绝对路径，例如 /Users/me/.agents/skills"
                  />
                  <small>应用到全局时的写入位置，由你确认。</small>
                </div>
                <div className="field">
                  <label>项目内相对目录</label>
                  <input
                    value={projectDir}
                    onChange={(e) => setProjectDir(e.target.value)}
                    placeholder="例如 .agents/skills"
                  />
                  <small>路径相对于每个项目根目录，不允许跨出项目。</small>
                </div>
                <div className="alert alert-info">
                  <Info size={18} />
                  请按实际客户端支持的规则配置。目录存在不等于客户端一定加载了技能。
                </div>
                <div className="field">
                  <label htmlFor="channel-autoload">每次新会话加载</label>
                  <select
                    id="channel-autoload"
                    value={autoLoadMode}
                    onChange={(e) =>
                      setAutoLoadMode(e.target.value as "file" | "manual")
                    }
                  >
                    <option value="file">写入渠道已支持的全局规则文件</option>
                    <option value="manual">在渠道设置中粘贴 User Rules</option>
                  </select>
                  <small>
                    仅当实际客户端支持此文件作为全局启动入口时使用文件方式。
                  </small>
                </div>
                {autoLoadMode === "file" && (
                  <div className="field">
                    <label htmlFor="channel-startup-file">
                      全局启动规则文件
                    </label>
                    <input
                      id="channel-startup-file"
                      value={startupFile}
                      onChange={(e) => setStartupFile(e.target.value)}
                      placeholder="客户端实际加载的全局规则文件绝对路径"
                    />
                    <small>
                      修改加载方式或文件位置前，需要先卸载此渠道的全局 Skills。
                    </small>
                  </div>
                )}
                <Button
                  variant="default"
                  onClick={() =>
                    run(
                      () =>
                        api.configureChannel({
                          ...channel,
                          path: configPath,
                          projectDir,
                          autoLoadMode,
                          startupFile:
                            autoLoadMode === "file" ? startupFile : "",
                        }),
                      "渠道配置已保存",
                    ).then((v) => {
                      if (v) setTab("skills");
                    })
                  }
                >
                  <Save size={17} />
                  保存配置
                </Button>
              </div>
            )}
            {tab === "history" && (
              <div className="channel-history">
                {data.installations
                  .filter((i) => i.channelId === channel.id)
                  .map((i) => (
                    <div className="installation-item" key={i.id}>
                      <b>
                        {i.name} ·{" "}
                        {i.scope === "global"
                          ? "渠道全局"
                          : data.projects.find((p) => p.id === i.projectId)
                              ?.name}
                      </b>
                      <small>{fmt(i.updatedAt)}</small>
                      <code>{i.path}</code>
                    </div>
                  ))}
                {!data.installations.some(
                  (i) => i.channelId === channel.id,
                ) && <Empty title="暂无应用记录" />}
              </div>
            )}
          </aside>
        )}
      </div>
      <Modal
        open={!!remove}
        onClose={() => setRemove("")}
        title="卸载全局 Skill？"
        description="这会影响使用此全局目录的项目；已修改的文件会受到保护。"
      >
        <p>{globals.find((i) => i.id === remove)?.name}</p>
        {channel?.autoLoadMode === "manual" && (
          <div className="alert alert-info">
            卸载后，请同时从渠道 User Rules 删除对应的 SkillHub
            技能规则；本应用无法自动修改该设置。
          </div>
        )}
        <div className="modal-actions">
          <Button onClick={() => setRemove("")}>取消</Button>
          <Button
            variant="danger"
            onClick={() =>
              run(async () => {
                await api.uninstall(remove);
                setRemove("");
              }, "已卸载")
            }
          >
            确认卸载
          </Button>
        </div>
      </Modal>
    </div>
  );
}
