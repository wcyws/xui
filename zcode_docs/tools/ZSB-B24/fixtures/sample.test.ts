import { describe, it, test, expect } from "vitest";

// Static suite name -> captured.
describe("math", () => {
  // Static string-literal test name -> captured.
  it("adds two numbers", () => {
    expect(1 + 1).toBe(2);
  });

  // Template-literal name -> dynamic (cannot be statically resolved).
  test(`case ${process.env.CASE ?? "default"}`, () => {
    expect(true).toBe(true);
  });

  // .skip modifier on a static name -> captured, modifier recorded.
  it.skip("is skipped", () => {
    expect(false).toBe(true);
  });
});
