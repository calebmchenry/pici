import { describe, expect, it } from "vitest";
import { buildPathTree } from "./treeUtils";

describe("buildPathTree", () => {
  it("builds a nested tree and sorts folders before files", () => {
    const tree = buildPathTree([
      "zeta.png",
      "sub/b.png",
      "sub/deep/c.png",
      "sub/a.png",
      "alpha.png",
      "a/one.png"
    ]);

    expect(tree).toEqual([
      {
        name: "a",
        children: [{ name: "one.png", path: "a/one.png" }]
      },
      {
        name: "sub",
        children: [
          {
            name: "deep",
            children: [{ name: "c.png", path: "sub/deep/c.png" }]
          },
          { name: "a.png", path: "sub/a.png" },
          { name: "b.png", path: "sub/b.png" }
        ]
      },
      { name: "alpha.png", path: "alpha.png" },
      { name: "zeta.png", path: "zeta.png" }
    ]);
  });

  it("supports root-only file lists", () => {
    const tree = buildPathTree(["bravo.jpg", "alpha.png"]);
    expect(tree).toEqual([
      { name: "alpha.png", path: "alpha.png" },
      { name: "bravo.jpg", path: "bravo.jpg" }
    ]);
  });

  it("supports a single deeply nested file", () => {
    const tree = buildPathTree(["sub/deep/nested/image.png"]);
    expect(tree).toEqual([
      {
        name: "sub",
        children: [
          {
            name: "deep",
            children: [
              {
                name: "nested",
                children: [{ name: "image.png", path: "sub/deep/nested/image.png" }]
              }
            ]
          }
        ]
      }
    ]);
  });

  it("normalizes separators and ignores empty entries", () => {
    const tree = buildPathTree(["", "/alpha.png", "sub\\\\bravo.jpg", "sub//deep//charlie.gif"]);
    expect(tree).toEqual([
      {
        name: "sub",
        children: [
          {
            name: "deep",
            children: [{ name: "charlie.gif", path: "sub/deep/charlie.gif" }]
          },
          { name: "bravo.jpg", path: "sub/bravo.jpg" }
        ]
      },
      { name: "alpha.png", path: "alpha.png" }
    ]);
  });
});
