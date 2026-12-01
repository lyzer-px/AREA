import { redirect } from 'next/navigation'

export default function Admin() {
    const authenticated = false;
    if (!authenticated) {
        redirect('/login')
    }
    return (
        <div>
            <h1>Admin</h1>
        </div>
    );
}
