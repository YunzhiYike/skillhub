import Editor, { loader } from "@monaco-editor/react";
import * as monaco from "monaco-editor/esm/vs/editor/editor.api.js";
import "monaco-editor/esm/vs/basic-languages/markdown/markdown.contribution";
import "monaco-editor/esm/vs/basic-languages/yaml/yaml.contribution";
import "monaco-editor/esm/vs/basic-languages/python/python.contribution";
import EditorWorker from "monaco-editor/esm/vs/editor/editor.worker?worker";
import { useImperativeHandle, useRef, useEffect, type Ref } from "react";
import type { CodeEditorHandle, EditorState } from "./editor-api";
declare global {
  interface Window {
    MonacoEnvironment?: { getWorker: () => Worker };
  }
}
self.MonacoEnvironment = { getWorker: () => new EditorWorker() };
loader.config({ monaco });
for (const dark of [false, true]) {
  const palette = dark
    ? {
        background: "#1c1e28",
        text: "#dce0ec",
        muted: "#81889b",
        purple: "#c1a6ff",
        blue: "#8db4ff",
        green: "#8ed6b0",
        amber: "#e5bb84",
        line: "#353744",
        selection: "#45385f",
      }
    : {
        background: "#ffffff",
        text: "#293244",
        muted: "#7c8596",
        purple: "#7145b9",
        blue: "#3264b5",
        green: "#2e7656",
        amber: "#996329",
        line: "#e3e5ee",
        selection: "#e5ddfa",
      };
  monaco.editor.defineTheme(`skillhub-${dark ? "dark" : "light"}`, {
    base: dark ? "vs-dark" : "vs",
    inherit: true,
    rules: [
      { token: "", foreground: palette.text.slice(1) },
      { token: "comment", foreground: palette.muted.slice(1) },
      { token: "keyword", foreground: palette.purple.slice(1) },
      { token: "string", foreground: palette.green.slice(1) },
      { token: "number", foreground: palette.amber.slice(1) },
      { token: "type", foreground: palette.blue.slice(1) },
      { token: "keyword.md", foreground: palette.purple.slice(1) },
      { token: "string.md", foreground: palette.green.slice(1) },
      { token: "string.link.md", foreground: palette.blue.slice(1) },
    ],
    colors: {
      "editor.background": palette.background,
      "editor.foreground": palette.text,
      "editorLineNumber.foreground": palette.muted,
      "editorLineNumber.activeForeground": palette.text,
      "editorCursor.foreground": palette.purple,
      "editor.selectionBackground": palette.selection,
      "editor.inactiveSelectionBackground": palette.selection,
      "editor.lineHighlightBackground": dark ? "#232632" : "#f5f6fa",
      "editorIndentGuide.background1": palette.line,
      "editorWhitespace.foreground": palette.line,
      "editorWidget.background": palette.background,
      "editorWidget.border": palette.line,
      "editorGutter.background": palette.background,
      "editorOverviewRuler.border": palette.background,
      "scrollbarSlider.background": dark ? "#81889b30" : "#7c859630",
      "scrollbarSlider.hoverBackground": dark ? "#81889b60" : "#7c859660",
    },
  });
}
export default function CodeEditor({
  path,
  value,
  onChange,
  dark,
  ref,
  onState,
}: {
  path: string;
  value: string;
  onChange: (s: string) => void;
  dark: boolean;
  ref?: Ref<CodeEditorHandle>;
  onState?: (state: EditorState) => void;
}) {
  const editorRef = useRef<monaco.editor.IStandaloneCodeEditor | null>(null);
  const stateRef = useRef(onState);
  stateRef.current = onState;
  const disposables = useRef<monaco.IDisposable[]>([]);
  useEffect(
    () => () => {
      disposables.current.forEach((d) => d.dispose());
      editorRef.current = null;
    },
    [],
  );
  useImperativeHandle(
    ref,
    () => ({
      capture(scope) {
        const editor = editorRef.current;
        const model = editor?.getModel();
        const selection = editor?.getSelection();
        if (
          !model ||
          !selection ||
          (scope === "selection" && selection.isEmpty())
        )
          return null;
        const range = scope === "file" ? model.getFullModelRange() : selection;
        return {
          path: model.uri.toString(),
          document: model.getValue(),
          content: model.getValueInRange(range),
          start: model.getOffsetAt(range.getStartPosition()),
          end: model.getOffsetAt(range.getEndPosition()),
          version: model.getVersionId(),
        };
      },
      apply(target, replacement) {
        const editor = editorRef.current;
        const model = editor?.getModel();
        if (
          !editor ||
          !model ||
          model.uri.toString() !== target.path ||
          model.getVersionId() !== target.version ||
          model.getValue() !== target.document
        )
          return false;
        const start = model.getPositionAt(target.start),
          end = model.getPositionAt(target.end);
        editor.pushUndoStop();
        editor.executeEdits("ai-optimization", [
          {
            range: new monaco.Range(
              start.lineNumber,
              start.column,
              end.lineNumber,
              end.column,
            ),
            text: replacement,
            forceMoveMarkers: true,
          },
        ]);
        editor.pushUndoStop();
        editor.focus();
        return true;
      },
      undo() {
        editorRef.current?.trigger("toolbar", "undo", null);
        editorRef.current?.focus();
      },
      redo() {
        editorRef.current?.trigger("toolbar", "redo", null);
        editorRef.current?.focus();
      },
    }),
    [],
  );
  const language = path.endsWith(".md")
    ? "markdown"
    : path.endsWith(".py")
      ? "python"
      : path.endsWith(".yaml") || path.endsWith(".yml")
        ? "yaml"
        : "plaintext";
  return (
    <Editor
      height="100%"
      path={path}
      language={language}
      value={value}
      onMount={(editor) => {
        disposables.current.forEach((d) => d.dispose());
        editorRef.current = editor;
        const emit = () => {
          const model = editor.getModel();
          stateRef.current?.({
            selection:
              !!editor.getSelection() && !editor.getSelection()!.isEmpty(),
            canUndo: model?.canUndo() || false,
            canRedo: model?.canRedo() || false,
          });
        };
        disposables.current = [
          editor.onDidChangeCursorSelection(emit),
          editor.onDidChangeModel(emit),
          editor.onDidChangeModelContent(() => queueMicrotask(emit)),
        ];
        emit();
      }}
      onChange={(v) => onChange(v || "")}
      theme={dark ? "skillhub-dark" : "skillhub-light"}
      options={{
        ariaLabel: "Skill 文件编辑器",
        minimap: { enabled: false },
        fontSize: 14,
        lineHeight: 24,
        fontFamily: '"SFMono-Regular", Consolas, "Liberation Mono", monospace',
        wordWrap: "on",
        scrollBeyondLastLine: false,
        padding: { top: 16 },
        automaticLayout: true,
        tabSize: 2,
        renderLineHighlight: "gutter",
        guides: { indentation: false },
        unicodeHighlight: { ambiguousCharacters: false, nonBasicASCII: false },
        scrollbar: { verticalScrollbarSize: 8, horizontalScrollbarSize: 8 },
        overviewRulerLanes: 0,
        hideCursorInOverviewRuler: true,
        smoothScrolling: true,
      }}
    />
  );
}
