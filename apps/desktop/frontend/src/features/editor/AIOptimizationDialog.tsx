import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Sparkles, LoaderCircle } from "lucide-react";
import { api } from "../../bridge";
import { Modal } from "../../components/ui/dialog";
import { Button } from "../../components/ui/button";
import { useWorkspace } from "../../lib/workspace";
import { useLayoutPreference } from "../../lib/use-layout-preference";
import AISettings from "../settings/AISettings";

export default function AIOptimizationDialog({
  scope,
  original,
  filePath,
  onApply,
  onClose,
}: {
  scope: "selection" | "file";
  original: string;
  filePath: string;
  onApply: (text: string) => void;
  onClose: () => void;
}) {
  const { run } = useWorkspace();
  const configs = useQuery({
    queryKey: ["ai-configs"],
    queryFn: api.aiConfigs,
  });
  const [provider, setProvider] = useState("");
  const [instruction, setInstruction] = useState("");
  const [starting, setStarting] = useState(false);
  const [taskId, setTaskId] = useState("");
  const [configuring, setConfiguring] = useState(false);
  const task = useQuery({
    queryKey: ["ai-optimization", taskId],
    queryFn: () => api.aiOptimizationState(taskId),
    enabled: !!taskId,
    retry: false,
    refetchInterval: (q) =>
      !q.state.data || ["queued", "running"].includes(q.state.data.task.status)
        ? 600
        : false,
  });
  const ready = configs.data?.filter((c) => c.hasKey) || [];
  const selected = ready.find((c) => c.provider === provider) || ready[0];
  const running =
    !!taskId &&
    (!task.data || ["queued", "running"].includes(task.data.task.status));
  const result = task.data?.result;
  const [showOriginal, setShowOriginal] = useLayoutPreference(
    "ai-show-original",
    true,
  );
  async function start() {
    if (!selected) return;
    setStarting(true);
    const next = await run(() =>
      api.optimizeDocument({
        provider: selected.provider,
        filePath,
        scope,
        content: original,
        instruction,
      }),
    );
    if (next) setTaskId(next.id);
    setStarting(false);
  }
  async function close() {
    if (starting) return;
    if (running) await run(() => api.cancelTask(taskId));
    onClose();
  }
  return (
    <Modal
      open
      onClose={() => void close()}
      title={`AI ${scope === "selection" ? "选区优化" : "全文优化"}`}
      description={`${filePath} · ${scope === "selection" ? "仅发送选中文字" : "仅发送当前文件"}。生成后先对比，再决定是否应用。`}
      wide
    >
      {configuring ? (
        <AISettings />
      ) : !taskId ? (
        <>
          {configs.error ? (
            <div role="alert" className="alert alert-error">
              {configs.error.message}
              <Button onClick={() => configs.refetch()}>重试</Button>
            </div>
          ) : configs.isPending ? (
            <p>正在读取 AI 配置…</p>
          ) : ready.length === 0 ? (
            <div className="alert alert-info">
              当前 AI 服务缺少 API Key，请前往 AI 配置填写 Key 并保存。
              <Button onClick={() => setConfiguring(true)}>前往 AI 配置</Button>
            </div>
          ) : (
            <>
              <div className="field">
                <label htmlFor="optimize-provider">AI 服务 / 模型</label>
                <select
                  id="optimize-provider"
                  value={selected?.provider || ""}
                  onChange={(e) => setProvider(e.target.value)}
                  disabled={starting}
                >
                  {ready.map((c) => (
                    <option key={c.provider} value={c.provider}>
                      {c.name} · {c.model}
                    </option>
                  ))}
                </select>
              </div>
              <Button
                size="sm"
                variant="ghost"
                onClick={() => setConfiguring(true)}
                disabled={starting}
              >
                管理 AI 配置
              </Button>
              <div className="field">
                <label htmlFor="optimize-instruction">优化要求（可选）</label>
                <textarea
                  id="optimize-instruction"
                  rows={3}
                  value={instruction}
                  maxLength={2000}
                  onChange={(e) => setInstruction(e.target.value)}
                  placeholder="例如：精简重复内容，补充明确的执行步骤，保留原有代码和约束。"
                  disabled={starting}
                />
              </div>
              <details className="ai-source" open>
                <summary>本次发送的内容 · {original.length} 字符</summary>
                <pre>{original}</pre>
              </details>
            </>
          )}
        </>
      ) : running ? (
        <div className="ai-working" role="status">
          <LoaderCircle className="spin" size={28} />
          <h3>
            {task.data?.task.status === "queued"
              ? "等待 AI 任务执行…"
              : "正在优化文档…"}
          </h3>
          <p>原文保持不变，可取消本次请求。</p>
        </div>
      ) : null}
      {task.error && (
        <div className="alert alert-error" role="alert">
          {task.error.message}
          <Button onClick={() => task.refetch()}>重新读取任务</Button>
        </div>
      )}
      {task.data && ["failed", "cancelled"].includes(task.data.task.status) && (
        <div className="alert alert-error" role="alert">
          {task.data.task.status === "cancelled"
            ? "已取消优化，原文未修改。"
            : task.data.task.error}
        </div>
      )}
      {result && (
        <>
          <div className="row between">
            <b>优化结果 · {result.model}</b>
            <label className="row">
              <input
                type="checkbox"
                checked={showOriginal}
                onChange={(e) => setShowOriginal(e.target.checked)}
              />
              显示原文对比
            </label>
          </div>
          <div className={`ai-comparison${showOriginal ? "" : " result-only"}`}>
            {showOriginal && (
              <section>
                <h4>优化前</h4>
                <pre>{original}</pre>
              </section>
            )}
            <section>
              <h4>优化后</h4>
              <pre>{result.content}</pre>
            </section>
          </div>
          <p className="form-hint">
            应用只替换本次选择的范围，不自动保存；可通过撤销和重做恢复。
          </p>
        </>
      )}
      <div className="modal-actions">
        <Button onClick={() => void close()} disabled={starting}>
          {running ? "取消优化" : "关闭"}
        </Button>
        {configuring ? (
          <Button onClick={() => setConfiguring(false)}>返回优化</Button>
        ) : result ? (
          <Button variant="default" onClick={() => onApply(result.content)}>
            应用优化
          </Button>
        ) : !taskId ? (
          <Button
            variant="default"
            disabled={!selected || starting}
            onClick={start}
          >
            <Sparkles size={16} />
            {starting ? "提交中…" : "开始优化"}
          </Button>
        ) : (
          !running && (
            <Button
              variant="default"
              onClick={() => {
                setTaskId("");
              }}
            >
              重新优化
            </Button>
          )
        )}
      </div>
    </Modal>
  );
}
