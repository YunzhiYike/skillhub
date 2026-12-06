import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Search,
  Send,
  Download,
  Star,
  Rss,
  Check,
  User,
  Flame,
  Clock3,
  ExternalLink,
  RefreshCw,
} from "lucide-react";
import { Button } from "../../components/ui/button";
import { Empty, PageTitle, SkillIcon, Tabs } from "../../components/shared";
import { Modal } from "../../components/ui/dialog";
import { useWorkspace } from "../../lib/workspace";
import { api } from "../../bridge";
import { fmt, type Skill } from "../../lib/types";
export default function Marketplace() {
  const { data, run, navigate, showAccount } = useWorkspace();
  const client = useQueryClient();
  const [search, setSearch] = useState("");
  const [category, setCategory] = useState("all");
  const [sort, setSort] = useState("latest");
  const [id, setId] = useState("");
  const [fileOpen, setFileOpen] = useState(false);
  const catalog = useQuery({
    queryKey: ["catalog", data.settings.cloudUrl],
    queryFn: api.catalog,
    staleTime: 30000,
    retry: false,
  });
  const categories = [
    ...new Set([
      ...(data.categories || []),
      ...(catalog.data || []).map((s) => s.category).filter(Boolean),
    ]),
  ];
  const skills = (catalog.data || [])
    .filter(
      (s) =>
        (category === "all" || s.category === category) &&
        (sort !== "favorites" || s.favorite) &&
        `${s.name} ${s.description} ${s.author} ${s.tags.join(" ")}`
          .toLowerCase()
          .includes(search.toLowerCase()),
    )
    .sort((a, b) =>
      sort === "popular"
        ? b.downloads - a.downloads
        : b.updatedAt.localeCompare(a.updatedAt),
    );
  const selected = skills.find((s) => s.id === id) || skills[0];
  async function acquire(s: Skill) {
    const result = await run(
      () => api.acquire(s.id),
      "已加入我的 Skills，可以应用到项目",
    );
    if (result) client.invalidateQueries({ queryKey: ["catalog"] });
  }
  async function favorite(s: Skill) {
    await run(async () => {
      await api.favoriteMarketplace(s.id, !s.favorite);
      await client.invalidateQueries({ queryKey: ["catalog"] });
    });
  }
  async function subscribe(s: Skill) {
    if (!data.user) {
      showAccount();
      return;
    }
    await run(
      async () => {
        await api.subscribe(s.id, !s.subscribed);
        await client.invalidateQueries({ queryKey: ["catalog"] });
      },
      s.subscribed ? "已取消订阅" : "已订阅版本更新",
    );
  }
  return (
    <div className="page marketplace-page">
      <div className="market-layout">
        <section className="market-main">
          <PageTitle
            title="技能广场"
            description="发现、使用与订阅社区贡献的高质量 Skills，提升开发效率。"
            action={
              <Button
                variant="default"
                onClick={() => navigate("publications")}
              >
                <Send size={17} />
                发布 Skill
              </Button>
            }
          />
          <div className="input-icon market-search">
            <Search size={21} />
            <input
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder="搜索技能（如：代码审查、前端设计、自动化…）"
              aria-label="搜索广场技能"
            />
          </div>
          <div className="market-filters">
            <Tabs
              value={category}
              onChange={setCategory}
              items={[
                { id: "all", label: "全部" },
                ...categories.map((c) => ({ id: c, label: c })),
              ]}
            />
            <div className="sort-pills">
              <span>排序：</span>
              <button
                className={sort === "latest" ? "active" : ""}
                onClick={() => setSort("latest")}
              >
                <Clock3 size={14} />
                最新发布
              </button>
              <button
                className={sort === "popular" ? "active" : ""}
                onClick={() => setSort("popular")}
              >
                <Flame size={14} />
                热门
              </button>
              <button
                className={sort === "favorites" ? "active" : ""}
                onClick={() => setSort("favorites")}
              >
                <Star size={14} />
                已收藏
              </button>
            </div>
          </div>
          {catalog.isPending && <Empty title="正在加载技能广场…" />}
          {catalog.error && (
            <div className="card cloud-error">
              <h3>暂时无法连接技能广场</h3>
              <p>{catalog.error.message}</p>
              <code>{data.settings.cloudUrl}</code>
              <div className="row">
                <Button onClick={() => catalog.refetch()}>
                  <RefreshCw size={16} />
                  重试连接
                </Button>
                <Button onClick={() => navigate("settings")}>
                  配置云端地址
                </Button>
              </div>
            </div>
          )}
          <div className="market-cards">
            {skills.map((s) => {
              const local = data.skills.find(
                (x) =>
                  x.id === s.id ||
                  (!!s.upstreamId && x.upstreamId === s.upstreamId),
              );
              const acquired = !!local && local.version === s.version;
              return (
                <article
                  className={`market-card ${selected?.id === s.id ? "selected" : ""}`}
                  key={s.id}
                  onClick={() => setId(s.id)}
                >
                  <div className="row">
                    <SkillIcon name={s.name} />
                    <h3>{s.name}</h3>
                    {s.author === "SkillHub 官方" && (
                      <span className="featured">精选</span>
                    )}
                  </div>
                  <p>{s.description}</p>
                  <div className="market-meta">
                    <span>
                      <User size={16} />
                      {s.author}
                    </span>
                    <span className="version">v{s.version}</span>
                    <span>
                      <Download size={15} />
                      {s.downloads.toLocaleString()}
                    </span>
                  </div>
                  <div className="market-card-actions">
                    <button
                      className={`star-button ${s.favorite ? "favorite" : ""}`}
                      aria-label={`收藏 ${s.name}`}
                      onClick={(e) => {
                        e.stopPropagation();
                        favorite(s);
                      }}
                    >
                      <Star
                        size={21}
                        fill={s.favorite ? "currentColor" : "none"}
                      />
                    </button>
                    <button
                      className={`icon-button ${s.subscribed ? "text-purple" : ""}`}
                      aria-label={`订阅 ${s.name}`}
                      onClick={(e) => {
                        e.stopPropagation();
                        subscribe(s);
                      }}
                    >
                      <Rss size={19} />
                    </button>
                    <span className="spacer" />
                    <Button
                      size="sm"
                      variant={acquired ? "soft" : "outline"}
                      disabled={acquired}
                      onClick={(e) => {
                        e.stopPropagation();
                        acquire(s);
                      }}
                    >
                      {acquired && <Check size={16} />}
                      {acquired
                        ? "已加入"
                        : local
                          ? `更新至 v${s.version}`
                          : "加入我的 Skills"}
                    </Button>
                  </div>
                </article>
              );
            })}
          </div>
          {!catalog.isPending && !catalog.error && !skills.length && (
            <Empty
              title="没有找到符合条件的技能"
              description="可以尝试其他关键词，或提交你的第一个 Skill。"
            />
          )}
        </section>
        {selected && (
          <aside className="card marketplace-detail">
            <div className="row">
              <SkillIcon name={selected.name} />
              <div>
                <h2>{selected.name}</h2>
                <p>由 {selected.author} 发布</p>
              </div>
              <span className="version">v{selected.version}</span>
            </div>
            <div className="market-stats">
              <span>
                <Download size={17} />
                {selected.downloads.toLocaleString()} 次获取
              </span>
              <span>
                <Star size={17} />
                {selected.favorite ? "已收藏" : "未收藏"}
              </span>
              <span>
                <Rss size={17} />
                {selected.subscribed ? "已订阅" : "未订阅"}
              </span>
            </div>
            <section>
              <h3>技能简介</h3>
              <p>{selected.description}</p>
              <div className="tag-list">
                {selected.tags.map((t) => (
                  <span key={t}>{t}</span>
                ))}
              </div>
            </section>
            <section>
              <div className="row between">
                <h3>SKILL.md 预览</h3>
                <button className="text-link" onClick={() => setFileOpen(true)}>
                  查看完整文件 <ExternalLink size={13} />
                </button>
              </div>
              <div className="code-preview">
                <div>
                  <FileTextIcon /> SKILL.md
                </div>
                <pre>
                  {selected.files.find((f) => f.path === "SKILL.md")?.content}
                </pre>
              </div>
            </section>
            <section>
              <h3>当前公开版本</h3>
              <div className="release-entry">
                <i />
                <div>
                  <b>v{selected.version}</b>
                  <small>{fmt(selected.updatedAt)}</small>
                  <p>
                    {selected.changeNote ||
                      "完整技能包，包含使用说明与参考文件。"}
                  </p>
                  <span className="featured">已审核发布</span>
                </div>
              </div>
              <p className="form-hint">
                仅审核通过的版本会出现在广场中，版本更新需要重新审核。
              </p>
            </section>
            <div className="market-detail-actions">
              <Button onClick={() => subscribe(selected)}>
                <Rss size={17} />
                {selected.subscribed ? "取消订阅" : "订阅更新"}
              </Button>
              <Button
                variant="default"
                disabled={data.skills.some(
                  (s) =>
                    (s.id === selected.id ||
                      (!!selected.upstreamId &&
                        s.upstreamId === selected.upstreamId)) &&
                    s.version === selected.version,
                )}
                onClick={() => acquire(selected)}
              >
                <Check size={17} />
                {data.skills.some(
                  (s) =>
                    (s.id === selected.id ||
                      (!!selected.upstreamId &&
                        s.upstreamId === selected.upstreamId)) &&
                    s.version === selected.version,
                )
                  ? "已加入我的 Skills"
                  : data.skills.some(
                        (s) =>
                          !!selected.upstreamId &&
                          s.upstreamId === selected.upstreamId,
                      )
                    ? `更新至 v${selected.version}`
                    : "加入我的 Skills"}
              </Button>
            </div>
          </aside>
        )}
      </div>
      <Modal
        open={fileOpen}
        onClose={() => setFileOpen(false)}
        title={`${selected?.name || ""} · 文件预览`}
        wide
      >
        <div className="all-files">
          {selected?.files.map((f) => (
            <details key={f.path} open={f.path === "SKILL.md"}>
              <summary>{f.path}</summary>
              <pre>{f.encoding ? "二进制附件" : f.content}</pre>
            </details>
          ))}
        </div>
      </Modal>
    </div>
  );
}
function FileTextIcon() {
  return (
    <span className="row">
      <span>▤</span>
    </span>
  );
}
