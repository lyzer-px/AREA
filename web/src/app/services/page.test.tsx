import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { expect, test } from "vitest";
import { answer, problem, renderPage, requests, search, serverURL } from "../../test/setup";
import Services from "./page";

const timeblock = { id: "timeblock", name: "Time block", description: "Starts a workflow at regular times", enabled: true, connection: "none", actions: [], reactions: [] };
const discord = { id: "discord", name: "Discord", description: "Messages in a Discord channel", enabled: true, connection: "none", actions: [], reactions: [] };

function card(name: string) {
  return within(screen.getByRole("heading", { name }).closest("li")!);
}

// Test case 6.
test("Connect opens the server's connect page; the time block needs no account", async () => {
  answer(200, { services: [timeblock, discord] });
  renderPage(<Services />);
  expect(screen.getByRole("status").textContent).toBe("Loading…");
  await screen.findByText("Discord");
  expect(card("Discord").getByRole("link", { name: "Connect" }).getAttribute("href")).toBe(`${serverURL}/services/discord/connect`);
  expect(card("Time block").getByText("Always available")).toBeTruthy();
});

test("a service the server cannot connect has no button", async () => {
  answer(200, { services: [{ ...discord, enabled: false }] });
  renderPage(<Services />);
  expect(await screen.findByText("This service is not available on this server.")).toBeTruthy();
  expect(screen.queryByRole("link", { name: "Connect" })).toBeNull();
});

test("back from Discord: connected, then the address loses its query", async () => {
  window.history.replaceState(null, "", "/services?connected=discord");
  search.params = new URLSearchParams("connected=discord");
  answer(200, { services: [{ ...discord, connection: "active", account_name: "jmk" }] });
  renderPage(<Services />);
  expect(await screen.findByText("Discord is connected.")).toBeTruthy();
  expect(window.location.search).toBe("");
  expect(await screen.findByText(/Connected as jmk/)).toBeTruthy();
});

test("back from Discord with an error shows its message", async () => {
  search.params = new URLSearchParams("error=connect_cancelled");
  answer(200, { services: [discord] });
  renderPage(<Services />);
  expect((await screen.findByRole("alert")).textContent).toBe("Connecting was cancelled.");
});

test("Disconnect asks first, then lists the workflows switched off and what to do in Discord", async () => {
  answer(200, { services: [{ ...discord, connection: "active", account_name: "jmk" }] });
  renderPage(<Services />);
  await screen.findByText("Discord");
  fireEvent.click(card("Discord").getByRole("button", { name: "Disconnect" }));
  const dialog = screen.getByRole("dialog", { name: "Disconnect Discord?" });
  expect(dialog.textContent).toContain("The workflows using Discord will be switched off.");
  fireEvent.click(within(dialog).getByRole("button", { name: "Cancel" }));
  expect(requests).toHaveLength(1);

  answer(200, { service: "discord", disconnected: true, disabled_workflows: [{ id: "w1", name: "Saturday ping" }], revoke_failed: true });
  answer(200, { services: [discord] });
  fireEvent.click(card("Discord").getByRole("button", { name: "Disconnect" }));
  fireEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Disconnect" }));
  expect(await screen.findByText("Saturday ping")).toBeTruthy();
  expect(screen.getByText("Remove AREA in Discord’s settings: the server could not do it.")).toBeTruthy();
  expect(requests[1].method).toBe("DELETE");
  expect(requests[1].url).toBe(`${serverURL}/services/discord/connection`);
  await waitFor(() => expect(card("Discord").getByRole("link", { name: "Connect" })).toBeTruthy());
});

test("a failed catalogue offers Try again, which asks again", async () => {
  problem(500, "internal_error");
  answer(200, { services: [discord] });
  renderPage(<Services />);
  fireEvent.click(await screen.findByRole("button", { name: "Try again" }));
  await screen.findByText("Discord");
  expect(requests).toHaveLength(2);
});
