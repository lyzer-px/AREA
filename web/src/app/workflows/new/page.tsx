"use client";

import Builder from "../../../components/builder";
import { emptyModel } from "../../../lib/builder";

// SCR-09. A new workflow: the canvas asks for the trigger first.
export default function NewWorkflow() {
  return (
    <div className="editor-window">
      <Builder initial={emptyModel()} />
    </div>
  );
}
