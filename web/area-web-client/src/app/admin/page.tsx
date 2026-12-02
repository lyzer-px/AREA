import { redirect } from 'next/navigation'

export default function Admin() {
    const authenticated = false;
    if (!authenticated) {
        redirect('/login')
    }
    return (
        <div>
            <h1>Admin</h1>
            <h2>Connexted users: 1234</h2>
            <li>
                <ul><a>Stats</a></ul>
                <ul><a>Logs</a></ul>
                <ul><a>User management</a></ul>
                <ul><a>Customer support</a></ul>
                <ul><a>Mailbox</a></ul>
            </li>
        </div>
    );
}
