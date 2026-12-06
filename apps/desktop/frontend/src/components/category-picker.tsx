import { useEffect, useId, useRef, useState } from "react";
import {
  Check,
  ChevronDown,
  Folder,
  LoaderCircle,
  Plus,
  Search,
} from "lucide-react";
import { api } from "../bridge";
import { useWorkspace } from "../lib/workspace";

export function CategoryPicker({
  value,
  onChange,
  id,
  label = "分类",
}: {
  value: string;
  onChange: (name: string) => void;
  id?: string;
  label?: string;
}) {
  const { data, run } = useWorkspace();
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const [creating, setCreating] = useState(false);
  const [busy, setBusy] = useState(false);
  const [active, setActive] = useState(0);
  const root = useRef<HTMLDivElement>(null);
  const input = useRef<HTMLInputElement>(null);
  const trigger = useRef<HTMLButtonElement>(null);
  const uid = useId();
  const options = [
    ...new Set([...(data.categories || []), ...(value ? [value] : [])]),
  ];
  const filtered = options.filter((name) =>
    name.toLocaleLowerCase().includes(query.trim().toLocaleLowerCase()),
  );
  const name = query.trim();
  const canCreate =
    name.length > 0 && Array.from(name).length <= 32 && !options.includes(name);
  useEffect(() => {
    if (!open) return;
    input.current?.focus();
    function outside(event: PointerEvent) {
      if (!root.current?.contains(event.target as Node)) setOpen(false);
    }
    document.addEventListener("pointerdown", outside);
    return () => document.removeEventListener("pointerdown", outside);
  }, [open]);
  function close() {
    setOpen(false);
    trigger.current?.focus();
  }
  function select(name: string) {
    onChange(name);
    close();
  }
  async function create() {
    if (!canCreate || busy) return;
    setBusy(true);
    const saved = await run(() => api.createCategory(name), "分类已创建");
    setBusy(false);
    if (saved) select(saved);
  }
  return (
    <div
      className="category-picker"
      ref={root}
      data-escape-layer={open ? "open" : undefined}
    >
      <button
        id={id}
        ref={trigger}
        type="button"
        className={`category-trigger ${open ? "is-open" : ""}`}
        aria-label={label}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-controls={`${uid}-list`}
        onClick={() => {
          setOpen(!open);
          setQuery("");
          setCreating(false);
          setActive(0);
        }}
      >
        <span className="category-folder">
          <Folder size={18} />
        </span>
        <span>{value || "选择分类"}</span>
        <ChevronDown size={17} className="category-chevron" />
      </button>
      {open && (
        <div className="category-popover">
          <div className="category-search">
            <Search size={16} />
            <input
              ref={input}
              role="combobox"
              aria-label={creating ? "新分类名称" : "搜索或新建分类"}
              aria-expanded={open}
              aria-controls={`${uid}-list`}
              aria-autocomplete="list"
              aria-activedescendant={
                !creating && filtered[active] ? `${uid}-${active}` : undefined
              }
              placeholder={creating ? "输入新分类名称…" : "搜索或输入新分类…"}
              value={query}
              maxLength={64}
              onChange={(e) => {
                setQuery(e.target.value);
                setActive(0);
              }}
              onKeyDown={(e) => {
                if (e.nativeEvent.isComposing) return;
                if (e.key === "Escape") {
                  e.preventDefault();
                  e.stopPropagation();
                  close();
                }
                if (e.key === "ArrowDown" || e.key === "ArrowUp") {
                  e.preventDefault();
                  setActive((n) =>
                    Math.max(
                      0,
                      Math.min(
                        filtered.length - 1,
                        n + (e.key === "ArrowDown" ? 1 : -1),
                      ),
                    ),
                  );
                }
                if (e.key === "Enter") {
                  e.preventDefault();
                  if (!creating && filtered[active]) select(filtered[active]);
                  else void create();
                }
              }}
            />
          </div>
          <div
            id={`${uid}-list`}
            role="listbox"
            aria-label="可选分类"
            className="category-options"
          >
            {!creating &&
              filtered.map((c, index) => (
                <button
                  type="button"
                  tabIndex={-1}
                  role="option"
                  id={`${uid}-${index}`}
                  aria-selected={value === c}
                  key={c}
                  className={`${value === c ? "selected" : ""} ${index === active ? "highlighted" : ""}`}
                  onMouseEnter={() => setActive(index)}
                  onClick={() => select(c)}
                >
                  <Folder size={16} />
                  <span>{c}</span>
                  {value === c && <Check size={16} />}
                </button>
              ))}
            {!creating && !filtered.length && (
              <p className="category-empty">还没有这个分类，可以直接创建</p>
            )}
            {creating && (
              <p className="category-empty">分类支持中文，最多 32 个字符</p>
            )}
          </div>
          <button
            type="button"
            className="category-add"
            disabled={busy || ((creating || !!name) && !canCreate)}
            onClick={() => {
              if (canCreate) void create();
              else {
                setCreating(true);
                input.current?.focus();
              }
            }}
          >
            {busy ? (
              <LoaderCircle size={16} className="spin" />
            ) : (
              <Plus size={16} />
            )}
            <span>{name ? `新建分类「${name}」` : "新建分类"}</span>
            {name && <kbd>↵</kbd>}
          </button>
        </div>
      )}
    </div>
  );
}
