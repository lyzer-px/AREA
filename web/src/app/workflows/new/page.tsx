"use client";

import { useSyncExternalStore } from "react";
import Nav from "../../../components/nav";
import WorkflowEditor from "../../../components/workflow-editor";
import { emptyForm } from "../../../lib/mvp-form";

const browserZone = () => Intl.DateTimeFormat().resolvedOptions().timeZone;

// SCR-09, for the MVP: a new workflow in the fixed form, in the browser's time zone.
export default function NewWorkflow() {
  // The zone is the browser's: none while the page renders on the server.
  const zone = useSyncExternalStore(
    () => () => {},
    browserZone,
    () => "",
  );
  return (
    <main>
      <Nav />
      <h1>New workflow</h1>
      {zone ? <WorkflowEditor initial={emptyForm(zone)} /> : <p role="status">Loading…</p>}
    </main>
  );
}
