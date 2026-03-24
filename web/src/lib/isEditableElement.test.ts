import { describe, expect, it } from "vitest";
import { isEditableElement } from "./isEditableElement";

describe("isEditableElement", () => {
  it("returns true for textarea, input, select, and contenteditable elements", () => {
    const textarea = document.createElement("textarea");
    const input = document.createElement("input");
    const select = document.createElement("select");
    const editableDiv = document.createElement("div");
    editableDiv.setAttribute("contenteditable", "true");

    expect(isEditableElement(textarea)).toBe(true);
    expect(isEditableElement(input)).toBe(true);
    expect(isEditableElement(select)).toBe(true);
    expect(isEditableElement(editableDiv)).toBe(true);
  });

  it("returns false for non-editable elements", () => {
    const button = document.createElement("button");
    const div = document.createElement("div");

    expect(isEditableElement(button)).toBe(false);
    expect(isEditableElement(div)).toBe(false);
    expect(isEditableElement(document.body)).toBe(false);
  });
});
