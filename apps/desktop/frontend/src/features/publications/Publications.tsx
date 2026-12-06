import { useState } from "react";
import {
  Send,
  Pencil,
  Info,
  Check,
  Circle,
  AlertCircle,
  Clock3,
  FileText,
  RefreshCw,
  LoaderCircle,
} from "lucide-react";
import { Button } from "../../components/ui/button";
import { Modal } from "../../components/ui/dialog";
import {
  Badge,
  Empty,
  PageTitle,
  SkillIcon,
  Tabs,
} from "../../components/shared";
import { useWorkspace } from "../../lib/workspace";
import { api } from "../../bridge";
import { fmt } from "../../lib/types";
export default function Publications() {
  const { data, run, edit, showAccount } = useWorkspace();
  const [tab, setTab] = useState("all");
  const [id, setId] = useState("");
  const [publishOpen, setPublishOpen] = useState(false);
  const [skillId, setSkillId] = useState("");
  const [checked, setChecked] = useState(false);
  const [busy, setBusy] = useState(false);
  const filtered = data.publications.filter(
    (p) => tab === "all" || p.status === tab,
  );
  const selected = data.publications.find((p) => p.id === id) || filtered[0];
  const skill = data.skills.find((s) => s.id === skillId);
  function publish() {
    if (!data.user) {
      showAccount();
      return;
    }
    setSkillId(data.skills[0]?.id || "");
    setChecked(false);
    setPublishOpen(true);
  }
  async function submit() {
    setBusy(true);
    const p = await run(
      () => api.publish(skillId),
      "已提交审核，审核通过后会公开到广场",
    );
    setBusy(false);
    if (p) {
      setId(p.id);
      setPublishOpen(false);
    }
  }
  return (
    <div className="page publications-page">
      <div className="publication-layout">
        <section>
          <PageTitle
            title="我的发布"
            description="管理已提交的 Skill 发布记录，查看审核进度、发布状态与版本信息。"
            action={
              <Button variant="default" onClick={publish}>
                <Send size={18} />
                发布 Skill
              </Button>
            }
          />
          <Tabs
            value={tab}
            onChange={setTab}
            items={[
              { id: "all", label: "全部", count: data.publications.length },
              {
                id: "draft",
                label: "草稿",
                count: data.publications.filter((p) => p.status === "draft")
                  .length,
              },
              {
                id: "pending",
                label: "审核中",
                count: data.publications.filter((p) => p.status === "pending")
                  .length,
              },
              {
                id: "approved",
                label: "已发布",
                count: data.publications.filter((p) => p.status === "approved")
                  .length,
              },
              {
                id: "rejected",
                label: "未通过",
                count: data.publications.filter((p) => p.status === "rejected")
                  .length,
              },
            ]}
          />
          <div className="card publication-table">
            <table>
              <thead>
                <tr>
                  <th>Skill 名称</th>
                  <th>版本</th>
                  <th>审核状态</th>
                  <th>提交时间</th>
                  <th>操作</th>
                </tr>
              </thead>
              <tbody>
                {filtered.map((p) => (
                  <tr
                    key={p.id}
                    className={selected?.id === p.id ? "selected-row" : ""}
                    onClick={() => setId(p.id)}
                  >
                    <td>
                      <div className="row">
                        <SkillIcon name={p.name} small />
                        <div>
                          <b>{p.name}</b>
                          <p className="cell-description">{p.description}</p>
                        </div>
                      </div>
                    </td>
                    <td>v{p.version}</td>
                    <td>
                      <Badge
                        status={p.status === "pending" ? "review" : p.status}
                      >
                        {p.status === "pending" ? "审核中" : undefined}
                      </Badge>
                    </td>
                    <td>{fmt(p.createdAt)}</td>
                    <td>
                      <Button size="sm" onClick={() => setId(p.id)}>
                        查看详情
                      </Button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
            {!filtered.length && (
              <Empty
                title={data.user ? "还没有发布记录" : "登录后发布你的 Skills"}
                description="将你的优质技能分享给社区，每个公开版本都需要审核。"
                action={
                  <Button variant="default" onClick={publish}>
                    <Send size={16} />
                    发布第一个 Skill
                  </Button>
                }
              />
            )}
          </div>
          <div className="row between table-bottom">
            <small>共 {filtered.length} 条</small>
            <Button
              size="sm"
              onClick={() => run(api.refreshCloud, "已刷新审核结果")}
            >
              <RefreshCw size={14} />
              刷新状态
            </Button>
          </div>
        </section>
        <aside className="card publication-detail">
          <h3 className="row">
            <FileText size={22} />
            发布详情
          </h3>
          {selected ? (
            <>
              <div className="row publication-summary">
                <SkillIcon name={selected.name} />
                <div>
                  <h2>{selected.name}</h2>
                  <p>{selected.description}</p>
                </div>
                <Badge
                  status={
                    selected.status === "pending" ? "review" : selected.status
                  }
                >
                  {selected.status === "pending" ? "审核中" : undefined}
                </Badge>
              </div>
              <div className="publication-metadata">
                <span>
                  版本：<b>v{selected.version}</b>
                </span>
                <span>
                  技能 ID：<code>{selected.skillId.slice(0, 16)}</code>
                </span>
              </div>
              <section>
                <h3 className="section-title">审核流程</h3>
                <div className="review-timeline">
                  <div className="done">
                    <Check />
                    <b>已提交</b>
                    <small>{fmt(selected.createdAt)}</small>
                  </div>
                  <div
                    className={
                      selected.status === "pending" ? "current" : "done"
                    }
                  >
                    <Circle />
                    <b>
                      {selected.status === "rejected" ? "审核退回" : "审核中"}
                    </b>
                    <small>
                      {selected.reviewedAt
                        ? fmt(selected.reviewedAt)
                        : "等待管理员处理"}
                    </small>
                  </div>
                  <div className={selected.status === "approved" ? "done" : ""}>
                    <Circle />
                    <b>发布</b>
                    <small>
                      {selected.status === "approved" ? "已在广场公开" : "—"}
                    </small>
                  </div>
                </div>
              </section>
              <div className="alert alert-info">
                <Info size={20} />
                <div>
                  <b>更新版本需要重新审核</b>
                  <small>
                    新版本通过前，原有公开版本继续可用。审核内容与公开文件使用同一份版本快照。
                  </small>
                </div>
              </div>
              <section>
                <h3 className="section-title">审核意见</h3>
                {selected.reason ? (
                  <div
                    className={`review-feedback ${selected.status === "rejected" ? "rejected" : ""}`}
                  >
                    <AlertCircle size={19} />
                    <p>{selected.reason}</p>
                  </div>
                ) : (
                  <p className="muted">
                    {selected.status === "pending"
                      ? "审核员尚未提交意见。"
                      : "当前版本没有补充审核意见。"}
                  </p>
                )}
              </section>
              <section>
                <h3 className="section-title">发布文件</h3>
                <div className="file-tree">
                  {selected.skill?.files.map((f) => (
                    <div key={f.path}>
                      <FileText size={15} />
                      {f.path}
                    </div>
                  ))}
                </div>
              </section>
              <div className="publication-detail-actions">
                <Button
                  onClick={() => {
                    const local = data.skills.find(
                      (s) => s.id === selected.skillId,
                    );
                    if (local) edit(local);
                  }}
                  disabled={!data.skills.some((s) => s.id === selected.skillId)}
                >
                  <Pencil size={17} />
                  编辑本地版本
                </Button>
                <Button variant="default" onClick={publish}>
                  <Send size={17} />
                  提交新版本
                </Button>
              </div>
            </>
          ) : (
            <Empty
              title="选择一条发布记录"
              description="这里会显示版本文件、审核进度和反馈。"
            />
          )}
        </aside>
      </div>
      <Modal
        open={publishOpen}
        onClose={() => setPublishOpen(false)}
        title="发布 Skill 到技能广场"
        description="提交当前版本快照，经管理员审核通过后公开。"
        wide
      >
        <div className="publish-form">
          <div className="field">
            <label>选择个人 Skill</label>
            <select
              value={skillId}
              onChange={(e) => setSkillId(e.target.value)}
            >
              {data.skills.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.name} · v{s.version}
                </option>
              ))}
            </select>
          </div>
          {skill && (
            <>
              <div className="row">
                <SkillIcon name={skill.name} />
                <div>
                  <h3>{skill.name}</h3>
                  <p>{skill.description}</p>
                </div>
                <span className="version">v{skill.version}</span>
              </div>
              <h4>将公开以下 {skill.files.length} 个文件</h4>
              <div className="publish-files">
                {skill.files.map((f) => (
                  <div key={f.path}>
                    <FileText size={15} />
                    {f.path}
                    <small>
                      {(
                        new TextEncoder().encode(f.content).length / 1024
                      ).toFixed(1)}{" "}
                      KB
                    </small>
                  </div>
                ))}
              </div>
              <div className="alert alert-info">
                <Info size={18} />
                如需修改说明或版本号，请先在编辑器保存，再提交审核。
              </div>
              <label className="check-label">
                <input
                  type="checkbox"
                  checked={checked}
                  onChange={(e) => setChecked(e.target.checked)}
                />
                我确认拥有这些内容的发布权，且文件不包含密钥、个人隐私或私有配置。
              </label>
            </>
          )}
        </div>
        <div className="modal-actions">
          <Button onClick={() => setPublishOpen(false)}>取消</Button>
          <Button
            disabled={!skill || busy}
            onClick={async () => {
              const draft = await run(
                () => api.savePublicationDraft(skillId),
                "发布草稿已保存",
              );
              if (draft) {
                setId(draft.id);
                setPublishOpen(false);
              }
            }}
          >
            保存草稿
          </Button>
          <Button
            variant="default"
            disabled={!skill || !checked || busy}
            onClick={submit}
          >
            {busy ? (
              <LoaderCircle size={17} className="spin" />
            ) : (
              <Send size={17} />
            )}
            提交审核
          </Button>
        </div>
      </Modal>
    </div>
  );
}
