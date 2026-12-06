import Editor, { loader } from "@monaco-editor/react";
import * as monaco from "monaco-editor/esm/vs/editor/editor.api.js";
import "monaco-editor/esm/vs/basic-languages/markdown/markdown.contribution";
import "monaco-editor/esm/vs/basic-languages/yaml/yaml.contribution";
import "monaco-editor/esm/vs/basic-languages/python/python.contribution";
import EditorWorker from "monaco-editor/esm/vs/editor/editor.worker?worker";
declare global {
  interface Window {
    MonacoEnvironment?: { getWorker: () => Worker };
  }
}
self.MonacoEnvironment = { getWorker: () => new EditorWorker() };
loader.config({ monaco });
export default function CodeEditor({
  path,
  value,
  onChange,
  dark,
}: {
  path: string;
  value: string;
  onChange: (s: string) => void;
  dark: boolean;
}) {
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
      onChange={(v) => onChange(v || "")}
      theme={dark ? "vs-dark" : "vs"}
      options={{
        minimap: { enabled: false },
        fontSize: 13,
        lineHeight: 23,
        wordWrap: "on",
        scrollBeyondLastLine: false,
        padding: { top: 16 },
        automaticLayout: true,
        tabSize: 2,
        renderLineHighlight: "none",
        overviewRulerLanes: 0,
        hideCursorInOverviewRuler: true,
        smoothScrolling: true,
      }}
    />
  );
}
