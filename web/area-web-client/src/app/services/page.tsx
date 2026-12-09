import { redirect } from 'next/navigation'

export default function Services() {
  const authenticated = false;
  if (!authenticated) {
    redirect('/login')
  }

  return (
    <div>
      <h1>Services</h1>
      <p>Browse services and connect your accounts to use their related nodes.</p>
      <li>
        <ul><a>Github</a></ul>
        <ul><a>Gmail</a></ul>
        <ul><a>Calendar</a></ul>
        <ul><a>Discord</a></ul>
        <ul><a>Spotify</a></ul>
      </li>
    </div>
  );
}
