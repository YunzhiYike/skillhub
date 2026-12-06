import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import {
  Check,
  X,
  Megaphone,
  ShieldCheck,
  FileText,
  RefreshCw,
} from "lucide-react";
import { Button } from "../../components/ui/button";
import { Badge, Empty, PageTitle, Tabs } from "../../components/shared";
import { useWorkspace } from "../../lib/workspace";
import { api } from "../../bridge";
import { fmt } from "../../lib/types";
export default function Admin() {
  const { data, run } = useWorkspace();
  const [tab, setTab] = useState("reviews");
  const [id, setId] = useState("");
  const [reason, setReason] = useState("");
  const [title, setTitle] = useState("");
  const [body, setBody] = useState("");
  const [busy, setBusy] = useState(false);
  const reviews = useQuery({
    queryKey: ["reviews"],
    queryFn: api.reviews,
    enabled: data.user?.role === "admin",
    retry: false,
  });
  const selected =
    reviews.data?.find((p) => p.id === id) ||
    reviews.data?.find((p) => p.status === "pending") ||
    reviews.data?.[0];
  async function review(status: string) {
    if (!selected) return;
    setBusy(true);
    const done = await run(async () => {
      await api.review(selected.id, status, reason);
      return true;
    }, "审核操作已保存，作者会收到通知");
    setBusy(false);
    if (done) {
      setReason("");
      reviews.refetch();
    }
  }
  if (data.user?.role !== "admin") return <Empty title="需要管理员权限" />;
  return (
    <div className="page">
      <PageTitle
        title="管理后台"
        description="审核公开版本、管理上架内容和发布系统公告。"
        action={
          <span className="badge badge-blue">
            <ShieldCheck size={15} />
            管理员
          </span>
        }
      />
      <Tabs
        value={tab}
        onChange={setTab}
        items={[
          {
            id: "reviews",
            label: "发布审核",
            count:
              reviews.data?.filter((p) => p.status === "pending").length || 0,
          },
          { id: "announcements", label: "公告管理" },
        ]}
      />
      {tab === "reviews" ? (
        <div className="admin-layout">
          <section className="card">
            <div className="row between">
              <h3>提交记录</h3>
              <Button size="sm" onClick={() => reviews.refetch()}>
                <RefreshCw size={15} />
                刷新
              </Button>
            </div>
            {reviews.error && (
              <div className="alert alert-error">{reviews.error.message}</div>
            )}
            <table>
              <thead>
                <tr>
                  <th>Skill / 作者</th>
                  <th>版本</th>
                  <th>状态</th>
                  <th>提交时间</th>
                </tr>
              </thead>
              <tbody>
                {reviews.data?.map((p) => (
                  <tr
                    key={p.id}
                    className={selected?.id === p.id ? "selected-row" : ""}
                    onClick={() => setId(p.id)}
                  >
                    <td>
                      <b>{p.name}</b>
                      <p>{p.author}</p>
                    </td>
                    <td>v{p.version}</td>
                    <td>
                      <Badge
                        status={p.status === "pending" ? "review" : p.status}
                      >
                        {p.status === "pending" ? "待审核" : undefined}
                      </Badge>
                    </td>
                    <td>{fmt(p.createdAt)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
            {!reviews.data?.length && <Empty title="暂无提交记录" />}
          </section>
          <aside className="card review-detail">
            {selected ? (
              <>
                <h2>
                  {selected.name} · v{selected.version}
                </h2>
                <p>{selected.description}</p>
                <div className="all-files">
                  {selected.skill?.files.map((f) => (
                    <details key={f.path} open={f.path === "SKILL.md"}>
                      <summary>
                        <FileText size={15} />
                        {f.path}
                      </summary>
                      <pre>{f.encoding ? "二进制附件" : f.content}</pre>
                    </details>
                  ))}
                </div>
                <div className="field">
                  <label>审核意见 / 下架原因</label>
                  <textarea
                    value={reason}
                    onChange={(e) => setReason(e.target.value)}
                    rows={4}
                    placeholder="退回或下架时必须填写具体原因"
                  />
                </div>
                {selected.status === "pending" && (
                  <div className="row">
                    <Button
                      variant="danger"
                      disabled={busy || !reason.trim()}
                      onClick={() => review("rejected")}
                    >
                      <X size={17} />
                      退回修改
                    </Button>
                    <Button
                      variant="default"
                      disabled={busy}
                      onClick={() => review("approved")}
                    >
                      <Check size={17} />
                      通过并上架
                    </Button>
                  </div>
                )}
                {selected.status === "approved" && (
                  <Button
                    variant="danger"
                    disabled={busy || !reason.trim()}
                    onClick={() => review("withdrawn")}
                  >
                    下架此版本
                  </Button>
                )}
                {selected.reason && (
                  <div className="review-feedback">{selected.reason}</div>
                )}
              </>
            ) : (
              <Empty title="选择提交查看文件" />
            )}
          </aside>
        </div>
      ) : (
        <section className="card announcement-editor">
          <h2>发布系统公告</h2>
          <p>公告写入每个现有用户的消息中心，并向在线客户端实时推送。</p>
          <div className="field">
            <label>公告标题</label>
            <input
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="例如 SkillHub 新版本上线"
            />
          </div>
          <div className="field">
            <label>公告正文</label>
            <textarea
              rows={10}
              value={body}
              onChange={(e) => setBody(e.target.value)}
            />
          </div>
          <Button
            variant="default"
            disabled={!title.trim() || !body.trim() || busy}
            onClick={async () => {
              setBusy(true);
              const done = await run(async () => {
                await api.announce(title, body);
                return true;
              }, "公告已发布");
              setBusy(false);
              if (done) {
                setTitle("");
                setBody("");
              }
            }}
          >
            <Megaphone size={17} />
            向用户发布公告
          </Button>
        </section>
      )}
    </div>
  );
}
