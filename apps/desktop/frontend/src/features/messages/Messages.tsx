import { useState } from "react";
import {
  Check,
  CheckCheck,
  CircleCheck,
  RefreshCw,
  Package,
  AlertTriangle,
  Megaphone,
  MoreHorizontal,
  Bell,
  X,
} from "lucide-react";
import { Button } from "../../components/ui/button";
import { Modal } from "../../components/ui/dialog";
import { Empty, PageTitle, Tabs, TaskCard } from "../../components/shared";
import { useWorkspace } from "../../lib/workspace";
import { api } from "../../bridge";
import { fmt, type Notice } from "../../lib/types";
export default function Messages() {
  const { data, run, showTasks } = useWorkspace();
  const [tab, setTab] = useState("all");
  const [notice, setNotice] = useState<Notice | null>(null);
  const [taskTab, setTaskTab] = useState("running");
  const types = [
    { id: "all", label: "全部" },
    { id: "unread", label: "未读" },
    { id: "announcement", label: "公告" },
    { id: "update", label: "版本更新" },
    { id: "review", label: "审核结果" },
    { id: "installation", label: "安装结果" },
    { id: "sync", label: "同步状态" },
  ];
  const filtered = data.notifications.filter(
    (n) => tab === "all" || (tab === "unread" ? !n.read : n.kind === tab),
  );
  function open(n: Notice) {
    setNotice(n);
    run(() => api.readNotifications(n.id));
  }
  const tasks = data.tasks.filter((t) =>
    taskTab === "running"
      ? ["running", "queued"].includes(t.status)
      : taskTab === "completed"
        ? t.status === "completed"
        : ["failed", "partial", "cancelled"].includes(t.status),
  );
  return (
    <div className="page messages-page">
      <div className="messages-layout">
        <section>
          <PageTitle
            title="消息中心"
            description="查看系统通知、审核结果、版本更新、安装与同步状态等重要消息。"
            action={
              <Button
                onClick={() =>
                  run(() => api.readNotifications("all"), "已全部标为已读")
                }
              >
                <CheckCheck size={17} />
                全部标为已读
              </Button>
            }
          />
          <Tabs
            value={tab}
            onChange={setTab}
            items={types.map((t) => ({
              ...t,
              count: data.notifications.filter(
                (n) =>
                  t.id === "all" ||
                  (t.id === "unread" ? !n.read : n.kind === t.id),
              ).length,
            }))}
          />
          <div className="notice-list">
            {filtered.map((n) => {
              const Icon =
                n.kind === "review"
                  ? CircleCheck
                  : n.kind === "update"
                    ? RefreshCw
                    : n.kind === "installation"
                      ? Package
                      : n.kind === "sync"
                        ? AlertTriangle
                        : Megaphone;
              return (
                <button
                  key={n.id}
                  className={`notice ${!n.read ? "unread" : ""}`}
                  onClick={() => open(n)}
                >
                  {!n.read && <i className="unread-dot" />}
                  <span className={`notice-icon notice-${n.kind}`}>
                    <Icon size={29} />
                  </span>
                  <div className="notice-body">
                    <div className="row between">
                      <h3>{n.title}</h3>
                      <small>{fmt(n.createdAt)}</small>
                    </div>
                    <p>{n.body}</p>
                    <span className="notice-tag">
                      {types.find((t) => t.id === n.kind)?.label || "系统通知"}
                    </span>
                  </div>
                  <MoreHorizontal size={18} />
                </button>
              );
            })}
            {!filtered.length && (
              <Empty
                title="暂时没有消息"
                description="应用结果、同步状态与云端通知将在这里保留。"
              />
            )}
          </div>
        </section>
        <aside className="message-tasks">
          <div className="row between">
            <h1>任务中心</h1>
            <Button size="sm" variant="ghost" onClick={showTasks}>
              查看全部
            </Button>
          </div>
          <p className="muted">管理应用、同步等后台任务的执行进度与结果。</p>
          <Tabs
            value={taskTab}
            onChange={setTaskTab}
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
                count: data.tasks.filter((t) => t.status === "completed")
                  .length,
              },
              {
                id: "failed",
                label: "失败",
                count: data.tasks.filter((t) =>
                  ["failed", "partial", "cancelled"].includes(t.status),
                ).length,
              },
            ]}
          />
          {tasks.slice(0, 5).map((t) => (
            <TaskCard key={t.id} task={t}>
              {["failed", "partial", "cancelled"].includes(t.status) && (
                <Button
                  variant="soft"
                  size="sm"
                  onClick={() =>
                    run(() => api.retryTask(t.id), "已重新加入任务队列")
                  }
                >
                  <RefreshCw size={15} />
                  重试任务
                </Button>
              )}
            </TaskCard>
          ))}
          {!tasks.length && (
            <Empty
              title="暂无此类任务"
              description="任务进度与结果会自动更新。"
            />
          )}
        </aside>
      </div>
      <Modal
        open={!!notice}
        onClose={() => setNotice(null)}
        title={notice?.title || "消息详情"}
        description={notice ? fmt(notice.createdAt) : ""}
      >
        <div className="notice-full">{notice?.body}</div>
        <div className="modal-actions">
          <Button onClick={() => setNotice(null)}>
            <Check size={16} />
            已读，关闭
          </Button>
        </div>
      </Modal>
    </div>
  );
}
