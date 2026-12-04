import { mount } from "@vue/test-utils";
import { expect, test } from "vitest";
import WorkflowList from "./WorkflowList.vue";

test("a workflow name with markup is shown as text", () => {
  const name = '<script>alert("xss")</script>';
  const wrapper = mount(WorkflowList, { props: { workflows: [{ id: 1, name }] } });
  expect(wrapper.text()).toContain(name);
  expect(wrapper.find("script").exists()).toBe(false);
});
