"use client";

import { Fragment, useRef, useState, type PointerEvent } from "react";
import { layout, type Line, type Model, type Slot } from "../lib/builder";
import { useT } from "../lib/lang";

export type Card = { title: string; sub: string; avatar: string; kind: "trigger" | "reaction" | "condition" };

export const COL = 232; // the distance between two columns
export const ROW = 130; // the distance between the line and a branch
const X0 = 56;
const Y0 = 180;
const W = 180;
const H = 76;
const SLOT = 36;

type Point = { x: number; y: number };
// A pointer drag moves the canvas (no id) or one node. ox, oy: where it was when the pointer went down.
type Drag = { id?: string; x: number; y: number; ox: number; oy: number; moved: boolean };

// Canvas draws the workflow: the trigger first, the line of reactions, then the condition with its branches above
// (then) and below (else). Every empty place where a node can go is a slot. Each node and slot is a button, so the
// canvas works with the keyboard; the picker and the panel are opened from here. The canvas has no edge: drag its
// background to pan, drag a node to move it. Moves are kept on screen only: the server stores no positions.
export default function Canvas({
  model,
  cards,
  problems,
  selected,
  onSelect,
  onSlot,
  onCondition,
}: {
  model: Model;
  cards: Map<string, Card>;
  problems: Set<string>;
  selected: string | null;
  onSelect: (id: string) => void;
  onSlot: (line: Line) => void;
  onCondition: () => void;
}) {
  const { t } = useT();
  const { nodes, links, slots } = layout(model);
  const [pan, setPan] = useState<Point>({ x: 0, y: 0 });
  const [offsets, setOffsets] = useState<Record<string, Point>>({});
  const [menu, setMenu] = useState<string | null>(null); // the slot whose menu is open
  const drag = useRef<Drag | null>(null);
  const dropped = useRef(false); // a drag ends with a click on its node: that click does not select

  const at = (col: number, row: number): Point => ({ x: X0 + col * COL, y: Y0 + row * ROW });
  // A slot sits after its node, so it moves with that node.
  const shift = (id: string | undefined, p: Point): Point => {
    const d = id ? offsets[id] : undefined;
    return d ? { x: p.x + d.x, y: p.y + d.y } : p;
  };
  const pos = new Map(nodes.map((n) => [n.id, shift(n.id, at(n.col, n.row))]));
  const slotPos = (s: Slot) => shift(s.from, at(s.col, s.row));
  const key = (s: Slot) => `slot-${s.line}-${s.from}`;
  // A line from the right edge of one card to the left edge of the next, curved when the next one is in a branch.
  const curve = (x1: number, y1: number, x2: number, y2: number) => `M ${x1} ${y1} C ${x1 + 48} ${y1}, ${x2 - 48} ${y2}, ${x2} ${y2}`;

  const down = (e: PointerEvent<HTMLDivElement>) => {
    const el = e.target as HTMLElement;
    const node = el.closest<HTMLElement>("[data-node]");
    if (e.button !== 0 || (!node && el.closest("button, input, .canvas-menu"))) return;
    setMenu(null);
    dropped.current = false;
    const id = node?.dataset.node;
    const start = id ? (offsets[id] ?? { x: 0, y: 0 }) : pan;
    drag.current = { id, x: e.clientX, y: e.clientY, ox: start.x, oy: start.y, moved: false };
  };

  const move = (e: PointerEvent<HTMLDivElement>) => {
    const d = drag.current;
    if (!d) return;
    const dx = e.clientX - d.x;
    const dy = e.clientY - d.y;
    if (!d.moved) {
      if (Math.hypot(dx, dy) < 4) return; // a small wobble is still a click
      d.moved = true;
      e.currentTarget.setPointerCapture?.(e.pointerId);
    }
    const { id } = d;
    if (id) setOffsets((o) => ({ ...o, [id]: { x: d.ox + dx, y: d.oy + dy } }));
    else setPan({ x: d.ox + dx, y: d.oy + dy });
  };

  const up = () => {
    if (drag.current?.moved) dropped.current = true;
    drag.current = null;
  };

  return (
    <div
      className="canvas-scroll"
      style={{ backgroundPosition: `${pan.x}px ${pan.y}px` }}
      onPointerDown={down}
      onPointerMove={move}
      onPointerUp={up}
      onPointerCancel={up}
    >
      <div className="canvas" style={{ transform: `translate(${pan.x}px, ${pan.y}px)` }}>
        <svg className="canvas-links" aria-hidden="true">
          {links.map((l) => {
            const a = pos.get(l.from);
            const b = pos.get(l.to);
            if (!a || !b) return null;
            return <path key={`${l.from}-${l.to}`} d={curve(a.x + W, a.y + H / 2, b.x, b.y + H / 2)} className="link" />;
          })}
          {slots.map((s) => {
            const a = s.from && pos.get(s.from);
            if (!a) return null;
            const b = slotPos(s);
            return <path key={key(s)} d={curve(a.x + W, a.y + H / 2, b.x, b.y + SLOT / 2)} className="link link-slot" />;
          })}
        </svg>

        {links.map((l) => {
          if (!l.label) return null;
          const a = pos.get(l.from);
          if (!a) return null;
          return (
            <span key={`label-${l.to}`} className="link-label" style={{ left: a.x + W + 8, top: a.y + H / 2 + (l.label === "then" ? -26 : 8) }}>
              {t(l.label === "then" ? "builder.then" : "builder.else")}
            </span>
          );
        })}

        {nodes.map((n) => {
          const card = cards.get(n.id);
          const p = pos.get(n.id);
          if (!card || !p) return null;
          return (
            <button
              key={n.id}
              type="button"
              data-node={n.id}
              className={`wf-node wf-node-${card.kind}${problems.has(n.id) ? " wf-node-problem" : ""}`}
              style={{ left: p.x, top: p.y }}
              aria-pressed={selected === n.id}
              aria-label={`${card.title}, ${card.sub}${problems.has(n.id) ? `, ${t("builder.problems")}` : ""}`}
              onClick={() => {
                if (dropped.current) dropped.current = false;
                else onSelect(n.id);
              }}
            >
              <span className="wf-avatar" aria-hidden="true">
                {card.avatar}
              </span>
              <span className="wf-text" aria-hidden="true">
                <span className="wf-title">{card.title}</span>
                <span className="wf-sub">{card.sub}</span>
              </span>
              {problems.has(n.id) && (
                <span className="wf-flag" aria-hidden="true">
                  !
                </span>
              )}
            </button>
          );
        })}

        {slots.map((s) => {
          if (!s.from) return null; // an empty canvas shows the trigger tile instead
          const k = key(s);
          const p = slotPos(s);
          const top = p.y + (H - SLOT) / 2;
          const open = menu === k;
          return (
            <Fragment key={k}>
              <button type="button" className="slot" style={{ left: p.x, top }} aria-label={t("builder.addNode")} aria-expanded={open} onClick={() => setMenu(open ? null : k)}>
                <span aria-hidden="true">+</span>
              </button>
              {open && (
                <div
                  className="canvas-menu"
                  role="group"
                  aria-label={t("builder.addNode")}
                  style={{ left: p.x + SLOT + 12, top: top - 4 }}
                  onKeyDown={(e) => {
                    if (e.key === "Escape") setMenu(null);
                  }}
                >
                  <button
                    type="button"
                    className="pick"
                    onClick={() => {
                      setMenu(null);
                      onSlot(s.line);
                    }}
                  >
                    <strong>{t("builder.addReaction")}</strong>
                    <span>{t("builder.reactionHint")}</span>
                  </button>
                  {s.line === "main" && !model.condition && (
                    <button
                      type="button"
                      className="pick"
                      onClick={() => {
                        setMenu(null);
                        onCondition();
                      }}
                    >
                      <strong>{t("builder.condition")}</strong>
                      <span>{t("builder.conditionHint")}</span>
                    </button>
                  )}
                </div>
              )}
            </Fragment>
          );
        })}
      </div>
      {!model.trigger && (
        <button type="button" className="start-empty" onClick={() => onSlot("trigger")}>
          <span className="start-plus" aria-hidden="true">+</span>
          <strong>{t("builder.addTrigger")}</strong>
          <span>{t("builder.triggerLead")}</span>
        </button>
      )}
    </div>
  );
}
