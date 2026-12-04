// Names come from the API. JSX escapes them, so markup is shown as text (F7).
export type Workflow = { id: number; name: string };

export default function WorkflowList({ workflows }: { workflows: Workflow[] }) {
  return (
    <ul>
      {workflows.map((w) => (
        <li key={w.id}>{w.name}</li>
      ))}
    </ul>
  );
}
