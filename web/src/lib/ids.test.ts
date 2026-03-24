import { afterEach, describe, expect, it, vi } from "vitest";
import { generateShortId } from "./ids";

function mockGeneratedIds(ids: string[]) {
  let index = 0;

  return vi.spyOn(crypto, "getRandomValues").mockImplementation((array: Uint8Array) => {
    const current = ids[Math.min(index, ids.length - 1)] ?? "000000";
    index += 1;
    array[0] = Number.parseInt(current.slice(0, 2), 16);
    array[1] = Number.parseInt(current.slice(2, 4), 16);
    array[2] = Number.parseInt(current.slice(4, 6), 16);
    return array;
  });
}

describe("generateShortId", () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("returns lowercase 6-character hex IDs", () => {
    mockGeneratedIds(["a1b2c3"]);
    const id = generateShortId(new Set());
    expect(id).toBe("a1b2c3");
    expect(id).toMatch(/^[0-9a-f]{6}$/);
  });

  it("returns unique IDs when called repeatedly with an accumulating set", () => {
    mockGeneratedIds(["000001", "000002", "000003", "000004"]);

    const existing = new Set<string>();
    const created = Array.from({ length: 4 }, () => {
      const id = generateShortId(existing);
      existing.add(id);
      return id;
    });

    expect(created).toEqual(["000001", "000002", "000003", "000004"]);
    expect(new Set(created).size).toBe(created.length);
  });

  it("retries when the first generated ID collides", () => {
    const getRandomValues = mockGeneratedIds(["a1b2c3", "d4e5f6"]);

    const id = generateShortId(new Set(["a1b2c3"]));
    expect(id).toBe("d4e5f6");
    expect(getRandomValues).toHaveBeenCalledTimes(2);
  });

  it("throws after 10 collisions", () => {
    const getRandomValues = mockGeneratedIds(["a1b2c3"]);

    expect(() => generateShortId(new Set(["a1b2c3"]))).toThrow(
      "failed to generate unique short ID after 10 attempts"
    );
    expect(getRandomValues).toHaveBeenCalledTimes(10);
  });
});
