import { mount } from "@vue/test-utils";
import { expect, test } from "vitest";
import App from "./app.vue";

test("the page shows its text", () => {
  const wrapper = mount(App);
  expect(wrapper.find("h1").text()).toBe("AREA");
  expect(wrapper.text()).toContain("Hello from Nuxt.");
});
