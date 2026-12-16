"use client";

import { useEffect, useRef, useState, type DragEvent, type PointerEvent, type ReactNode } from "react";
import { layout, type Line, type Model, type Slot } from "../lib/builder";
import { useT } from "../lib/lang";
import { DRAG_TYPE, ServiceTile, type Dragged } from "./builder-picker";
import { BoltIcon, FitIcon, HandIcon, PointerIcon } from "./icons";

// A node as the canvas draws it. problem replaces the subtitle when the last save found one at this node.
export type Card = { title: string; sub: string; service: string; kind: "trigger" | "reaction" | "condition"; problem?: string };

// Sizes measured on the SCR-09 mockups: an 80 px tile, 220 px between columns, branches 120 px above and below
// and 20 px further right.
export const COL = 220;
export const ROW = 120;
const X0 = 80;
const Y0 = 300;
const T = 80; // the tile
const SLOT = 32;
const GAP = 60; // from a tile to the + after it
const PORT = 22; // then and else leave the condition this far from its top and bottom
const ZOOMS = [0.5, 0.75, 0.9, 1, 1.1, 1.25, 1.5];

type Point = { x: number; y: number };
type Rect = { x: number; y: number; w: number; h: number };
// A pointer drag moves the canvas (no id) or one node, draws a selection marquee, or moves a whole group. ox, oy:
// where the thing dragged was (or the marquee started, in canvas-relative pixels) when the pointer went down.
type Drag = { id?: string; x: number; y: number; ox: number; oy: number; moved: boolean; marquee?: boolean; group?: Record<string, Point> };

function dragged(e: DragEvent): Dragged | null {
  try {
    return JSON.parse(e.dataTransfer.getData(DRAG_TYPE)) as Dragged;
  } catch {
    return null;
  }
}

// Canvas draws the workflow: the trigger first, the line of reactions, then the condition with its branches above
// (then) and below (else). Every empty place where a node can go is a + slot; a picker item can be dropped on it.
// Each node and slot is a button, so the canvas works with the keyboard. Drag the background to pan, a node to move
// it. Moves and zoom are kept on screen only: the server stores no positions.
export default function Canvas({
  model,
  cards,
  selected,
  onSelect,
  onSlot,
  onDrop,
  onAddNode,
  onRemoveMany,
  onCutLink,
  onMoveNode,
  children,
}: {
  model: Model;
  cards: Map<string, Card>;
  selected: string | null;
  onSelect: (id: string) => void;
  onSlot: (line: Line) => void;
  onDrop: (line: Line, item: Dragged) => void;
  onAddNode?: () => void;
  onRemoveMany: (ids: string[]) => void;
  onCutLink: (id: string) => void;
  onMoveNode: (id: string, line: Line) => void;
  children?: ReactNode;
}) {
  const { t } = useT();
  const { nodes, links, slots } = layout(model);
  const [pan, setPan] = useState<Point>({ x: 0, y: 0 });
  const [zoom, setZoom] = useState(1);
  const [offsets, setOffsets] = useState<Record<string, Point>>({});
  const [over, setOver] = useState<string | null>(null); // the slot a picker item is dragged over
  const [mode, setMode] = useState<"pan" | "select">("pan");
  const [marquee, setMarquee] = useState<Rect | null>(null); // the selection rectangle, in canvas-relative pixels
  const [multi, setMulti] = useState<Set<string>>(new Set()); // nodes picked by a marquee: moved and deleted together
  const scroll = useRef<HTMLDivElement>(null);
  const drag = useRef<Drag | null>(null);
  const dropped = useRef(false); // a drag ends with a click on its node: that click does not select

  // The wheel zooms. React registers onWheel as passive, so preventDefault needs a native non-passive listener.
  useEffect(() => {
    const el = scroll.current;
    if (!el) return;
    const onWheel = (e: WheelEvent) => {
      e.preventDefault();
      setZoom((z) => ZOOMS[Math.min(ZOOMS.length - 1, Math.max(0, ZOOMS.indexOf(z) + (e.deltaY < 0 ? 1 : -1)))]);
    };
    el.addEventListener("wheel", onWheel, { passive: false });
    return () => el.removeEventListener("wheel", onWheel);
  }, []);

  // Delete or Backspace removes a marquee selection (a single node is handled by the builder).
  useEffect(() => {
    if (multi.size === 0) return;
    const onKey = (e: KeyboardEvent) => {
      if ((e.target as Element | null)?.closest("input, textarea, select, [contenteditable]")) return;
      if (e.key !== "Backspace" && e.key !== "Delete") return;
      e.preventDefault();
      onRemoveMany([...multi]);
      setMulti(new Set());
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [multi, onRemoveMany]);

  const at = (col: number, row: number): Point => ({ x: X0 + col * COL + (row === 0 ? 0 : 20), y: Y0 + row * ROW });
  const shift = (id: string | undefined, p: Point): Point => {
    const d = id ? offsets[id] : undefined;
    return d ? { x: p.x + d.x, y: p.y + d.y } : p;
  };
  const pos = new Map(nodes.map((n) => [n.id, shift(n.id, at(n.col, n.row))]));
  // A slot sits GAP after its node, so it moves with that node.
  const slotPos = (s: Slot): Point => {
    const a = s.from ? pos.get(s.from) : undefined;
    return a ? { x: a.x + T + GAP, y: a.y + (T - SLOT) / 2 } : at(s.col, s.row);
  };
  const key = (s: Slot) => `slot-${s.line}-${s.from}`;
  // Where a link leaves a node: the condition has two exits, then above and else below.
  const exit = (id: string, label?: "then" | "else"): Point => {
    const a = pos.get(id) ?? { x: 0, y: 0 };
    return { x: a.x + T, y: a.y + (label === "then" ? PORT : label === "else" ? T - PORT : T / 2) };
  };
  const curve = (a: Point, b: Point) => {
    const dx = (b.x - a.x) / 2;
    return `M ${a.x} ${a.y} C ${a.x + dx} ${a.y}, ${b.x - dx} ${b.y}, ${b.x} ${b.y}`;
  };

  // A client point (pan and zoom removed) in the canvas's own coordinates, and the + slot under it, if any.
  const toCanvas = (cx: number, cy: number): Point => {
    const box = scroll.current?.getBoundingClientRect();
    return { x: (cx - (box?.left ?? 0) - pan.x) / zoom, y: (cy - (box?.top ?? 0) - pan.y) / zoom };
  };
  const slotAt = (cx: number, cy: number): Slot | undefined => {
    const p = toCanvas(cx, cy);
    return slots.find((s) => {
      if (!s.from) return false;
      const sp = slotPos(s);
      return p.x >= sp.x - 20 && p.x <= sp.x + SLOT + 20 && p.y >= sp.y - 20 && p.y <= sp.y + SLOT + 20;
    });
  };

  const down = (e: PointerEvent<HTMLDivElement>) => {
    const el = e.target as HTMLElement;
    const node = el.closest<HTMLElement>("[data-node]");
    if (e.button !== 0 || (!node && el.closest("button, input, a, .canvas-overlay"))) return;
    dropped.current = false;
    const id = node?.dataset.node;
    if (!id && mode === "select") {
      const box = scroll.current?.getBoundingClientRect();
      drag.current = { x: e.clientX, y: e.clientY, ox: e.clientX - (box?.left ?? 0), oy: e.clientY - (box?.top ?? 0), moved: false, marquee: true };
      return;
    }
    // Dragging a node that is part of the marquee selection moves the whole group.
    const group = id && multi.has(id) ? Object.fromEntries([...multi].map((m) => [m, offsets[m] ?? { x: 0, y: 0 }])) : undefined;
    const start = id ? (offsets[id] ?? { x: 0, y: 0 }) : pan;
    drag.current = { id, x: e.clientX, y: e.clientY, ox: start.x, oy: start.y, moved: false, group };
  };

  const move = (e: PointerEvent<HTMLDivElement>) => {
    const d = drag.current;
    if (!d) return;
    const dx = e.clientX - d.x;
    const dy = e.clientY - d.y;
    if (d.marquee) {
      d.moved = true;
      const box = scroll.current?.getBoundingClientRect();
      const cx = e.clientX - (box?.left ?? 0);
      const cy = e.clientY - (box?.top ?? 0);
      setMarquee({ x: Math.min(d.ox, cx), y: Math.min(d.oy, cy), w: Math.abs(cx - d.ox), h: Math.abs(cy - d.oy) });
      return;
    }
    if (!d.moved) {
      if (Math.hypot(dx, dy) < 4) return; // a small wobble is still a click
      d.moved = true;
      e.currentTarget.setPointerCapture?.(e.pointerId);
    }
    const { id, group } = d;
    if (group) setOffsets((o) => ({ ...o, ...Object.fromEntries(Object.entries(group).map(([m, p]) => [m, { x: p.x + dx / zoom, y: p.y + dy / zoom }])) }));
    else if (id) setOffsets((o) => ({ ...o, [id]: { x: d.ox + dx / zoom, y: d.oy + dy / zoom } }));
    else setPan({ x: d.ox + dx, y: d.oy + dy });
  };

  const up = (e: PointerEvent<HTMLDivElement>) => {
    const d = drag.current;
    drag.current = null;
    if (!d) return;
    if (d.marquee) {
      if (d.moved && marquee) {
        const l = (marquee.x - pan.x) / zoom;
        const tp = (marquee.y - pan.y) / zoom;
        const r = l + marquee.w / zoom;
        const b = tp + marquee.h / zoom;
        const hit = new Set<string>();
        for (const [id, p] of pos) if (p.x < r && p.x + T > l && p.y < b && p.y + T > tp) hit.add(id);
        setMulti(hit);
      } else setMulti(new Set()); // a click on empty space clears the selection
      setMarquee(null);
      return;
    }
    if (!d.moved) return;
    dropped.current = true;
    // A reaction released over a + slot is rewired to that slot's line; other moves stay a visual offset.
    if (d.id && !d.group && cards.get(d.id)?.kind === "reaction") {
      const slot = slotAt(e.clientX, e.clientY);
      if (slot && slot.line !== "trigger") {
        onMoveNode(d.id, slot.line);
        setOffsets((o) => {
          const next = { ...o };
          delete next[d.id!];
          return next;
        });
      }
    }
  };

  // A slot takes a dragged picker item.
  const dropProps = (k: string, line: Line) => ({
    onDragOver: (e: DragEvent) => {
      if (!e.dataTransfer.types.includes(DRAG_TYPE)) return;
      e.preventDefault();
      setOver(k);
    },
    onDragLeave: () => setOver((o) => (o === k ? null : o)),
    onDrop: (e: DragEvent) => {
      e.preventDefault();
      e.stopPropagation(); // the canvas-wide drop below must not also fire
      setOver(null);
      const item = dragged(e);
      if (item) onDrop(line, item);
    },
  });

  // A picker item dropped anywhere else on the canvas goes to the natural line: the trigger, a branch, or the end of the chain.
  const defaultLine: Line = !model.trigger ? "trigger" : model.condition ? "then" : "main";
  const canvasDrop = {
    onDragOver: (e: DragEvent) => {
      if (e.dataTransfer.types.includes(DRAG_TYPE)) e.preventDefault();
    },
    onDrop: (e: DragEvent) => {
      e.preventDefault();
      const item = dragged(e);
      if (item) onDrop(defaultLine, item);
    },
  };

  const step = (d: number) => setZoom((z) => ZOOMS[Math.min(ZOOMS.length - 1, Math.max(0, ZOOMS.indexOf(z) + d))]);

  return (
    <div
      ref={scroll}
      className={`canvas-scroll${mode === "select" ? " canvas-select" : ""}`}
      style={{ backgroundPosition: `${pan.x}px ${pan.y}px` }}
      onPointerDown={down}
      onPointerMove={move}
      onPointerUp={up}
      onPointerCancel={up}
    >
      <div className="canvas" style={{ transform: `translate(${pan.x}px, ${pan.y}px) scale(${zoom})` }} {...canvasDrop}>
        <svg className="canvas-links" aria-hidden="true">
          {links.map((l) => {
            const b = pos.get(l.to);
            if (!pos.has(l.from) || !b) return null;
            return <path key={`${l.from}-${l.to}`} d={curve(exit(l.from, l.label), { x: b.x, y: b.y + T / 2 })} className="link" />;
          })}
          {slots.map((s) => {
            if (!s.from || !pos.has(s.from)) return null;
            const a = exit(s.from);
            const b = slotPos(s);
            return <path key={key(s)} d={`M ${a.x} ${a.y} H ${b.x}`} className="link link-slot" />;
          })}
        </svg>

        {links.map((l) => {
          if (!l.label || !pos.has(l.from)) return null;
          const a = exit(l.from, l.label);
          return (
            <span key={`label-${l.to}`} className={`link-label link-${l.label}`} style={{ left: a.x + 52, top: a.y + (l.label === "then" ? -41 : 43) }}>
              {t(l.label === "then" ? "builder.then" : "builder.else")}
            </span>
          );
        })}

        {nodes.map((n) => {
          const card = cards.get(n.id);
          const p = pos.get(n.id);
          if (!card || !p) return null;
          const ports = card.kind === "condition" ? ["in", "then", "else"] : card.kind === "trigger" ? ["out"] : ["in", "out"];
          return (
            <button
              key={n.id}
              type="button"
              data-node={n.id}
              className={`wf-node wf-node-${card.kind}${card.problem ? " wf-node-problem" : ""}${multi.has(n.id) ? " wf-node-multi" : ""}`}
              style={{ left: p.x, top: p.y }}
              aria-pressed={selected === n.id || multi.has(n.id)}
              aria-label={`${card.title}, ${card.problem ?? card.sub}`}
              onClick={() => {
                if (dropped.current) dropped.current = false;
                else {
                  onSelect(n.id);
                  setMulti(new Set());
                }
              }}
            >
              <ServiceTile id={card.kind === "condition" ? "condition" : card.service} name={card.title} className="wf-avatar" />
              {ports.map((port) => (
                <span key={port} className={`wf-port wf-port-${port}`} aria-hidden="true" />
              ))}
              {card.kind === "trigger" && (
                <span className="wf-bolt" aria-hidden="true">
                  <BoltIcon />
                </span>
              )}
              {card.problem && (
                <span className="wf-flag" aria-hidden="true">
                  !
                </span>
              )}
              <span className="wf-text" aria-hidden="true">
                <span className="wf-title">{card.title}</span>
                <span className="wf-sub">{card.problem ?? card.sub}</span>
              </span>
            </button>
          );
        })}

        {slots.map((s) => {
          if (!s.from) return null; // an empty canvas shows the trigger tile instead
          const k = key(s);
          const p = slotPos(s);
          return over === k ? (
            <div key={k} className="slot-drop" style={{ left: p.x, top: p.y + SLOT / 2 - T / 2 }} {...dropProps(k, s.line)}>
              {t("builder.dropHere")}
            </div>
          ) : (
            <button key={k} type="button" className="slot" style={{ left: p.x, top: p.y }} aria-label={t("builder.addNodeHere")} onClick={() => onSlot(s.line)} {...dropProps(k, s.line)}>
              <span aria-hidden="true">+</span>
            </button>
          );
        })}

        {links.map((l) => {
          const a = pos.get(l.from);
          const b = pos.get(l.to);
          if (!a || !b) return null;
          const from = exit(l.from, l.label);
          return (
            <button
              key={`cut-${l.to}`}
              type="button"
              className="link-cut"
              style={{ left: (from.x + b.x) / 2, top: (from.y + b.y + T / 2) / 2 }}
              aria-label={t("builder.cutLink")}
              onClick={() => onCutLink(l.to)}
            >
              <span aria-hidden="true">×</span>
            </button>
          );
        })}
      </div>

      {marquee && <div className="marquee" style={{ left: marquee.x, top: marquee.y, width: marquee.w, height: marquee.h }} aria-hidden="true" />}

      {!model.trigger && (
        <button type="button" className={`start-empty${over === "start" ? " start-over" : ""}`} onClick={() => onSlot("trigger")} {...dropProps("start", "trigger")}>
          <span className="start-plus" aria-hidden="true">
            +
          </span>
          <strong>{t("builder.addTrigger")}</strong>
          <span>{t("builder.triggerLead")}</span>
        </button>
      )}

      {model.trigger && onAddNode && (
        <button type="button" className="btn canvas-add" onClick={onAddNode}>
          <span aria-hidden="true">+</span> {t("builder.addNode")}
        </button>
      )}

      <ZoomBar zoom={zoom} onIn={() => step(1)} onOut={() => step(-1)} onFit={() => (setZoom(1), setPan({ x: 0, y: 0 }))} mode={mode} onMode={setMode} />
      {children}
    </div>
  );
}

// ZoomBar is the zoom control at the bottom left of the canvas. With no handlers it is shown inactive (loading).
export function ZoomBar({ zoom = 1, onIn, onOut, onFit, mode, onMode }: { zoom?: number; onIn?: () => void; onOut?: () => void; onFit?: () => void; mode?: "pan" | "select"; onMode?: (m: "pan" | "select") => void }) {
  const { t } = useT();
  return (
    <div className="zoom-bar" role="group" aria-label={t("builder.zoom")}>
      {onMode && (
        <>
          <button type="button" className="zoom-mode" aria-label={t("builder.panMode")} aria-pressed={mode === "pan"} onClick={() => onMode("pan")}>
            <HandIcon />
          </button>
          <button type="button" className="zoom-mode" aria-label={t("builder.selectMode")} aria-pressed={mode === "select"} onClick={() => onMode("select")}>
            <PointerIcon />
          </button>
          <span className="zoom-sep" aria-hidden="true" />
        </>
      )}
      <button type="button" aria-label={t("builder.zoomIn")} disabled={!onIn} onClick={onIn}>
        +
      </button>
      <button type="button" aria-label={t("builder.zoomOut")} disabled={!onOut} onClick={onOut}>
        −
      </button>
      <button type="button" aria-label={t("builder.zoomFit")} disabled={!onFit} onClick={onFit}>
        <FitIcon />
      </button>
      <span aria-live="polite">{Math.round(zoom * 100)}%</span>
    </div>
  );
}
