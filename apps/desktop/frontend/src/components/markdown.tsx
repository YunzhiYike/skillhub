import Markdown from "react-markdown";
import remarkGfm from "remark-gfm";
import rehypeHighlight from "rehype-highlight";
import { api } from "../bridge";
import type { SkillFile } from "../lib/types";

// User content never navigates the privileged WebView to a remote document.
export function MarkdownView({
  children,
  files = [],
}: {
  children: string;
  files?: SkillFile[];
}) {
  return (
    <Markdown
      remarkPlugins={[remarkGfm]}
      rehypePlugins={[[rehypeHighlight, { detect: false }]]}
      components={{
        table: ({ children }) => (
          <div className="markdown-table-scroll">
            <table>{children}</table>
          </div>
        ),
        a: ({ href, children }) => (
          <a
            href={href}
            onClick={(event) => {
              event.preventDefault();
              if (!href || !/^https?:\/\//i.test(href)) return;
              if (window.go?.bridge?.App) {
                void api.openExternal(href);
              } else {
                window.open(href, "_blank", "noopener,noreferrer");
              }
            }}
          >
            {children}
          </a>
        ),
        img: ({ src, alt }) => {
          const file = files.find((f) => f.path === src);
          const ext = src?.split(".").at(-1)?.toLowerCase();
          if (
            !file ||
            file.encoding !== "base64" ||
            !ext ||
            !["png", "jpg", "jpeg", "gif", "webp", "avif"].includes(ext)
          )
            return <span className="muted">[图片：{alt || src}]</span>;
          return (
            <img
              src={`data:image/${ext === "jpg" ? "jpeg" : ext};base64,${file.content}`}
              alt={alt || "Skill 附件"}
              style={{ maxWidth: "100%" }}
            />
          );
        },
      }}
    >
      {children}
    </Markdown>
  );
}
