export interface SkillFile {
  path: string;
  content: string;
  encoding?: string;
}
export interface Skill {
  id: string;
  name: string;
  description: string;
  category: string;
  version: string;
  tags: string[];
  channels: string[];
  files: SkillFile[];
  favorite: boolean;
  source: string;
  upstreamId?: string;
  upstreamHash?: string;
  author: string;
  updatedAt: string;
  lastUsedAt?: string;
  syncStatus: string;
  cloudRevision: number;
  hash: string;
  changeNote: string;
  downloads: number;
  subscribed: boolean;
}
export interface Project {
  id: string;
  name: string;
  path: string;
  channels: string[];
  updatedAt: string;
}
export interface Channel {
  autoLoadMode: "file" | "manual";
  startupFile: string;
  id: string;
  name: string;
  description: string;
  path: string;
  projectDir: string;
  status: string;
  capability: string;
  version: string;
}
export interface Installation {
  activationStatus?: string;
  startupFile?: string;
  startupError?: string;
  id: string;
  skillId: string;
  name: string;
  version: string;
  projectId: string;
  channelId: string;
  scope: string;
  path: string;
  hash: string;
  updatedAt: string;
  baseDir: string;
  relativePath: string;
  backupPath: string;
}
export interface Task {
  id: string;
  kind: string;
  title: string;
  status: string;
  progress: number;
  items: { label: string; status: string; error?: string }[];
  error: string;
  createdAt: string;
  updatedAt: string;
}
export interface Notice {
  id: string;
  kind: string;
  title: string;
  body: string;
  resourceId: string;
  read: boolean;
  createdAt: string;
}
export interface Publication {
  id: string;
  skillId: string;
  name: string;
  description: string;
  version: string;
  status: string;
  reason: string;
  author: string;
  createdAt: string;
  reviewedAt: string;
  skill?: Skill;
}
export interface Settings {
  theme: "light" | "dark" | "system";
  autoSync: boolean;
  cloudUrl: string;
  deviceName: string;
}
export interface AIConfig {
  provider: string;
  name: string;
  baseUrl: string;
  model: string;
  hasKey: boolean;
}
export interface AIConfigInput {
  provider: string;
  baseUrl: string;
  model: string;
  apiKey: string;
  clearKey: boolean;
}
export interface AIOptimizationRequest {
  provider: string;
  filePath: string;
  scope: "selection" | "file";
  content: string;
  instruction: string;
}
export interface AIOptimizationResult {
  taskId: string;
  provider: string;
  model: string;
  original: string;
  content: string;
}
export interface AIOptimizationState {
  task: Task;
  result?: AIOptimizationResult;
}
export interface ProjectEvidence {
  path: string;
  kind: string;
  content: string;
  truncated: boolean;
  redacted: boolean;
}
export interface ProjectScan {
  id: string;
  projectId: string;
  projectName: string;
  createdAt: string;
  filesVisited: number;
  skipped: number;
  limited: boolean;
  languages: { name: string; files: number }[];
  frameworks: { name: string; evidence: string }[];
  commands: { directory: string; command: string; evidence: string }[];
  paths: string[];
  files: ProjectEvidence[];
  notes: string[];
}
export interface ProjectScanState {
  task: Task;
  scan?: ProjectScan;
}
export interface ProjectRulesRequest {
  scanId: string;
  provider: string;
  paths: string[];
  instruction: string;
}
export interface ProjectRulesResult {
  retrievalBytes?: number;
  modelRounds?: number;
  promptTokens?: number;
  completionTokens?: number;
  toolTrace?: {
    tool: string;
    arguments: string;
    bytes: number;
    error: boolean;
  }[];
  taskId: string;
  projectId: string;
  projectName: string;
  scanId: string;
  provider: string;
  model: string;
  content: string;
  sources: string[];
}
export interface ProjectRulesState {
  task: Task;
  result?: ProjectRulesResult;
}
export interface User {
  id: string;
  email: string;
  name: string;
  role: string;
}
export interface Snapshot {
  categories: string[];
  skills: Skill[];
  projects: Project[];
  channels: Channel[];
  installations: Installation[];
  tasks: Task[];
  notifications: Notice[];
  publications: Publication[];
  settings: Settings;
  user: User | null;
  dataDir: string;
  cloudConnected: boolean;
  lastSync: string;
}
export interface ApplyRequest {
  skillIds: string[];
  projectIds: string[];
  channelIds: string[];
  scope: "project" | "global";
  overwrite: boolean;
}
export interface ApplyTarget {
  startupFile?: string;
  startupNote?: string;
  skillId: string;
  skillName: string;
  projectId: string;
  channelId: string;
  scope: string;
  path: string;
  status: string;
  reason: string;
}
export interface Conflict {
  id: string;
  local: Skill;
  remote: { skill: Skill; revision: number; updatedAt: string };
}
export type Page =
  | "dashboard"
  | "skills"
  | "projects"
  | "channels"
  | "sync"
  | "marketplace"
  | "publications"
  | "messages"
  | "editor"
  | "settings"
  | "admin";
export function newSkill(): Skill {
  return {
    id: "",
    name: "",
    description: "",
    category: "开发工具",
    version: "1.0.0",
    tags: [],
    channels: ["codex", "cursor", "claude", "devin"],
    files: [
      {
        path: "SKILL.md",
        content:
          "---\nname: my-skill\ndescription: 描述这个 Skill 的用途\n---\n\n# 我的 Skill\n\n## 使用方式\n\n请在这里填写技能说明。\n",
      },
    ],
    favorite: false,
    source: "personal",
    author: "",
    updatedAt: "",
    syncStatus: "pending",
    cloudRevision: 0,
    hash: "",
    changeNote: "",
    downloads: 0,
    subscribed: false,
  };
}
export const fmt = (s: string) =>
  s
    ? new Date(s).toLocaleString("zh-CN", {
        month: "2-digit",
        day: "2-digit",
        hour: "2-digit",
        minute: "2-digit",
        hour12: false,
      })
    : "—";
export const statusLabel: Record<string, string> = {
  draft: "草稿",
  local: "仅本地",
  pending: "待同步",
  synced: "已同步",
  conflict: "同步冲突",
  detected: "已检测",
  configured: "已配置",
  unconfigured: "未配置",
  queued: "等待中",
  running: "执行中",
  completed: "已完成",
  failed: "失败",
  partial: "部分成功",
  cancelled: "已取消",
  approved: "已发布",
  rejected: "未通过",
  withdrawn: "已下架",
  new: "新增",
  unsupported: "不兼容",
  error: "失败",
};
