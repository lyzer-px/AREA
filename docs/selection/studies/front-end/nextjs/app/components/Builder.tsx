"use client";

// The node editor needs the browser, so it is a client component (ADR 0013).
import {
  Background,
  Controls,
  ReactFlow,
  addEdge,
  useEdgesState,
  useNodesState,
  type Connection,
  type Edge,
  type Node,
} from "@xyflow/react";
import "@xyflow/react/dist/style.css";
import { useTranslations } from "next-intl";
import { useCallback } from "react";

export default function Builder() {
  const t = useTranslations("dashboard");
  const initialNodes: Node[] = [
    { id: "trigger", position: { x: 0, y: 0 }, data: { label: t("trigger") } },
    { id: "condition", position: { x: 0, y: 120 }, data: { label: t("condition") } },
    { id: "reaction", position: { x: 0, y: 240 }, data: { label: t("reaction") } },
  ];
  const initialEdges: Edge[] = [
    { id: "trigger-condition", source: "trigger", target: "condition" },
    { id: "condition-reaction", source: "condition", target: "reaction" },
  ];
  const [nodes, , onNodesChange] = useNodesState(initialNodes);
  const [edges, setEdges, onEdgesChange] = useEdgesState(initialEdges);
  // Checkpoint F3: a link drawn with the mouse between two handles is added.
  const onConnect = useCallback((c: Connection) => setEdges((eds) => addEdge(c, eds)), [setEdges]);

  return (
    <div style={{ height: 400 }}>
      <ReactFlow
        nodes={nodes}
        edges={edges}
        onNodesChange={onNodesChange}
        onEdgesChange={onEdgesChange}
        onConnect={onConnect}
        fitView
      >
        <Background />
        <Controls />
      </ReactFlow>
    </div>
  );
}
