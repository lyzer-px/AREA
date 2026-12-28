"use client";

import { createContext, useCallback, useContext, useMemo, useRef, useState, type ReactNode } from "react";
import { useT } from "../lib/lang";

type Tone = "info" | "error";
type Item = { id: number; text: string; tone: Tone };
type Show = (text: string, tone?: Tone) => void;

const ToastContext = createContext<Show>(() => {});

// ToastProvider shows short messages for the result of an action, in the corner, read by screen readers
// (4.1 Shared elements). Each one leaves by itself after a few seconds, or with its close button.
export default function ToastProvider({ children }: { children: ReactNode }) {
  const { t } = useT();
  const [items, setItems] = useState<Item[]>([]);
  const last = useRef(0);
  const dismiss = useCallback((id: number) => setItems((list) => list.filter((i) => i.id !== id)), []);
  const show = useCallback<Show>(
    (text, tone = "info") => {
      const id = ++last.current;
      setItems((list) => [...list, { id, text, tone }]);
      setTimeout(() => dismiss(id), 6000);
    },
    [dismiss],
  );
  const value = useMemo(() => show, [show]);
  return (
    <ToastContext.Provider value={value}>
      {children}
      <div className="toasts" aria-live="polite">
        {items.map((item) => (
          <div key={item.id} className={item.tone === "error" ? "toast toast-error" : "toast"}>
            <p>{item.text}</p>
            <button type="button" aria-label={t("common.close")} onClick={() => dismiss(item.id)}>
              ✕
            </button>
          </div>
        ))}
      </div>
    </ToastContext.Provider>
  );
}

// useToast gives the function that shows a short message.
export function useToast(): Show {
  return useContext(ToastContext);
}
