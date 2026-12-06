import {
  Code2,
  Palette,
  GitBranch,
  FileText,
  FlaskConical,
  ChartNoAxesColumn,
  Sparkles,
  Folder,
  Circle,
  Check,
  LoaderCircle,
  XCircle,
  AlertTriangle,
  ChevronDown,
  Box,
  Rss,
  Bot,
} from "lucide-react";
import type { ReactNode } from "react";
import type { Skill, Task } from "../lib/types";
import { statusLabel } from "../lib/types";
export function SkillIcon({
  name,
  small = false,
}: {
  name: string;
  small?: boolean;
}) {
  const Icon = name.includes("design")
    ? Palette
    : name.includes("git")
      ? GitBranch
      : name.includes("test")
        ? FlaskConical
        : name.includes("data")
          ? ChartNoAxesColumn
          : name.includes("doc")
            ? FileText
            : Code2;
  return (
    <span
      className={`skill-icon ${small ? "small" : ""} icon-${name.includes("git") ? "green" : name.includes("doc") ? "blue" : "purple"}`}
    >
      <Icon size={small ? 21 : 28} />
    </span>
  );
}
export function ChannelIcon({ id, size = 20 }: { id: string; size?: number }) {
  return (
    <span
      className={`channel-logo channel-${id}`}
      style={{ width: size, height: size, fontSize: size * 0.66 }}
    >
      {id === "codex" ? (
        <Code2 size={size * 0.8} />
      ) : id === "claude" ? (
        <Sparkles size={size * 0.9} />
      ) : id === "cursor" ? (
        <Box size={size * 0.85} />
      ) : id === "devin" ? (
        <Bot size={size * 0.85} />
      ) : id === "gemini" ? (
        "✦"
      ) : id === "deepseek" ? (
        "≈"
      ) : id === "wordbuy" ? (
        "W"
      ) : (
        "K"
      )}
    </span>
  );
}
export function ChannelTags({ ids }: { ids: string[] }) {
  return (
    <div className="channel-tags">
      {(ids || []).map((id) => (
        <span className="channel-tag" key={id}>
          <ChannelIcon id={id} size={14} />
          {(
            {
              codex: "Codex",
              cursor: "Cursor",
              claude: "Claude",
              devin: "Devin",
              deepseek: "DeepSeek",
              wordbuy: "Wordbuy",
              kimi: "Kimi",
              gemini: "Gemini",
            } as Record<string, string>
          )[id] || id}
        </span>
      ))}
    </div>
  );
}
export function Badge({
  status,
  children,
}: {
  status: string;
  children?: ReactNode;
}) {
  const color = [
    "synced",
    "detected",
    "configured",
    "completed",
    "approved",
    "active",
  ].includes(status)
    ? "green"
    : ["failed", "rejected", "conflict", "error"].includes(status)
      ? "red"
      : ["pending", "partial", "queued"].includes(status)
        ? "amber"
        : ["running", "review"].includes(status)
          ? "blue"
          : "muted";
  return (
    <span className={`badge badge-${color}`}>
      <i />
      {children || statusLabel[status] || status}
    </span>
  );
}
export function PageTitle({
  title,
  description,
  action,
}: {
  title: string;
  description: string;
  action?: ReactNode;
}) {
  return (
    <div className="page-heading">
      <div>
        <h1>{title}</h1>
        <p>{description}</p>
      </div>
      {action}
    </div>
  );
}
export function Tabs({
  items,
  value,
  onChange,
}: {
  items: { id: string; label: string; count?: number; icon?: ReactNode }[];
  value: string;
  onChange: (id: string) => void;
}) {
  return (
    <div className="tabs">
      {items.map((i) => (
        <button
          key={i.id}
          className={value === i.id ? "active" : ""}
          onClick={() => onChange(i.id)}
        >
          {i.icon}
          {i.label}
          {i.count !== undefined && <span className="count">{i.count}</span>}
        </button>
      ))}
    </div>
  );
}
export function Empty({
  title,
  description,
  action,
}: {
  title: string;
  description?: string;
  action?: ReactNode;
}) {
  return (
    <div className="empty">
      <span className="empty-icon">
        <Folder size={28} />
      </span>
      <h3>{title}</h3>
      {description && <p>{description}</p>}
      {action}
    </div>
  );
}
export function Progress({ value }: { value: number }) {
  return (
    <div className="progress">
      <div style={{ width: `${Math.min(100, Math.max(0, value))}%` }} />
    </div>
  );
}
export function TaskSymbol({ status }: { status: string }) {
  return status === "completed" ? (
    <Check size={17} className="text-green" />
  ) : status === "failed" ? (
    <XCircle size={17} className="text-red" />
  ) : status === "running" ? (
    <LoaderCircle size={17} className="spin text-purple" />
  ) : (
    <Circle size={15} className="muted" />
  );
}
export function TaskCard({
  task,
  children,
}: {
  task: Task;
  children?: ReactNode;
}) {
  return (
    <div className="task-card">
      <div className="row between">
        <div className="row">
          <span className="skill-icon small">
            <Rss size={22} />
          </span>
          <div>
            <h3>{task.title}</h3>
            <p>
              {task.items?.filter((i) => i.status === "completed").length || 0}{" "}
              / {task.items?.length || "—"} 项已完成
            </p>
          </div>
        </div>
        <Badge status={task.status} />
      </div>
      {["running", "queued"].includes(task.status) && (
        <Progress value={task.progress} />
      )}
      <div className="task-items">
        {task.items?.map((item, i) => (
          <div key={i}>
            <TaskSymbol status={item.status} />
            <span title={item.label}>{item.label}</span>
            {item.error && <small className="text-red">{item.error}</small>}
          </div>
        ))}
      </div>
      {task.error && (
        <div className="alert alert-error">
          <AlertTriangle size={17} />
          {task.error}
        </div>
      )}
      {children}
    </div>
  );
}
export function Select({
  value,
  onChange,
  options,
  label,
}: {
  value: string;
  onChange: (s: string) => void;
  options: { value: string; label: string }[];
  label: string;
}) {
  return (
    <label className="select-wrap">
      <span className="sr-only">{label}</span>
      <select
        aria-label={label}
        value={value}
        onChange={(e) => onChange(e.target.value)}
      >
        {options.map((o) => (
          <option key={o.value} value={o.value}>
            {o.label}
          </option>
        ))}
      </select>
      <ChevronDown size={14} />
    </label>
  );
}
export function MainFile({ skill }: { skill: Skill }) {
  return (
    <pre className="file-preview">
      {skill.files.find((f) => f.path === "SKILL.md")?.content || "暂无文件"}
    </pre>
  );
}
