import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { beforeEach, expect, test } from "vitest";
import {
  answer,
  answerAt,
  problem,
  renderPage,
  requests as all,
  router,
  serverURL,
} from "../../test/setup";
import Account from "../account/page";
import Workflows from "./page";

const draft = {
  id: "w1",
  name: "Saturday ping",
  trigger: "timeblock.every",
  status: "draft",
  enabled: false,
  missing: [{ service: "discord", reason: "not connected" }],
  notices: [],
};
const complete = {
  ...draft,
  id: "w2",
  name: "Daily",
  status: "complete",
  missing: [],
};

function row(name: string) {
  return within(screen.getByText(name).closest("tr")!);
}

// The catalogue and each row's last run are read in any order: they answer by path, and are left out of `requests`.
const side = (r: Request) =>
  /\/services$|\/runs$/.test(new URL(r.url).pathname);
const requests = new Proxy(all, {
  get: (target, key) =>
    Reflect.get(
      target.filter((r) => !side(r)),
      key,
    ),
});
beforeEach(() => {
  answerAt("/services", 200, { services: [] });
  for (const id of ["w1", "w2"])
    answerAt(`/workflows/${id}/runs`, 200, { runs: [], next_page: null });
});

test("a 401 goes to sign in", async () => {
  problem(401, "not_signed_in");
  renderPage(<Workflows />);
  await waitFor(() => expect(router.replace).toHaveBeenCalledWith("/sign-in"));
  expect(screen.queryByRole("alert")).toBeNull();
});

// Sign out is on the Account screen (SCR-17), not in the main menu.
test("sign out ends the session, then goes to sign in", async () => {
  answer(204);
  renderPage(<Account />);
  fireEvent.click(screen.getByRole("button", { name: "Sign out" }));
  await waitFor(() => expect(router.replace).toHaveBeenCalledWith("/sign-in"));
  expect(requests[0].method).toBe("DELETE");
  expect(requests[0].url).toBe(`${serverURL}/sessions/current`);
});

// Test case 7.
test("loading, then empty", async () => {
  answer(200, { workflows: [] });
  renderPage(<Workflows />);
  expect(screen.getByRole("status").textContent).toBe("Loading…");
  await screen.findByText("No workflow yet");
  expect(
    screen.getByRole("link", { name: "New workflow" }).getAttribute("href"),
  ).toBe("/workflows/new");
});

test("a failed list offers Try again, which asks again", async () => {
  problem(500, "internal_error");
  answer(200, { workflows: [complete] });
  renderPage(<Workflows />);
  fireEvent.click(await screen.findByRole("button", { name: "Try again" }));
  await screen.findByText("Daily");
  expect(requests).toHaveLength(2);
});

// Test case 5.
test("a draft cannot be switched on, and says why", async () => {
  answer(200, { workflows: [draft, complete] });
  renderPage(<Workflows />);
  await screen.findByText("Saturday ping");
  const on = row("Saturday ping").getByRole("checkbox", {
    name: "On",
  }) as HTMLInputElement;
  expect(on.disabled).toBe(true);
  expect(
    row("Saturday ping").getByText(/Not complete: Discord is not connected/),
  ).toBeTruthy();
  expect(
    (row("Daily").getByRole("checkbox", { name: "On" }) as HTMLInputElement)
      .disabled,
  ).toBe(false);
  expect(
    row("Daily")
      .getByRole("link", { name: "Open in the builder" })
      .getAttribute("href"),
  ).toBe("/workflows/w2");
  expect(
    row("Daily")
      .getByRole("link", { name: "Run history" })
      .getAttribute("href"),
  ).toBe("/workflows/w2/runs");
});

test("a refused enable shows its message on the row", async () => {
  answer(200, { workflows: [complete] });
  problem(422, "workflow_not_complete");
  renderPage(<Workflows />);
  await screen.findByText("Daily");
  fireEvent.click(row("Daily").getByRole("checkbox", { name: "On" }));
  expect((await row("Daily").findByRole("alert")).textContent).toContain(
    "This workflow is not complete",
  );
  expect(requests[1].method).toBe("POST");
  expect(requests[1].url).toBe(`${serverURL}/workflows/w2/enable`);
});

test("switching on asks the server, then reloads the list", async () => {
  answer(200, { workflows: [complete] });
  answer(200, {
    workflow: {
      ...complete,
      enabled: true,
      errors: [],
      updated_at: "2026-12-10T10:00:00Z",
    },
  });
  answer(200, { workflows: [{ ...complete, enabled: true }] });
  renderPage(<Workflows />);
  await screen.findByText("Daily");
  fireEvent.click(row("Daily").getByRole("checkbox", { name: "On" }));
  await waitFor(() =>
    expect(
      (row("Daily").getByRole("checkbox", { name: "On" }) as HTMLInputElement)
        .checked,
    ).toBe(true),
  );
  expect(requests.map((r) => `${r.method} ${r.url}`)).toEqual([
    `GET ${serverURL}/workflows`,
    `POST ${serverURL}/workflows/w2/enable`,
    `GET ${serverURL}/workflows`,
  ]);
});

test("Delete asks first: Cancel sends nothing, Delete deletes", async () => {
  answer(200, { workflows: [complete] });
  renderPage(<Workflows />);
  await screen.findByText("Daily");
  fireEvent.click(row("Daily").getByRole("button", { name: "Delete" }));
  const dialog = screen.getByRole("dialog", { name: "Delete “Daily”?" });
  expect(dialog.textContent).toContain("Its run records are kept.");
  fireEvent.click(within(dialog).getByRole("button", { name: "Cancel" }));
  expect(screen.queryByRole("dialog")).toBeNull();
  expect(requests).toHaveLength(1);

  answer(204);
  answer(200, { workflows: [] });
  fireEvent.click(row("Daily").getByRole("button", { name: "Delete" }));
  fireEvent.click(
    within(screen.getByRole("dialog")).getByRole("button", { name: "Delete" }),
  );
  await screen.findByText("No workflow yet");
  expect(requests[1].method).toBe("DELETE");
  expect(requests[1].url).toBe(`${serverURL}/workflows/w2`);
});

// UC-W11: Run now is locked for a draft; it starts a run and opens it; a run in flight says so.
test("Run now starts a run and opens it", async () => {
  answer(200, { workflows: [draft, complete] });
  answer(202, { run_id: "r1" });
  renderPage(<Workflows />);
  await screen.findByText("Daily");
  expect(
    (
      row("Saturday ping").getByRole("button", {
        name: "Run now",
      }) as HTMLButtonElement
    ).disabled,
  ).toBe(true);
  fireEvent.click(row("Daily").getByRole("button", { name: "Run now" }));
  await waitFor(() => expect(router.push).toHaveBeenCalledWith("/runs/r1"));
  expect(requests[1].method).toBe("POST");
  expect(requests[1].url).toBe(`${serverURL}/workflows/w2/run`);
});

test("Run now refused while a run is in flight shows why", async () => {
  answer(200, { workflows: [complete] });
  problem(409, "run_in_progress");
  renderPage(<Workflows />);
  await screen.findByText("Daily");
  fireEvent.click(row("Daily").getByRole("button", { name: "Run now" }));
  expect((await row("Daily").findByRole("alert")).textContent).toContain(
    "This workflow is already running.",
  );
  expect(router.push).not.toHaveBeenCalled();
});
