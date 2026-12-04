import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import WorkflowList from "./WorkflowList";

test("a workflow name with markup is shown as text", () => {
  const name = '<script>alert("xss")</script>';
  const { container } = render(<WorkflowList workflows={[{ id: 1, name }]} />);
  expect(screen.getByText(name)).toBeDefined();
  expect(container.querySelector("script")).toBeNull();
});
