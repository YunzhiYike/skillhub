import * as Native from "../../wailsjs/go/bridge/App";
import type {
  ApplyRequest,
  ApplyTarget,
  Channel,
  Conflict,
  Project,
  Publication,
  Settings,
  Skill,
  Snapshot,
  Task,
  User,
  AIConfig,
  AIConfigInput,
  AIOptimizationRequest,
  AIOptimizationResult,
  AIOptimizationState,
  ProjectScanState,
  ProjectRulesRequest,
  ProjectRulesState,
} from "../lib/types";

declare global {
  interface Window {
    go?: { bridge?: { App?: unknown } };
    runtime?: { EventsOn: (name: string, cb: () => void) => () => void };
  }
}
const methods = Native as unknown as Record<
  string,
  (...args: unknown[]) => Promise<unknown>
>;
async function invoke<T>(method: string, ...args: unknown[]): Promise<T> {
  if (window.go?.bridge?.App) return (await methods[method](...args)) as T;
  if (!import.meta.env.DEV)
    throw new Error("桌面服务未就绪，请重新启动 SkillHub");
  const response = await fetch(`/local/${method}`, {
    method: "POST",
    headers: { "Content-Type": "application/json", "X-SkillHub-Preview": "1" },
    body: JSON.stringify(args),
  });
  const body = (await response.json()) as { data: T; error?: string };
  if (!response.ok) throw new Error(body.error || "本地服务暂时不可用");
  return body.data;
}
export const api = {
  scanProject: (id: string) => invoke<Task>("ScanProject", id),
  projectScanState: (id: string) =>
    invoke<ProjectScanState>("ProjectScanState", id),
  generateProjectRules: (request: ProjectRulesRequest) =>
    invoke<Task>("GenerateProjectRules", request),
  projectRulesState: (id: string) =>
    invoke<ProjectRulesState>("ProjectRulesState", id),
  saveProjectRules: (id: string, name: string, content: string) =>
    invoke<Skill>("SaveProjectRules", id, name, content),
  aiConfigs: () => invoke<AIConfig[]>("AIConfigs"),
  saveAIConfig: (config: AIConfigInput) => invoke<void>("SaveAIConfig", config),
  optimizeDocument: (request: AIOptimizationRequest) =>
    invoke<Task>("OptimizeDocument", request),
  aiOptimizationResult: (id: string) =>
    invoke<AIOptimizationResult>("AIOptimizationResult", id),
  aiOptimizationState: (id: string) =>
    invoke<AIOptimizationState>("AIOptimizationState", id),
  copyText: (text: string) =>
    window.go?.bridge?.App
      ? invoke<void>("CopyText", text)
      : navigator.clipboard.writeText(text),
  openExternal: (url: string) => invoke<void>("OpenExternal", url),
  snapshot: () => invoke<Snapshot>("Snapshot"),
  saveSkill: (s: Skill) => invoke<Skill>("SaveSkill", s),
  createCategory: (name: string) => invoke<string>("CreateCategory", name),
  deleteSkills: (ids: string[]) => invoke<void>("DeleteSkills", ids),
  favorite: (id: string, value: boolean) => invoke<void>("Favorite", id, value),
  versions: (id: string) => invoke<Skill[]>("Versions", id),
  import: (path: string) => invoke<Skill>("Import", path),
  chooseImport: (kind: string) => invoke<string>("ChooseImport", kind),
  export: (id: string) => invoke<string>("Export", id),
  chooseProject: () => invoke<string>("ChooseProject"),
  saveProject: (p: Project) => invoke<Project>("SaveProject", p),
  deleteProject: (id: string) => invoke<void>("DeleteProject", id),
  configureChannel: (c: Channel) => invoke<Channel>("ConfigureChannel", c),
  plan: (request: ApplyRequest) => invoke<ApplyTarget[]>("Plan", request),
  apply: (request: ApplyRequest) => invoke<Task>("Apply", request),
  uninstall: (id: string) => invoke<void>("Uninstall", id),
  globalStartupText: (id: string) => invoke<string>("GlobalStartupText", id),
  enableGlobalAutoload: (id: string) =>
    invoke<Task>("EnableGlobalAutoload", id),
  sync: () => invoke<Task>("Sync"),
  conflicts: () => invoke<Conflict[]>("Conflicts"),
  resolveConflict: (id: string, choice: string) =>
    invoke<void>("ResolveConflict", id, choice),
  retryTask: (id: string) => invoke<void>("RetryTask", id),
  cancelTask: (id: string) => invoke<void>("CancelTask", id),
  saveSettings: (settings: Settings) => invoke<void>("SaveSettings", settings),
  authenticate: (
    in_: { email: string; password: string; name: string },
    register: boolean,
  ) => invoke<User>("Authenticate", in_, register),
  logout: () => invoke<void>("Logout"),
  catalog: () => invoke<Skill[]>("Catalog"),
  favoriteMarketplace: (id: string, value: boolean) =>
    invoke<void>("FavoriteMarketplace", id, value),
  acquire: (id: string) => invoke<Skill>("Acquire", id),
  subscribe: (id: string, enabled: boolean) =>
    invoke<void>("Subscribe", id, enabled),
  publish: (id: string) => invoke<Publication>("Publish", id),
  savePublicationDraft: (id: string) =>
    invoke<Publication>("SavePublicationDraft", id),
  refreshCloud: () => invoke<void>("RefreshCloud"),
  readNotifications: (id: string) => invoke<void>("ReadNotifications", id),
  reviews: () => invoke<Publication[]>("Reviews"),
  review: (id: string, status: string, reason: string) =>
    invoke<void>("Review", id, status, reason),
  announce: (title: string, body: string) =>
    invoke<void>("Announce", title, body),
  openProject: (id: string) => invoke<void>("OpenProject", id),
};
