"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import type { components } from "../api/schema";
import { call, errorCode, signedOut, useApi } from "../lib/api";
import { addCondition, addStep, fromGraph, mapStep, nextId, removeNode, stepOf, toGraph, type Graph, type Line, type Model, type Step } from "../lib/builder";
import { lookupOp, useCatalogue } from "../lib/catalogue";
import { useT } from "../lib/lang";
import { issueMessage, message } from "../lib/messages";
import Canvas, { type Card } from "./builder-canvas";
import Panel from "./builder-panel";
import Picker from "./builder-picker";
import ConfirmDialog from "./confirm-dialog";
import OnSwitch from "./on-switch";
import QueryState from "./query-state";
import RunNow from "./run-now";
import { WorkflowStatus } from "./status";
import { useToast } from "./toast";

type View = components["schemas"]["WorkflowView"];
type Issue = components["schemas"]["Issue"];
// Picking: a new node at a line of the canvas (line), or the change of the operation of the node id.
type Picking = { line: Line; id?: string };

// Builder is the workflow editor (SCR-09). view is the workflow as last saved, when there is one. A save never fails
// because the workflow is incomplete: the server stores it as a draft or invalid and says what is missing (UC-W3).
export default function Builder({ initial, view: saved }: { initial: Model; view?: View }) {
  const api = useApi();
  const router = useRouter();
  const queryClient = useQueryClient();
  const { t } = useT();
  const show = useToast();
  const { list, catalogue } = useCatalogue();
  const [model, setModel] = useState(initial);
  const [view, setView] = useState(saved);
  // The document as last saved (or as loaded): the workflow is dirty while the model differs from it.
  const [baseline, setBaseline] = useState(() => JSON.stringify(toGraph(initial)));
  const [selected, setSelected] = useState<string | null>(null);
  // A workflow without a trigger opens the trigger picker, as in the empty builder mockup.
  const [picking, setPicking] = useState<Picking | null>(() => (initial.trigger ? null : { line: "trigger" }));
  const [removing, setRemoving] = useState<string | null>(null);
  const [leaving, setLeaving] = useState<string | null>(null);
  const [discard, setDiscard] = useState(false);
  const [pasting, setPasting] = useState<Model | null>(null); // a paste waiting for the user to drop the unsaved changes
  const [sheet, setSheet] = useState(0); // a new workflow on the canvas: the canvas starts again, its view and moves reset

  const graph = toGraph(model);
  const dirty = JSON.stringify(graph) !== baseline;
  // Undo: the workflow before each change, up to 50. Changes to the same nodes within 0.8 s of the last one (typing in
  // a field) are one step. The name is left out.
  const history = useRef<Model[]>([]);
  const lastChange = useRef(0);
  const ids = (m: Model) => toGraph(m).nodes?.map((n) => n.id).join() ?? "";
  const apply = (next: Model) => {
    const burst = Date.now() - lastChange.current < 800 && ids(next) === ids(model);
    if (!burst) history.current = [...history.current.slice(-49), model];
    lastChange.current = Date.now();
    setModel(next);
  };
  const edit = (change: (m: Model) => Model) => apply(change(model));
  const undo = () => {
    const prev = history.current.pop();
    if (prev) setModel(prev);
  };

  const save = useMutation({
    mutationFn: (g: Graph) => call(view ? api.PUT("/workflows/{id}", { params: { path: { id: view.id } }, body: g }) : api.POST("/workflows", { body: g })),
    onSuccess: ({ workflow }, g) => {
      queryClient.setQueryData(["workflows", workflow.id], { workflow: { ...workflow, definition: g } });
      setView(workflow);
      setBaseline(JSON.stringify(g));
      show(t("builder.saved"));
      if (!view) router.replace(`/workflows/${workflow.id}`);
      return queryClient.invalidateQueries({ queryKey: ["workflows"], exact: true });
    },
  });

  // Leaving with unsaved changes asks first: in-page links and the browser's own close or reload.
  const guard = dirty && !discard;
  useEffect(() => {
    if (!guard) return;
    const beforeUnload = (e: BeforeUnloadEvent) => e.preventDefault();
    const click = (e: MouseEvent) => {
      const a = e.target instanceof Element ? e.target.closest("a[href]") : null;
      const href = a?.getAttribute("href") ?? "";
      if (!a || !href.startsWith("/") || a.getAttribute("target")) return;
      e.preventDefault();
      e.stopPropagation();
      setLeaving(href);
    };
    window.addEventListener("beforeunload", beforeUnload);
    document.addEventListener("click", click, true);
    return () => {
      window.removeEventListener("beforeunload", beforeUnload);
      document.removeEventListener("click", click, true);
    };
  }, [guard]);

  // The cards: each node's service and operation, as the catalogue names them.
  const cards = new Map<string, Card>();
  const cardOf = (s: Step, kind: "trigger" | "reaction"): Card => {
    const service = catalogue?.services.find((x) => x.id === s.service);
    const op = lookupOp(catalogue, s.service, s.op, kind);
    return {
      title: service?.name ?? (s.service || t("builder.chooseService")),
      sub: op?.name ?? (s.op || t("builder.chooseService")),
      avatar: (service?.name ?? s.service).charAt(0).toUpperCase() || "?",
      kind,
    };
  };
  if (model.trigger) cards.set(model.trigger.id, cardOf(model.trigger, "trigger"));
  for (const s of [...model.chain, ...(model.condition?.then ?? []), ...(model.condition?.else ?? [])]) cards.set(s.id, cardOf(s, "reaction"));
  if (model.condition)
    cards.set(model.condition.id, {
      title: t("builder.condition"),
      sub: t(model.condition.match === "all" ? "builder.matchAll" : "builder.matchAny"),
      avatar: "IF",
      kind: "condition",
    });

  // The problems of the last save: the missing fields and the errors, each at its node (the services are listed apart).
  const missing = view?.missing ?? [];
  const services = missing.filter((i) => i.service);
  const issues: Issue[] = [...missing.filter((i) => !i.service), ...(view?.errors ?? [])];
  const problems = new Set(issues.flatMap((i) => (i.node ? [i.node] : [])));
  const where = (i: Issue) => (i.node ? [cards.get(i.node)?.title ?? i.node, i.field].filter(Boolean).join(" · ") : i.field === "name" ? t("builder.name") : "");

  const onPick = (service: string, op: string) => {
    if (!picking) return;
    const kind = picking.line === "trigger" ? "trigger" : "reaction";
    const zone = Intl.DateTimeFormat().resolvedOptions().timeZone;
    // A time zone field starts at the browser's zone (the time block's default, as the MVP form had it).
    const fields = Object.fromEntries((lookupOp(catalogue, service, op, kind)?.fields ?? []).filter((f) => f.name === "time_zone").map((f) => [f.name, zone]));
    if (picking.id) {
      const id = picking.id;
      edit((m) => mapStep(m, id, (s) => ({ ...s, service, op, fields })));
      setSelected(id);
    } else {
      const id = nextId(model);
      edit((m) => addStep(m, picking.line, { id, service, op, fields, continueOnFailure: false }));
      setSelected(id);
    }
    setPicking(null);
  };

  const onCondition = () => {
    const id = nextId(model);
    edit((m) => addCondition(m, id));
    setSelected(id);
    setPicking(null);
  };

  const remove = (id: string) => {
    if (model.trigger?.id === id) return; // the trigger is changed, not removed
    const c = model.condition;
    if (c?.id === id && (c.then.length > 0 || c.else.length > 0)) return setRemoving(id);
    edit((m) => removeNode(m, id));
    setSelected(null);
  };

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(JSON.stringify(graph, null, 2));
      show(t("builder.copied"));
    } catch {
      show(t("err.fallback"));
    }
  };

  // Ctrl+V (Cmd+V) pastes a workflow copied from this editor, or from another: it replaces the one on screen.
  const replace = (next: Model) => {
    apply(next);
    setSelected(null);
    setPicking(null);
    setSheet((n) => n + 1);
    show(t("builder.pasted"));
  };
  const paste = (text: string) => {
    let doc: unknown;
    try {
      doc = JSON.parse(text);
    } catch {
      show(t("builder.pasteInvalid"));
      return;
    }
    const g = doc as Graph;
    const next = typeof doc === "object" && doc !== null && Array.isArray(g.nodes) ? fromGraph(g) : null;
    if (!next) show(t("builder.pasteInvalid"));
    else if (dirty) setPasting(next);
    else replace(next);
  };
  useEffect(() => {
    const onPaste = (e: ClipboardEvent) => {
      if ((e.target as Element | null)?.closest("input, textarea, select, [contenteditable]")) return;
      e.preventDefault();
      paste(e.clipboardData?.getData("text") ?? "");
    };
    document.addEventListener("paste", onPaste);
    return () => document.removeEventListener("paste", onPaste);
  });

  const shown = selected !== null && (stepOf(model, selected) !== undefined || model.condition?.id === selected) ? selected : null;

  // Editor keys, when no field has the focus: Ctrl+C copies the JSON (unless text is selected), Ctrl+V pastes (above),
  // Ctrl+Z undoes, and Backspace or Delete removes the selected node.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.target as Element | null)?.closest("input, textarea, select, [contenteditable]")) return;
      const mod = (e.ctrlKey || e.metaKey) && !e.shiftKey && !e.altKey;
      const key = e.key.toLowerCase();
      if (mod && key === "c") {
        if (window.getSelection()?.toString()) return;
        e.preventDefault();
        void copy();
      } else if (mod && key === "z") {
        e.preventDefault();
        undo();
      } else if ((key === "backspace" || key === "delete") && shown) {
        e.preventDefault();
        remove(shown);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  });
  const refused = save.isError && !signedOut(save.error);

  return (
    <div className="builder">
      <header className="builder-head">
        <div className="builder-title">
          <Link href="/workflows" className="builder-back">
            <span aria-hidden="true">←</span> {t("workflows.title")}
          </Link>
          <input className="builder-name" aria-label={t("builder.name")} placeholder={t("builder.namePlaceholder")} maxLength={100} value={model.name} onChange={(e) => setModel((m) => ({ ...m, name: e.target.value }))} />
          {view ? <WorkflowStatus status={view.status} /> : <span className="pill">{t("builder.notSaved")}</span>}
          <span className="muted" role="status">
            {dirty ? t("builder.unsaved") : view ? t("builder.savedAt", { time: new Date(view.updated_at).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }) }) : t("builder.new")}
          </span>
        </div>
        <div className="builder-actions">
          {view && <OnSwitch workflow={view} onToggled={setView} />}
          <button type="button" className="btn" onClick={copy}>
            {t("builder.copyJson")}
          </button>
          <button type="button" className="btn btn-primary" disabled={save.isPending} onClick={() => save.mutate(graph)}>
            {save.isPending ? t("common.saving") : t("common.save")}
          </button>
          {view && <RunNow workflow={view} />}
        </div>
      </header>

      {refused && (
        <p role="alert" className="banner banner-danger">
          {message(t, errorCode(save.error))}
        </p>
      )}

      {(issues.length > 0 || services.length > 0) && (
        <section className="builder-problems" aria-labelledby="problems-title">
          <h2 id="problems-title">{t("builder.problems")}</h2>
          <ul>
            {services.map((i) => (
              <li key={`service-${i.service}`}>
                <Link href="/services">{t("builder.connect", { service: (i.service ?? "").charAt(0).toUpperCase() + (i.service ?? "").slice(1) })}</Link>
              </li>
            ))}
            {issues.map((i, k) => {
              const node = i.node;
              return (
                <li key={k}>
                  {where(i) && `${where(i)}: `}
                  {issueMessage(t, i.error)}{" "}
                  {node && cards.has(node) && (
                    <button
                      type="button"
                      className="link-button"
                      onClick={() => {
                        setSelected(node);
                        setPicking(null);
                      }}
                    >
                      {t("builder.show")}
                    </button>
                  )}
                </li>
              );
            })}
          </ul>
        </section>
      )}

      {!catalogue ? (
        <QueryState query={list} />
      ) : (
        <div className="builder-body">
          <Canvas
            key={sheet}
            model={model}
            cards={cards}
            problems={problems}
            selected={shown}
            onSelect={(id) => {
              setSelected(id);
              setPicking(null);
            }}
            onSlot={(line) => setPicking({ line })}
            onCondition={onCondition}
          />
          {picking && (
            <Picker kind={picking.line === "trigger" ? "trigger" : "reaction"} catalogue={catalogue} onPick={onPick} onClose={() => setPicking(null)} />
          )}
          {!picking && shown && (
            <Panel
              model={model}
              catalogue={catalogue}
              id={shown}
              issues={issues}
              onEdit={edit}
              onChangeOp={() => setPicking({ line: model.trigger?.id === shown ? "trigger" : "main", id: shown })}
              onRemove={() => remove(shown)}
              onClose={() => setSelected(null)}
            />
          )}
        </div>
      )}

      {pasting && (
        <ConfirmDialog
          title={t("builder.pasteTitle")}
          confirm={t("builder.paste")}
          cancel={t("builder.stay")}
          danger
          onConfirm={() => {
            replace(pasting);
            setPasting(null);
          }}
          onCancel={() => setPasting(null)}
        >
          <p>{t("builder.pasteBody")}</p>
        </ConfirmDialog>
      )}

      {leaving && (
        <ConfirmDialog
          title={t("builder.leaveTitle")}
          confirm={t("builder.leave")}
          cancel={t("builder.stay")}
          danger
          onConfirm={() => {
            setDiscard(true);
            router.push(leaving);
          }}
          onCancel={() => setLeaving(null)}
        >
          <p>{t("builder.leaveBody", { name: model.name || t("builder.new") })}</p>
        </ConfirmDialog>
      )}

      {removing && (
        <ConfirmDialog
          title={t("builder.removeTitle")}
          confirm={t("builder.removeConfirm")}
          danger
          onConfirm={() => {
            edit((m) => removeNode(m, removing));
            setSelected(null);
            setRemoving(null);
          }}
          onCancel={() => setRemoving(null)}
        >
          <p>{t("builder.removeBody")}</p>
        </ConfirmDialog>
      )}
    </div>
  );
}
