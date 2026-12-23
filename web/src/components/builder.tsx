"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import type { components } from "../api/schema";
import { ApiError, call, errorCode, fieldErrors, signedOut, useApi } from "../lib/api";
import { addNode, after, endPlace, fromGraph, mapStep, moveNode, newCondition, nextId, nodeOf, removeNode, toGraph, triggerOf, truncateAt, type Graph, type Model, type Place, type Step } from "../lib/builder";
import type { Key } from "../lib/i18n";
import { lookupOp, useCatalogue } from "../lib/catalogue";
import { useT } from "../lib/lang";
import { fieldLabel, fieldMessage, fieldProblem, message, type Translate } from "../lib/messages";
import Canvas, { ZoomBar, type Card } from "./builder-canvas";
import Panel from "./builder-panel";
import Picker, { type Dragged } from "./builder-picker";
import ConfirmDialog from "./confirm-dialog";
import OnSwitch from "./on-switch";
import QueryState from "./query-state";
import RunNow from "./run-now";
import { WorkflowStatus } from "./status";
import { useToast } from "./toast";

type View = components["schemas"]["WorkflowView"];
type Issue = components["schemas"]["Issue"];
// Picking: the place of the canvas chosen for the next node, or the change of the operation of the node id, which is there.
type Picking = { place: Place; id?: string };

// savedWhen says when the workflow was last saved: just now, minutes ago, or at what time.
function savedWhen(t: Translate, at: string): string {
  const minutes = Math.floor((Date.now() - new Date(at).getTime()) / 60000);
  if (minutes < 1) return t("builder.savedJustNow");
  if (minutes < 60) return t("builder.savedMinAgo", { n: minutes });
  return t("builder.savedAt", { time: new Date(at).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }) });
}

// BuilderFrame is the editor before its workflow is loaded (SCR-09 loading and failed): the header, inactive, and the
// empty canvas with what to say in its middle.
export function BuilderFrame({ name = "", children }: { name?: string; children: React.ReactNode }) {
  const { t } = useT();
  return (
    <div className="builder">
      <header className="builder-head">
        <div className="builder-title">
          <Link href="/workflows" className="builder-back">
            <span aria-hidden="true">←</span> {t("workflows.title")}
          </Link>
          <span className={`builder-name builder-name-frame${name ? "" : " builder-name-empty"}`} aria-hidden="true">
            {name || t("builder.namePlaceholder")}
          </span>
          <span className="pill builder-pill">
            <span aria-hidden="true">○</span> {t("builder.notSaved")}
          </span>
        </div>
        <div className="builder-actions">
          <button type="button" className="btn" disabled>
            {t("builder.copyJson")}
          </button>
          <button type="button" className="btn btn-primary" disabled>
            {t("common.save")}
          </button>
        </div>
      </header>
      <div className="builder-body">
        <div className="canvas-scroll canvas-frame">
          {children}
          <ZoomBar />
        </div>
      </div>
    </div>
  );
}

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
  const [picking, setPicking] = useState<Picking | null>(null);
  // The picker stays open beside the canvas, so that blocks are dragged from it one after another, until it is closed.
  const [pickerOpen, setPickerOpen] = useState(true);
  const [chosen, setChosen] = useState(0); // how many times a + was chosen: each moves the focus to the picker
  const [removing, setRemoving] = useState<string | null>(null);
  const [leaving, setLeaving] = useState<string | null>(null);
  const [discard, setDiscard] = useState(false);
  const [pasting, setPasting] = useState<Model | null>(null); // a paste waiting for the user to drop the unsaved changes
  const [sheet, setSheet] = useState(0); // a new workflow on the canvas: the canvas starts again, its view and moves reset

  const graph = toGraph(model);
  const dirty = JSON.stringify(graph) !== baseline;
  // Undo: the workflow before each change, up to 50. Changes to the same nodes, at the same places, within 0.8 s of the last one (typing in
  // a field) are one step. The name is left out.
  const history = useRef<Model[]>([]);
  const lastChange = useRef(0);
  const ids = (m: Model) => m.nodes.map((n) => `${n.id}<${n.from}.${n.output}`).join();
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
  const cardOf = (s: Step): Card => {
    const service = catalogue?.services.find((x) => x.id === s.service);
    const op = lookupOp(catalogue, s.service, s.op, s.kind);
    return {
      title: service?.name ?? (s.service || t("builder.chooseService")),
      sub: op?.name ?? (s.op || t("builder.chooseService")),
      service: s.service,
      kind: s.kind,
    };
  };
  for (const n of model.nodes) {
    if (n.kind !== "condition") {
      cards.set(n.id, cardOf(n));
      continue;
    }
    // Under the condition, its first test in words: Subject contains “invoice”.
    const first = n.tests[0];
    const value = /^\{\{\s*[^}.]+\.([^}\s]+)\s*\}\}$/.exec(first?.value ?? "")?.[1] ?? first?.value ?? "";
    cards.set(n.id, {
      title: t("builder.condition"),
      sub: first?.value
        ? [value.charAt(0).toUpperCase() + value.slice(1).replace(/_/g, " "), t(`op.${first.operator}` as Key), first.compare_to ? `“${first.compare_to}”` : ""].filter(Boolean).join(" ")
        : t(n.match === "all" ? "builder.matchAll" : "builder.matchAny"),
      service: "condition",
      kind: "condition",
    });
  }

  // The problems of the last save: the missing fields and the errors, each at its node (the services are listed apart).
  const missing = view?.missing ?? [];
  const services = missing.filter((i) => i.service);
  const issues: Issue[] = [...missing.filter((i) => !i.service), ...(view?.errors ?? [])];
  for (const i of issues) {
    const card = i.node ? cards.get(i.node) : undefined;
    if (card && !card.problem) card.problem = fieldProblem(t, i, true);
  }
  const where = (i: Issue) => {
    const card = i.node ? cards.get(i.node) : undefined;
    if (!card) return i.field === "name" ? t("builder.name") : (i.node ?? "");
    return card.kind === "condition" ? card.title : `${card.title} · ${card.sub}`;
  };
  const [hidden, setHidden] = useState<string | null>(null); // the save whose problems were closed

  // Where a click in the picker adds: the + that was chosen, while its node is there, else the end of the first branch.
  const place = picking && nodeOf(model, picking.place.from) ? picking.place : endPlace(model);

  // add puts a block of the picker at a place, and the next click goes after it. It gives the new node's id.
  const add = (at: Place, item: Dragged): string | undefined => {
    const kind = at.from ? "reaction" : "trigger";
    if ("condition" in item ? kind === "trigger" : !lookupOp(catalogue, item.service, item.op, kind)) return; // an Action after the trigger, or the reverse
    const id = nextId(model);
    edit((m) => addNode(m, at, "condition" in item ? newCondition(id) : { id, kind, service: item.service, op: item.op, fields: startFields(item.service, item.op, kind), continueOnFailure: false }));
    setPicking({ place: { from: id, ...("condition" in item && { output: "then" }) } });
    return id;
  };
  // A time zone field starts at the browser's zone (the time block's default, as the MVP form had it).
  const startFields = (service: string, op: string, kind: "trigger" | "reaction") =>
    Object.fromEntries((lookupOp(catalogue, service, op, kind)?.fields ?? []).filter((f) => f.name === "time_zone").map((f) => [f.name, Intl.DateTimeFormat().resolvedOptions().timeZone]));

  // A click in the picker opens the new node, to fill it; a drop leaves the canvas as it is, for the next one.
  const onPick = (item: Dragged) => {
    const id = picking?.id;
    if (!id) return setSelected(add(place, item) ?? null);
    if ("condition" in item) return;
    const { service, op } = item;
    edit((m) => mapStep(m, id, (s) => ({ ...s, service, op, fields: startFields(service, op, s.kind) })));
    setPicking(null);
  };

  const hasBranches = (id: string) => nodeOf(model, id)?.kind === "condition" && (after(model, id, "then").length > 0 || after(model, id, "else").length > 0);

  const remove = (id: string) => {
    if (triggerOf(model)?.id === id) return; // the trigger is changed, not removed
    if (hasBranches(id)) return setRemoving(id);
    edit((m) => removeNode(m, id));
    setSelected(null);
  };

  // A marquee selection removed together (the trigger stays; removeNode skips it).
  const removeMany = (ids: string[]) => {
    edit((m) => ids.reduce((acc, id) => removeNode(acc, id), m));
    setSelected(null);
  };

  // Cutting the link into a node detaches it and whatever follows it; a condition with branches confirms first.
  const cutLink = (id: string) => {
    if (hasBranches(id)) return setRemoving(id);
    edit((m) => truncateAt(m, id));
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

  const shown = selected !== null && nodeOf(model, selected) ? selected : null;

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
  const panel = shown !== null && !picking?.id;
  const picker = !panel && (pickerOpen || picking?.id !== undefined);
  const refused = save.isError && !signedOut(save.error);
  // Why a save was refused: a network failure, the server's reason, and any field the server named.
  const offline = refused && !(save.error instanceof ApiError);
  const refusedFields = refused ? Object.entries(fieldErrors(save.error)).filter(([field]) => field) : [];

  return (
    <div className="builder">
      <header className="builder-head">
        <div className="builder-title">
          <Link href="/workflows" className="builder-back">
            <span aria-hidden="true">←</span> {t("workflows.title")}
          </Link>
          <input className="builder-name" aria-label={t("builder.name")} placeholder={t("builder.namePlaceholder")} maxLength={100} value={model.name} onChange={(e) => setModel((m) => ({ ...m, name: e.target.value }))} />
          {view ? (
            <WorkflowStatus status={view.status} />
          ) : (
            <span className="pill builder-pill">
              <span aria-hidden="true">○</span> {t("builder.notSaved")}
            </span>
          )}
          <span className="builder-saved" role="status">
            {dirty ? t("builder.unsaved") : view ? savedWhen(t, view.updated_at) : t("builder.new")}
          </span>
        </div>
        <div className="builder-actions">
          {view && <OnSwitch workflow={view} onToggled={setView} showState />}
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
        <div role="alert" className="banner banner-danger banner-col">
          <p>{offline ? t("err.network") : message(t, errorCode(save.error))}</p>
          {refusedFields.length > 0 && (
            <ul className="banner-reasons">
              {refusedFields.map(([field, reason]) => (
                <li key={field}>
                  <strong>{fieldLabel(field)}</strong> {fieldMessage(t, reason, field)}
                </li>
              ))}
            </ul>
          )}
        </div>
      )}

      {!catalogue ? (
        <QueryState query={list} />
      ) : (
        <div className="builder-body">
          <Canvas
            key={sheet}
            model={model}
            cards={cards}
            selected={shown}
            onSelect={(id) => {
              setSelected(id);
              setPicking(null);
            }}
            target={picker && !picking?.id ? place : undefined}
            onSlot={({ from, output }) => {
              setPicking({ place: { from, output } });
              setSelected(null);
              setPickerOpen(true);
              setChosen((n) => n + 1);
            }}
            onDrop={add}
            onRemoveMany={removeMany}
            onCutLink={cutLink}
            onMoveNode={(id, to) => edit((m) => moveNode(m, id, to))}
            onRefuseLink={() => show(t("builder.noRejoin"))}
            onAddNode={picker ? undefined : () => setPickerOpen(true)}
          >
            {view && view.status !== "complete" && (issues.length > 0 || services.length > 0) && hidden !== view.updated_at && (
              <section className="builder-problems canvas-overlay" aria-labelledby="problems-title">
                <div className="problems-head">
                  <h2 id="problems-title">
                    {t(view.status === "invalid" ? "builder.savedInvalid" : "builder.savedDraft", { n: issues.length + services.length })}
                  </h2>
                  <button type="button" className="side-close" aria-label={t("common.close")} onClick={() => setHidden(view.updated_at)}>
                    ×
                  </button>
                </div>
                <ul>
                  {services.map((i) => {
                    const name = catalogue.services.find((x) => x.id === i.service)?.name ?? (i.service ?? "");
                    return (
                      <li key={`service-${i.service}`}>
                        <span className="pill pill-warn">{t("builder.missing")}</span>
                        <span className="problem-text">{t("builder.notConnectedService", { service: name })}</span>
                        <Link href="/services">{t("builder.connect", { service: name })}</Link>
                      </li>
                    );
                  })}
                  {issues.map((i, k) => {
                    const node = i.node;
                    return (
                      <li key={k}>
                        <span className={`pill ${i.error ? "pill-danger" : "pill-warn"}`}>{t(i.error ? "builder.error" : "builder.missing")}</span>
                        <span className="problem-text">
                          {where(i) && (
                            <>
                              <strong>{where(i)}</strong> ›{" "}
                            </>
                          )}
                          {fieldProblem(t, i)
                            .split(/(\{\{ [^}]* \}\})/)
                            .map((part, j) => (j % 2 ? <code key={j}>{part}</code> : part))}
                        </span>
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
            {panel && (
              <Panel
                model={model}
                catalogue={catalogue}
                id={shown}
                issues={issues}
                onEdit={edit}
                onChangeOp={() => setPicking({ place: { from: nodeOf(model, shown)?.from }, id: shown })}
                onRemove={() => remove(shown)}
                onClose={() => setSelected(null)}
              />
            )}
          </Canvas>
          {picker && (
            <Picker
              focus={chosen}
              kind={(picking?.id ? picking.place : place).from ? "reaction" : "trigger"}
              catalogue={catalogue}
              canCondition={!picking?.id}
              onPick={onPick}
              onClose={() => {
                if (!picking?.id) setPickerOpen(false);
                setPicking(null);
              }}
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
