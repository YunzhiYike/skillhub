import { useEffect, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import {
  FolderSearch,
  Sparkles,
  LoaderCircle,
  FileText,
  Save,
  RefreshCw,
} from "lucide-react";
import { api } from "../../bridge";
import { Button } from "../../components/ui/button";
import { MarkdownView } from "../../components/markdown";
import { useWorkspace } from "../../lib/workspace";
import { useLayoutPreference } from "../../lib/use-layout-preference";
import AISettings from "../settings/AISettings";
import { fmt, type Project } from "../../lib/types";

const active = (status?: string) => status === "queued" || status === "running";

export default function ProjectRules({ project }: { project: Project }) {
  const { run, edit, notify } = useWorkspace();
  const [scanId, setScanId] = useLayoutPreference(
    `project.${project.id}.scan`,
    "",
  );
  const [rulesId, setRulesId] = useLayoutPreference(
    `project.${project.id}.rules`,
    "",
  );
  const [busy, setBusy] = useState(false);
  const [configuring, setConfiguring] = useState(false);
  const [query, setQuery] = useState("");
  const [selected, setSelected] = useState<string[]>([]);
  const [provider, setProvider] = useState("");
  const [instruction, setInstruction] = useState("");
  const [name, setName] = useState(
    `项目规范-${project.name.replace(/[^\p{L}\p{N}_-]/gu, "-")}`.slice(0, 60),
  );
  const [content, setContent] = useState("");
  const [preview, setPreview] = useState(true);
  const configs = useQuery({
    queryKey: ["ai-configs"],
    queryFn: api.aiConfigs,
  });
  const scanQuery = useQuery({
    queryKey: ["project-scan", scanId],
    queryFn: () => api.projectScanState(scanId),
    enabled: !!scanId,
    retry: false,
    refetchInterval: (q) =>
      q.state.status !== "error" &&
      (!q.state.data || active(q.state.data.task.status))
        ? 800
        : false,
  });
  const rulesQuery = useQuery({
    queryKey: ["project-rules", rulesId],
    queryFn: () => api.projectRulesState(rulesId),
    enabled: !!rulesId,
    retry: false,
    refetchInterval: (q) =>
      q.state.status !== "error" &&
      (!q.state.data || active(q.state.data.task.status))
        ? 800
        : false,
  });
  const scan = scanQuery.data?.scan;
  const result = rulesQuery.data?.result;
  const scanning =
    active(scanQuery.data?.task.status) || (!!scanId && scanQuery.isPending);
  const generating =
    active(rulesQuery.data?.task.status) || (!!rulesId && rulesQuery.isPending);
  const ready = configs.data?.filter((c) => c.hasKey) || [];
  const config = ready.find((c) => c.provider === provider) || ready[0];
  const files =
    scan?.files.filter((f) =>
      `${f.path} ${f.kind} ${f.content}`
        .toLowerCase()
        .includes(query.toLowerCase()),
    ) || [];
  useEffect(() => {
    if (scan) setSelected(scan.files.map((f) => f.path));
  }, [scan?.id]);
  useEffect(() => {
    if (result) setContent(result.content);
  }, [result?.taskId, result?.content]);

  async function scanProject() {
    setBusy(true);
    const task = await run(() => api.scanProject(project.id));
    if (task) {
      setScanId(task.id);
      setRulesId("");
      setSelected([]);
      setContent("");
    }
    setBusy(false);
  }
  async function generate() {
    if (!scan || !config) return;
    setBusy(true);
    const task = await run(() =>
      api.generateProjectRules({
        scanId: scan.id,
        provider: config.provider,
        paths: selected,
        instruction,
      }),
    );
    if (task) {
      setRulesId(task.id);
      setContent("");
    }
    setBusy(false);
  }
  async function save() {
    setBusy(true);
    const skill = await run(
      () => api.saveProjectRules(rulesId, name, content),
      "项目规范已保存到个人 Skills",
    );
    setBusy(false);
    if (skill) edit(skill);
  }
  return (
    <div className="project-rules">
      <div className="row between project-rules-heading">
        <div>
          <h3 className="row">
            <FolderSearch size={21} />
            从项目生成工程规范
          </h3>
          <p>
            检索目录、语言、框架、工程配置与现有约定，生成适合当前项目的规范提示词。
          </p>
        </div>
        <Button onClick={scanProject} disabled={busy || scanning || generating}>
          <RefreshCw size={16} />
          {scan ? "重新扫描" : "扫描项目"}
        </Button>
      </div>
      {!scanId && (
        <div className="project-scan-intro">
          <FolderSearch size={34} />
          <h3>先了解项目，再生成规范</h3>
          <p>
            只读扫描所选目录；自动跳过依赖、构建产物、环境文件、密钥和符号链接，并应用
            .gitignore 与 .skillhubignore。
          </p>
          <p>
            扫描完成后可搜索、勾选允许检索的文件；生成时先发送项目摘要，AI
            通过只读 MCP 按需搜索和读取片段。
          </p>
          <Button variant="default" onClick={scanProject} disabled={busy}>
            开始扫描项目
          </Button>
        </div>
      )}
      {scanning && (
        <div className="ai-working" role="status">
          <LoaderCircle size={26} className="spin" />
          <h3>正在检索项目目录…</h3>
          <p>{scanQuery.data?.task.progress || 0}% · 可离开此页，任务会保留</p>
          <Button onClick={() => run(() => api.cancelTask(scanId))}>
            取消扫描
          </Button>
        </div>
      )}
      {scanQuery.error && (
        <div role="alert" className="alert alert-error">
          {scanQuery.error.message}
          <Button onClick={() => scanQuery.refetch()}>重新读取</Button>
        </div>
      )}
      {scanQuery.data &&
        ["failed", "cancelled"].includes(scanQuery.data.task.status) && (
          <div className="alert alert-error" role="alert">
            {scanQuery.data.task.status === "cancelled"
              ? "扫描已取消，可重新扫描。"
              : scanQuery.data.task.error}
          </div>
        )}
      {scan && (
        <>
          <div className="project-scan-summary">
            <div>
              <b>{scan.filesVisited}</b>
              <small>已检索文件</small>
            </div>
            <div>
              <b>{scan.files.length}</b>
              <small>可用参考文件</small>
            </div>
            <div>
              <b>{scan.skipped}</b>
              <small>跳过条目</small>
            </div>
            <div>
              <b>{scan.limited ? "部分上下文" : "扫描完成"}</b>
              <small>{fmt(scan.createdAt)}</small>
            </div>
          </div>
          <div className="project-stack">
            <h4>语言</h4>
            <div className="row">
              {scan.languages.length ? (
                scan.languages.map((l) => (
                  <span key={l.name} className="project-stack-chip">
                    {l.name}
                    <small>{l.files} 个文件</small>
                  </span>
                ))
              ) : (
                <span className="muted">
                  未识别到编程语言，可依赖配置与文档继续分析。
                </span>
              )}
            </div>
            <h4>框架与工具</h4>
            <div className="row">
              {scan.frameworks.length ? (
                scan.frameworks.map((f) => (
                  <span
                    key={`${f.name}:${f.evidence}`}
                    className="project-stack-chip"
                    title={f.evidence}
                  >
                    {f.name}
                    <small>{f.evidence}</small>
                  </span>
                ))
              ) : (
                <span className="muted">
                  未确认具体框架，生成时会标注待确认。
                </span>
              )}
            </div>
          </div>
          <details className="project-scan-details">
            <summary>目录与文件路径 · {scan.paths.length} 条</summary>
            <input
              aria-label="搜索项目目录"
              placeholder="搜索目录或文件路径…"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
            />
            <pre>
              {scan.paths
                .filter((p) => p.toLowerCase().includes(query.toLowerCase()))
                .join("\n")}
            </pre>
          </details>
          {!!scan.commands.length && (
            <details className="project-scan-details">
              <summary>
                从配置提取的命令 · {scan.commands.length} 条（未执行）
              </summary>
              <ul>
                {scan.commands.map((c, i) => (
                  <li key={i}>
                    <code>{c.command}</code>
                    <small>
                      {" "}
                      · {c.directory} · {c.evidence}
                    </small>
                  </li>
                ))}
              </ul>
            </details>
          )}
          <div className="project-evidence-heading row between">
            <div>
              <h4>允许 AI 按需检索的文件</h4>
              <small className="muted">
                已选 {selected.length} / {scan.files.length}
                ；勾选表示允许检索，不会整批发送正文。MCP 累计返回最多 24KB。
              </small>
            </div>
            <div className="row">
              <Button
                size="sm"
                variant="ghost"
                disabled={generating}
                onClick={() => setSelected(scan.files.map((f) => f.path))}
              >
                全选
              </Button>
              <Button
                size="sm"
                variant="ghost"
                disabled={generating}
                onClick={() => setSelected([])}
              >
                清空
              </Button>
            </div>
          </div>
          <input
            className="project-evidence-search"
            aria-label="搜索参考文件"
            placeholder="搜索文件名、目录、规范或代码内容…"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
          />
          <div className="project-evidence-list">
            {files.map((f) => (
              <div className="project-evidence" key={f.path}>
                <label>
                  <input
                    type="checkbox"
                    aria-label={`参考 ${f.path}`}
                    checked={selected.includes(f.path)}
                    disabled={generating}
                    onChange={(e) =>
                      setSelected(
                        e.target.checked
                          ? [...selected, f.path]
                          : selected.filter((p) => p !== f.path),
                      )
                    }
                  />
                  <FileText size={16} />
                  <b>{f.path}</b>
                  <small>
                    {f.kind}
                    {f.truncated ? " · 已截断" : ""}
                    {f.redacted ? " · 已脱敏" : ""}
                  </small>
                </label>
                <details>
                  <summary>查看内容</summary>
                  <pre>{f.content}</pre>
                </details>
              </div>
            ))}
            {!files.length && <p className="muted">没有匹配的参考文件。</p>}
          </div>
          <div className="project-scan-notes">
            {scan.notes.map((note) => (
              <p key={note}>{note}</p>
            ))}
          </div>
          {configuring ? (
            <>
              <AISettings />
              <Button onClick={() => setConfiguring(false)}>
                返回项目规范
              </Button>
            </>
          ) : (
            <div className="project-rules-config">
              {configs.error ? (
                <div role="alert" className="alert alert-error">
                  {configs.error.message}
                  <Button onClick={() => configs.refetch()}>重试</Button>
                </div>
              ) : !configs.isPending && !config ? (
                <div className="alert alert-info">
                  请先配置 AI 服务与 API Key。
                  <Button onClick={() => setConfiguring(true)}>
                    配置 AI 服务
                  </Button>
                </div>
              ) : (
                <div className="field">
                  <label htmlFor="project-rules-provider">生成模型</label>
                  <select
                    id="project-rules-provider"
                    value={config?.provider || ""}
                    disabled={generating}
                    onChange={(e) => setProvider(e.target.value)}
                  >
                    {ready.map((c) => (
                      <option key={c.provider} value={c.provider}>
                        {c.name} · {c.model}
                      </option>
                    ))}
                  </select>
                </div>
              )}
              <div className="field">
                <label htmlFor="project-rules-instruction">
                  补充要求（可选）
                </label>
                <textarea
                  id="project-rules-instruction"
                  rows={3}
                  maxLength={2000}
                  value={instruction}
                  disabled={generating}
                  onChange={(e) => setInstruction(e.target.value)}
                  placeholder="例如：重点关注后端接口分层、Vue 组件规范和测试要求。"
                />
              </div>
              <div className="row between">
                <small className="muted">
                  首次只发送语言与少量路径摘要，MCP 按需读取；最多 5 轮、12
                  次工具调用。
                </small>
                <Button
                  variant="default"
                  onClick={generate}
                  disabled={!config || !selected.length || busy || generating}
                >
                  <Sparkles size={16} />
                  {generating ? "正在生成…" : "生成项目规范"}
                </Button>
              </div>
            </div>
          )}
        </>
      )}
      {generating && (
        <div className="ai-working" role="status">
          <LoaderCircle className="spin" size={26} />
          <h3>AI 正在通过 MCP 按需检索项目…</h3>
          <p>只读访问已选快照，不会整批发送文件；可取消或稍后返回查看。</p>
          <div className="project-tool-progress">
            {rulesQuery.data?.task.items.slice(-6).map((item, index) => (
              <small key={index}>{item.label}</small>
            ))}
          </div>
          <Button onClick={() => run(() => api.cancelTask(rulesId))}>
            取消生成
          </Button>
        </div>
      )}
      {rulesQuery.error && (
        <div role="alert" className="alert alert-error">
          {rulesQuery.error.message}
          <Button onClick={() => rulesQuery.refetch()}>重新读取结果</Button>
        </div>
      )}
      {rulesQuery.data &&
        ["failed", "cancelled"].includes(rulesQuery.data.task.status) && (
          <div className="alert alert-error" role="alert">
            {rulesQuery.data.task.status === "cancelled"
              ? "规范生成已取消。"
              : rulesQuery.data.task.error}
          </div>
        )}
      {result && (
        <section className="project-rules-result">
          <div className="row between">
            <div>
              <h3>规范草稿</h3>
              <p>
                {result.model} · {result.sources.length} 个参考文件
              </p>
              {!!result.modelRounds && (
                <p>
                  MCP 按需检索 · {result.modelRounds} 轮 ·{" "}
                  {result.toolTrace?.length || 0} 次工具调用 ·{" "}
                  {((result.retrievalBytes || 0) / 1024).toFixed(1)}KB 返回内容
                  {result.promptTokens
                    ? ` · 累计输入 ${result.promptTokens} tokens`
                    : ""}
                </p>
              )}
            </div>
            <div className="row">
              <Button
                size="sm"
                onClick={() => {
                  void api.copyText(content).then(() => notify("规范已复制"));
                }}
              >
                复制规范
              </Button>
              <Button size="sm" onClick={() => setPreview(!preview)}>
                {preview ? "编辑 Markdown" : "预览规范"}
              </Button>
            </div>
          </div>
          <details className="project-scan-details">
            <summary>参考来源</summary>
            <ul>
              {result.sources.map((p) => (
                <li key={p}>
                  <code>{p}</code>
                </li>
              ))}
            </ul>
          </details>
          {!!result.toolTrace?.length && (
            <details className="project-scan-details">
              <summary>MCP 检索记录</summary>
              <ul>
                {result.toolTrace.map((trace, index) => (
                  <li key={index}>
                    <code>
                      {trace.tool} {trace.arguments}
                    </code>
                    <small>
                      {" "}
                      · {trace.bytes} bytes{trace.error ? " · 调用失败" : ""}
                    </small>
                  </li>
                ))}
              </ul>
            </details>
          )}
          {preview ? (
            <div className="markdown project-rules-markdown">
              <MarkdownView>
                {content.replace(/^---\r?\n[\s\S]*?\r?\n---\r?\n?/, "")}
              </MarkdownView>
            </div>
          ) : (
            <textarea
              aria-label="项目规范 Markdown"
              className="project-rules-source"
              value={content}
              onChange={(e) => setContent(e.target.value)}
              spellCheck={false}
            />
          )}
          <div className="field">
            <label htmlFor="project-rules-name">Skill 名称</label>
            <input
              id="project-rules-name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              maxLength={64}
            />
          </div>
          <div className="row between">
            <p className="form-hint">
              保存到个人库后可继续编辑、撤销与重做，再按需应用到项目。
            </p>
            <Button
              variant="default"
              disabled={busy || !content.trim() || !name.trim()}
              onClick={save}
            >
              <Save size={16} />
              保存为 Skill 并编辑
            </Button>
          </div>
        </section>
      )}
    </div>
  );
}
