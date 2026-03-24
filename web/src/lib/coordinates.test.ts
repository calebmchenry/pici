import { describe, expect, it } from "vitest";
import { nudge } from "./coordinates";

describe("nudge", () => {
  it("moves points within bounds", () => {
    expect(nudge(50, 50, 3, -2, 100, 100)).toEqual({ x: 53, y: 48 });
  });

  it("clamps to the left edge", () => {
    expect(nudge(0, 50, -1, 0, 100, 100)).toEqual({ x: 0, y: 50 });
  });

  it("clamps to the right edge", () => {
    expect(nudge(100, 50, 1, 0, 100, 100)).toEqual({ x: 100, y: 50 });
  });

  it("clamps to the top edge", () => {
    expect(nudge(50, 0, 0, -1, 100, 100)).toEqual({ x: 50, y: 0 });
  });

  it("clamps to the bottom edge", () => {
    expect(nudge(50, 100, 0, 1, 100, 100)).toEqual({ x: 50, y: 100 });
  });
});
