import { useEffect, useState } from "react";

type Preference<T> = T extends boolean
  ? boolean
  : T extends number
    ? number
    : string;

// Layout preferences remain local and never become part of synced Skill data.
export function useLayoutPreference<T extends boolean | number | string>(
  key: string,
  initial: T,
) {
  const storageKey = `skillhub.layout.${key}`;
  const [value, setValue] = useState<Preference<T>>(() => {
    try {
      const saved: unknown = JSON.parse(
        localStorage.getItem(storageKey) || "null",
      );
      if (
        typeof saved === typeof initial &&
        (typeof saved !== "number" || Number.isFinite(saved))
      )
        return saved as Preference<T>;
    } catch {
      /* Storage may be unavailable in a restricted WebView. */
    }
    return initial as unknown as Preference<T>;
  });
  useEffect(() => {
    try {
      localStorage.setItem(storageKey, JSON.stringify(value));
    } catch {
      /* Optional preference. */
    }
  }, [storageKey, value]);
  return [value, setValue] as const;
}
