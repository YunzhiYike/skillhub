import { createContext, useContext } from "react";
import type { Snapshot, Skill, Page } from "./types";
export interface Workspace {
  data: Snapshot;
  navigate: (page: Page) => void;
  edit: (skill: Skill) => void;
  apply: (
    ids?: string[],
    projectId?: string,
    channelId?: string,
    scope?: "project" | "global",
  ) => void;
  importSkill: () => void;
  create: () => void;
  showTasks: () => void;
  showAccount: () => void;
  run: <T>(fn: () => Promise<T>, success?: string) => Promise<T | undefined>;
  refresh: () => void;
  notify: (text: string, error?: boolean) => void;
}
export const WorkspaceContext = createContext<Workspace | null>(null);
export function useWorkspace() {
  const value = useContext(WorkspaceContext);
  if (!value) throw new Error("工作区未初始化");
  return value;
}
