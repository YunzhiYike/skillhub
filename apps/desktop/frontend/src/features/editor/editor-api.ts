export interface EditTarget {
  path: string;
  document: string;
  content: string;
  start: number;
  end: number;
  version: number;
}

export interface CodeEditorHandle {
  capture: (scope: "selection" | "file") => EditTarget | null;
  apply: (target: EditTarget, replacement: string) => boolean;
  undo: () => void;
  redo: () => void;
}

export interface EditorState {
  selection: boolean;
  canUndo: boolean;
  canRedo: boolean;
}
