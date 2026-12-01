import { redirect } from 'next/navigation'

export default function Services() {
  const authenticated = false;
  if (!authenticated) {
    redirect('/login')
  }

  return (
    <div>
      <h1>Services</h1>
    </div>
  );
}
