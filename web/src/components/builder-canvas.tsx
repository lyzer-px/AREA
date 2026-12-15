"use client";

import { layout, type Line, type Model } from "../lib/builder";
import { useT } from "../lib/lang";

export type Card = { title: string; sub: string; avatar: string; kind: "trigger" | "reaction" | "condition" };

export const COL = 232; // the distance between two columns
export const ROW = 130; // the distance between the line and a branch
const X0 = 56;
const Y0 = 180;
const W = 180;
const H = 76;
const SLOT = 36;

// Canvas draws the workflow: the trigger first, the line of reactions, then the condition with its branches above
// (then) and below (else). Every empty place where a node can go is a slot. Each node and slot is a button, so the
// canvas works with the keyboard; the picker and the panel are opened from here.
export default function Canvas({
  model,
  cards,
  problems,
  selected,
  onSelect,
  onSlot,
}: {
  model: Model;
  cards: Map<string, Card>;
  problems: Set<string>;
  selected: string | null;
  onSelect: (id: string) => void;
  onSlot: (line: Line, from?: string) => void;
}) {
  const { t } = useT();
  const { nodes, links, slots } = layout(model);
  const at = (col: number, row: number) => ({ x: X0 + col * COL, y: Y0 + row * ROW });
  const pos = new Map(nodes.map((n) => [n.id, at(n.col, n.row)]));
  const width = X0 + (Math.max(0, ...nodes.map((n) => n.col), ...slots.map((s) => s.col)) + 1) * COL;
  const height = Y0 * 2 + ROW;
  // A line from the right edge of one card to the left edge of the next, curved when the next one is in a branch.
  const curve = (x1: number, y1: number, x2: number, y2: number) => `M ${x1} ${y1} C ${x1 + 48} ${y1}, ${x2 - 48} ${y2}, ${x2} ${y2}`;

  return (
    <div className="canvas-scroll">
      <div className="canvas" style={{ width, height }}>
        <svg className="canvas-links" width={width} height={height} aria-hidden="true">
          {links.map((l) => {
            const a = pos.get(l.from);
            const b = pos.get(l.to);
            if (!a || !b) return null;
            return <path key={`${l.from}-${l.to}`} d={curve(a.x + W, a.y + H / 2, b.x, b.y + H / 2)} className="link" />;
          })}
          {slots.map((s) => {
            const a = s.from && pos.get(s.from);
            if (!a) return null;
            const b = at(s.col, s.row);
            return <path key={`slot-${s.line}-${s.from}`} d={curve(a.x + W, a.y + H / 2, b.x, b.y + SLOT / 2)} className="link link-slot" />;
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
              className={`wf-node wf-node-${card.kind}${problems.has(n.id) ? " wf-node-problem" : ""}`}
              style={{ left: p.x, top: p.y }}
              aria-pressed={selected === n.id}
              aria-label={`${card.title}, ${card.sub}${problems.has(n.id) ? `, ${t("builder.problems")}` : ""}`}
              onClick={() => onSelect(n.id)}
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
          const p = at(s.col, s.row);
          if (!s.from) {
            return (
              <button key="slot-trigger" type="button" className="slot slot-wide" style={{ left: p.x, top: p.y + (H - SLOT) / 2 }} onClick={() => onSlot(s.line)}>
                <span aria-hidden="true">+</span> {t("builder.addTrigger")}
              </button>
            );
          }
          return (
            <button
              key={`slot-${s.line}-${s.from}`}
              type="button"
              className="slot"
              style={{ left: p.x, top: p.y + (H - SLOT) / 2 }}
              aria-label={t("builder.addNode")}
              onClick={() => onSlot(s.line, s.from)}
            >
              <span aria-hidden="true">+</span>
            </button>
          );
        })}

        {!model.trigger && (
          <p className="canvas-hint" style={{ left: X0, top: 40 }}>
            {t("builder.startHint")}
          </p>
        )}
      </div>
    </div>
  );
}
