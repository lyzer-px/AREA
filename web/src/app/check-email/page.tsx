import ResendLink from "../../components/resend-link";

// SCR-03. Check your email (UC-A1, UC-A2 3a).
export default function CheckEmail() {
  return (
    <main>
      <h1>Check your email</h1>
      <p>We sent a link to your address. It works for 24 hours. The email can take a few minutes to arrive.</p>
      <h2>No email?</h2>
      <ResendLink />
    </main>
  );
}
