import { useEffect, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Sparkles, Save, KeyRound } from "lucide-react";
import { api } from "../../bridge";
import { Button } from "../../components/ui/button";
import { useWorkspace } from "../../lib/workspace";
import type { AIConfig } from "../../lib/types";

export default function AISettings() {
  const query = useQuery({ queryKey: ["ai-configs"], queryFn: api.aiConfigs });
  const [provider, setProvider] = useState("openai");
  const selected = query.data?.find((c) => c.provider === provider);
  return (
    <section className="card settings-card ai-settings" id="ai-settings">
      <h3 className="row">
        <Sparkles size={20} />
        AI 配置
      </h3>
      <p>
        为文档优化选择 GPT、DeepSeek 或 Gemini。支持自定义模型与兼容 API
        地址，无需登录 SkillHub 云端账号。
      </p>
      {query.isPending ? (
        <p>正在读取 AI 配置…</p>
      ) : query.error ? (
        <div role="alert" className="alert alert-error">
          {query.error.message}
          <Button onClick={() => query.refetch()}>重试</Button>
        </div>
      ) : (
        <>
          <div className="ai-provider-tabs" role="group" aria-label="AI 服务商">
            {query.data?.map((c) => (
              <Button
                key={c.provider}
                variant={c.provider === provider ? "soft" : "ghost"}
                aria-pressed={c.provider === provider}
                onClick={() => setProvider(c.provider)}
              >
                {c.name}
                <span className={c.hasKey ? "text-green" : "muted"}>
                  {c.hasKey ? "已配置" : "缺少 Key"}
                </span>
              </Button>
            ))}
          </div>
          {selected && (
            <AIConfigForm key={selected.provider} config={selected} />
          )}
        </>
      )}
    </section>
  );
}

function AIConfigForm({ config }: { config: AIConfig }) {
  const { run } = useWorkspace();
  const client = useQueryClient();
  const [baseUrl, setBaseUrl] = useState(config.baseUrl);
  const [model, setModel] = useState(config.model);
  const [apiKey, setAPIKey] = useState("");
  const [clearKey, setClearKey] = useState(false);
  const [busy, setBusy] = useState(false);
  const normalizedBaseUrl = baseUrl
    .trim()
    .replace(/\/+$/, "")
    .replace(/\/chat\/completions$/, "");
  const addressChanged = normalizedBaseUrl !== config.baseUrl;
  const hasSavedKey = config.hasKey && !addressChanged;
  useEffect(() => {
    setBaseUrl(config.baseUrl);
    setModel(config.model);
  }, [config.baseUrl, config.model]);
  async function save() {
    setBusy(true);
    const result = await run(async () => {
      await api.saveAIConfig({
        provider: config.provider,
        baseUrl,
        model,
        apiKey,
        clearKey,
      });
      return true;
    }, `${config.name} 配置已保存`);
    if (result) {
      setAPIKey("");
      setClearKey(false);
      await client.invalidateQueries({ queryKey: ["ai-configs"] });
    }
    setBusy(false);
  }
  return (
    <div className="ai-config-form">
      <div className="field">
        <label htmlFor="ai-base-url">API 基础地址</label>
        <input
          id="ai-base-url"
          value={baseUrl}
          onChange={(e) => setBaseUrl(e.target.value)}
          spellCheck={false}
        />
        <small>
          支持 HTTP / HTTPS、自定义 IP 和端口；填写兼容 Chat Completions
          的基础地址。
        </small>
      </div>
      <div className="field">
        <label htmlFor="ai-model">模型名称</label>
        <input
          id="ai-model"
          value={model}
          onChange={(e) => setModel(e.target.value)}
          spellCheck={false}
        />
        <small>可填写该服务或中转服务提供的模型 ID。</small>
      </div>
      <div className="field">
        <label htmlFor="ai-api-key">API Key</label>
        <input
          id="ai-api-key"
          type="password"
          autoComplete="new-password"
          value={apiKey}
          disabled={clearKey}
          placeholder={
            hasSavedKey
              ? "已保存，留空保留原 Key"
              : "当前地址尚未保存 Key，请填写"
          }
          onChange={(e) => setAPIKey(e.target.value)}
        />
        <small>
          Key 仅存入本机系统凭证库，不参与同步。更换 API 地址需重新填写 Key。
        </small>
        {!clearKey && !apiKey.trim() && !hasSavedKey && (
          <small className="text-amber" role="status">
            {addressChanged
              ? "API 地址已更改，请填写新地址对应的 Key 后保存。"
              : "地址和模型已填好，但还需要填写 API Key 才能用于优化。"}
          </small>
        )}
      </div>
      <div className="row between">
        <label className="row">
          <input
            type="checkbox"
            checked={clearKey}
            onChange={(e) => {
              setClearKey(e.target.checked);
              setAPIKey("");
            }}
          />
          清除该地址保存的 Key
        </label>
        <Button
          variant="default"
          disabled={busy || !baseUrl.trim() || !model.trim()}
          onClick={save}
        >
          <Save size={16} />
          {busy ? "保存中…" : "保存 AI 配置"}
        </Button>
      </div>
      <p className="form-hint row">
        <KeyRound size={15} />
        优化时只发送选定范围的文档内容到你配置的服务。
      </p>
    </div>
  );
}
