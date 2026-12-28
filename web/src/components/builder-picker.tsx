"use client";

import Link from "next/link";
import { useEffect, useRef, useState, type DragEvent } from "react";
import { accessOf, brandOf, type Catalogue, type Summary } from "../lib/catalogue";
import { useT } from "../lib/lang";
import { GripIcon } from "./icons";

// The drag data of a picker item: a service's operation, or the condition. The canvas reads it on a drop.
export const DRAG_TYPE = "application/x-area-node";
export type Dragged = { service: string; op: string } | { condition: true };

// ServiceTile is a service's letter on its colour (the condition's is IF).
export function ServiceTile({ id, name, className = "svc-tile" }: { id: string; name?: string; className?: string }) {
  const b = id === "condition" ? { letter: "IF", color: "#3d434c" } : brandOf(id, name);
  return (
    <span className={className} style={{ background: b.color }} aria-hidden="true">
      {b.letter}
    </span>
  );
}

// Picker lists what a node can be: the Actions of the services for the trigger; the condition and the REActions
// after it (canCondition: not when changing a reaction). Each item is dragged onto the canvas, or clicked. A service not connected is marked, with Connect.
export default function Picker({
  kind,
  catalogue,
  canCondition,
  focus,
  onPick,
  onClose,
}: {
  kind: "trigger" | "reaction";
  catalogue: Catalogue;
  canCondition: boolean;
  focus: number; // each new value moves the focus here; not into the search, so that the editor's keys still work
  onPick: (item: Dragged) => void;
  onClose: () => void;
}) {
  const { t } = useT();
  const [query, setQuery] = useState("");
  const aside = useRef<HTMLElement>(null);
  useEffect(() => {
    if (focus) aside.current?.focus();
  }, [focus]);
  const [dragging, setDragging] = useState<string | null>(null); // the item being dragged, faded in the list
  const q = query.trim().toLowerCase();
  const ops = (s: Summary) => (kind === "trigger" ? s.actions : s.reactions) ?? [];
  const match = (group: string, name: string) => !q || `${group} ${name}`.toLowerCase().includes(q);
  const services = catalogue.services.filter((s) => ops(s).some((o) => match(s.name, o.name)));
  const flow = kind === "reaction" && canCondition && match(t("builder.flow"), t("builder.condition"));
  const drag = (data: Dragged) => ({
    onDragStart: (e: DragEvent) => {
      e.dataTransfer.setData(DRAG_TYPE, JSON.stringify(data));
      e.dataTransfer.effectAllowed = "copy";
      // What follows the pointer is the block's tile, not the whole row: it would hide the canvas.
      const tile = e.currentTarget.closest("section")?.querySelector(".svc-tile");
      if (tile) e.dataTransfer.setDragImage(tile, 12, 12);
      setDragging(JSON.stringify(data));
    },
    onDragEnd: () => setDragging(null),
    "data-dragging": dragging === JSON.stringify(data) || undefined,
  });

  return (
    <aside
      ref={aside}
      tabIndex={-1}
      className="side picker"
      aria-labelledby="picker-title"
      onKeyDown={(e) => {
        if (e.key === "Escape") onClose();
      }}
    >
      <div className="side-head">
        <h2 id="picker-title">{kind === "trigger" ? t("builder.addTrigger") : t("builder.addReaction")}</h2>
        <button type="button" className="side-close" aria-label={t("common.close")} onClick={onClose}>
          ×
        </button>
      </div>
      <p className="picker-lead">{kind === "trigger" ? t("builder.pickerLead") : t("builder.reactionLead")}</p>
      <input type="search" className="picker-search" aria-label={t("builder.search")} placeholder={t("builder.search")} value={query} onChange={(e) => setQuery(e.target.value)} />

      {flow && (
        <section aria-labelledby="picker-flow">
          <h3 id="picker-flow" className="picker-service">
            <ServiceTile id="condition" />
            <span className="picker-name">{t("builder.flow")}</span>
          </h3>
          <ul className="pick-list">
            <li>
              <button type="button" className="pick" draggable {...drag({ condition: true })} onClick={() => onPick({ condition: true })}>
                <GripIcon />
                <span className="pick-text">
                  <strong>{t("builder.condition")}</strong>
                  <span>{t("builder.conditionHint")}</span>
                </span>
              </button>
            </li>
          </ul>
        </section>
      )}

      {services.map((s) => {
        const access = accessOf(s);
        return (
          <section key={s.id} aria-labelledby={`picker-${kind}-${s.id}`}>
            <h3 id={`picker-${kind}-${s.id}`} className="picker-service">
              <ServiceTile id={s.id} name={s.name} />
              <span className="picker-name">{s.name}</span>
              <span className={`picker-access picker-${access}`}>
                {access === "connected" && t("status.connected")}
                {access === "lost" && t("status.accessLost")}
                {access === "notConnected" && t("status.notConnected")}
                {access === "none" && t("builder.noConnection")}
              </span>
              {(access === "lost" || access === "notConnected") && <Link href="/services">{t("builder.connectService")}</Link>}
            </h3>
            {!s.enabled && <p className="muted">{t("builder.disabled")}</p>}
            <ul className="pick-list">
              {ops(s)
                .filter((o) => match(s.name, o.name))
                .map((o) => (
                  <li key={o.id}>
                    <button type="button" className="pick" disabled={!s.enabled} draggable={s.enabled} {...drag({ service: s.id, op: o.id })} onClick={() => onPick({ service: s.id, op: o.id })}>
                      <GripIcon />
                      <span className="pick-text">
                        <strong>{o.name}</strong>
                        <span>{o.description}</span>
                      </span>
                    </button>
                  </li>
                ))}
            </ul>
          </section>
        );
      })}
    </aside>
  );
}
