import { fireEvent, screen, waitFor } from "@testing-library/react";
import { expect, test } from "vitest";
import { answer, problem, renderPage, requests, router, serverURL } from "../../test/setup";
import Workflows from "./page";

test("a 401 goes to sign in", async () => {
  problem(401, "not_signed_in");
  renderPage(<Workflows />);
  await waitFor(() => expect(router.replace).toHaveBeenCalledWith("/sign-in"));
  expect(screen.queryByRole("alert")).toBeNull();
});

test("sign out ends the session, then goes to sign in", async () => {
  answer(200, { workflows: [] });
  answer(204);
  renderPage(<Workflows />);
  await waitFor(() => expect(screen.queryByRole("status")).toBeNull());
  fireEvent.click(screen.getByRole("button", { name: "Sign out" }));
  await waitFor(() => expect(router.replace).toHaveBeenCalledWith("/sign-in"));
  expect(requests[1].method).toBe("DELETE");
  expect(requests[1].url).toBe(`${serverURL}/sessions/current`);
});
