import Link from "next/link";
import SignOut from "./sign-out";

// Nav is the main menu of every signed-in page (4.1 Shared elements), for the screens built so far.
export default function Nav() {
  return (
    <nav aria-label="Main">
      <Link href="/workflows">Workflows</Link> · <Link href="/services">Services</Link> · <SignOut />
    </nav>
  );
}
