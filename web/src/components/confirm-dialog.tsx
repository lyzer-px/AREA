"use client";

import { useId, type ReactNode } from "react";

type Props = { title: string; confirm: string; onConfirm: () => void; onCancel: () => void; children: ReactNode };

// ConfirmDialog asks before an action that deletes or cannot be undone, and says what will happen (4.1 Dialogs).
// Cancel has the focus, and Escape cancels.
export default function ConfirmDialog({ title, confirm, onConfirm, onCancel, children }: Props) {
  const id = useId();
  return (
    <dialog open aria-labelledby={id} onKeyDown={(e) => e.key === "Escape" && onCancel()}>
      <h2 id={id}>{title}</h2>
      {children}
      <button type="button" autoFocus onClick={onCancel}>
        Cancel
      </button>{" "}
      <button type="button" onClick={onConfirm}>
        {confirm}
      </button>
    </dialog>
  );
}
