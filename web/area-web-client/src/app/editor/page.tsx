import { redirect } from 'next/navigation'

export default function WorkflowEditor() {
  const authenticated = false;
  if (!authenticated) {
    redirect('/login')
  }

  return (
    <div>
      <h1>Workflow Editor</h1>
    </div>
  );
}
