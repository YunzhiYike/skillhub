import { useEffect, useId, useRef, type ReactNode } from "react";
import { GripVertical } from "lucide-react";
import { useLayoutPreference } from "../../lib/use-layout-preference";

export function EditorPanes({
  children,
}: {
  children: [ReactNode, ReactNode];
}) {
  const container = useRef<HTMLDivElement>(null);
  const [ratio, setRatio] = useLayoutPreference("editor-split", 50);
  const limits = useRef({ min: 25, max: 75 });
  const codeId = useId();
  const previewId = useId();
  const clamp = (value: number) =>
    Math.min(limits.current.max, Math.max(limits.current.min, value));

  useEffect(() => {
    const node = container.current;
    if (!node) return;
    const observer = new ResizeObserver(() => {
      const width = Math.max(1, node.clientWidth - 8);
      const min = Math.min(50, Math.max(25, (220 / width) * 100));
      limits.current = { min, max: 100 - min };
      setRatio((value) => Math.min(100 - min, Math.max(min, value)));
    });
    observer.observe(node);
    return () => observer.disconnect();
  }, [setRatio]);

  return (
    <div
      className="editor-panes"
      ref={container}
      style={{
        gridTemplateColumns: `minmax(0, ${clamp(ratio)}fr) 8px minmax(0, ${100 - clamp(ratio)}fr)`,
      }}
    >
      <div className="editor-pane" id={codeId}>
        {children[0]}
      </div>
      <div
        className="editor-resizer"
        role="separator"
        tabIndex={0}
        aria-label="调整编辑与预览宽度"
        aria-orientation="vertical"
        aria-controls={`${codeId} ${previewId}`}
        aria-valuemin={Math.round(limits.current.min)}
        aria-valuemax={Math.round(limits.current.max)}
        aria-valuenow={Math.round(clamp(ratio))}
        aria-valuetext={`编辑 ${Math.round(clamp(ratio))}%，预览 ${Math.round(100 - clamp(ratio))}%`}
        title="拖动调整宽度，双击恢复均分；方向键微调"
        onPointerDown={(event) => {
          if (event.button !== 0) return;
          event.preventDefault();
          event.currentTarget.focus();
          event.currentTarget.setPointerCapture(event.pointerId);
        }}
        onPointerMove={(event) => {
          if (!event.currentTarget.hasPointerCapture(event.pointerId)) return;
          const rect = container.current!.getBoundingClientRect();
          setRatio(
            clamp(
              ((event.clientX - rect.left - 4) / Math.max(1, rect.width - 8)) *
                100,
            ),
          );
        }}
        onPointerUp={(event) => {
          if (event.currentTarget.hasPointerCapture(event.pointerId))
            event.currentTarget.releasePointerCapture(event.pointerId);
        }}
        onDoubleClick={() => setRatio(50)}
        onKeyDown={(event) => {
          const step = event.shiftKey ? 10 : 2;
          const next =
            event.key === "ArrowLeft"
              ? ratio - step
              : event.key === "ArrowRight"
                ? ratio + step
                : event.key === "Home"
                  ? limits.current.min
                  : event.key === "End"
                    ? limits.current.max
                    : undefined;
          if (next === undefined) return;
          event.preventDefault();
          setRatio(clamp(next));
        }}
      >
        <GripVertical size={14} />
      </div>
      <div className="editor-pane" id={previewId}>
        {children[1]}
      </div>
    </div>
  );
}
