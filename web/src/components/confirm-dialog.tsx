"use client";

import { useId, useLayoutEffect, useRef, type ReactNode } from "react";
import { useT } from "../lib/lang";

type Props = { title: string; confirm: string; cancel?: string; danger?: boolean; onConfirm: () => void; onCancel: () => void; children: ReactNode };

// ConfirmDialog asks before an action that deletes or cannot be undone, and says what will happen (4.1 Dialogs).
// The safe button has the focus, and Escape cancels.
export default function ConfirmDialog({ title, confirm, cancel, danger = false, onConfirm, onCancel, children }: Props) {
  const { t } = useT();
  const id = useId();
  const ref = useRef<HTMLDialogElement>(null);
  // Shown as open at first, then made modal where the browser can (jsdom cannot): a modal has a backdrop and keeps the focus in.
  useLayoutEffect(() => {
    const dialog = ref.current;
    if (dialog?.showModal) {
      dialog.close();
      dialog.showModal();
    }
  }, []);
  return (
    <dialog
      open
      ref={ref}
      aria-labelledby={id}
      onCancel={(e) => {
        e.preventDefault();
        onCancel();
      }}
    >
      <h2 id={id}>{title}</h2>
      {children}
      <div className="form-actions">
        <button type="button" className="btn" autoFocus onClick={onCancel}>
          {cancel ?? t("common.cancel")}
        </button>
        <button type="button" className={danger ? "btn btn-danger" : "btn btn-primary"} onClick={onConfirm}>
          {confirm}
        </button>
      </div>
    </dialog>
  );
}
