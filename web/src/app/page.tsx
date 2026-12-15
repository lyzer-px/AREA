import { redirect } from "next/navigation";

// The home address goes to the workflows, which is the first screen of a signed-in user.
export default function Home() {
  redirect("/workflows");
}
