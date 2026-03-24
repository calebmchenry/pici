import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/preact";
import { afterEach, describe, expect, it, vi } from "vitest";
import { DirectorySidebar } from "./DirectorySidebar";

const FILES = [
  { name: "alpha.png", path: "alpha.png" },
  { name: "bravo.png", path: "sub/bravo.png" },
  { name: "charlie.png", path: "sub/deep/charlie.png" }
];

describe("DirectorySidebar", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders root files and folders from a nested tree", () => {
    render(<DirectorySidebar files={FILES} currentPath="alpha.png" onSelect={vi.fn()} />);

    expect(screen.getByText("alpha.png")).toBeTruthy();
    expect(screen.getByRole("button", { name: "sub" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "bravo.png" })).toBeNull();
  });

  it("renders thumbnail URLs for visible files", () => {
    render(<DirectorySidebar files={FILES} currentPath="alpha.png" onSelect={vi.fn()} />);

    const thumbnail = screen.getByRole("img", { name: "alpha.png" });
    expect(thumbnail.getAttribute("src")).toBe("/api/thumbnail?path=alpha.png");
    expect(thumbnail.getAttribute("loading")).toBe("lazy");
  });

  it("expands and collapses folders", () => {
    render(<DirectorySidebar files={FILES} currentPath="alpha.png" onSelect={vi.fn()} />);

    const subFolder = screen.getByRole("button", { name: "sub" });
    expect(subFolder.getAttribute("aria-expanded")).toBe("false");

    fireEvent.click(subFolder);
    expect(subFolder.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByRole("button", { name: "bravo.png" })).toBeTruthy();

    fireEvent.click(subFolder);
    expect(subFolder.getAttribute("aria-expanded")).toBe("false");
    expect(screen.queryByRole("button", { name: "bravo.png" })).toBeNull();
  });

  it("calls onSelect with a nested file path", () => {
    const onSelect = vi.fn();
    render(<DirectorySidebar files={FILES} currentPath="alpha.png" onSelect={onSelect} />);

    fireEvent.click(screen.getByRole("button", { name: "sub" }));
    fireEvent.click(screen.getByRole("button", { name: "bravo.png" }));
    expect(onSelect).toHaveBeenCalledWith("sub/bravo.png");
  });

  it("auto-expands active image ancestors and highlights active file", async () => {
    render(<DirectorySidebar files={FILES} currentPath="sub/deep/charlie.png" onSelect={vi.fn()} />);

    await waitFor(() => {
      expect(screen.getByRole("button", { name: "sub" }).getAttribute("aria-expanded")).toBe("true");
      expect(screen.getByRole("button", { name: "deep" }).getAttribute("aria-expanded")).toBe("true");
      expect(screen.getByRole("button", { name: "charlie.png" }).className).toContain("sidebar-file-button-active");
    });
  });

  it("moves focus with ArrowDown and ArrowUp through visible sidebar items", () => {
    render(<DirectorySidebar files={FILES} currentPath="alpha.png" onSelect={vi.fn()} />);

    const subFolder = screen.getByRole("button", { name: "sub" });
    const alpha = screen.getByRole("button", { name: "alpha.png" });

    subFolder.focus();
    expect(document.activeElement).toBe(subFolder);

    fireEvent.keyDown(subFolder, { key: "ArrowDown" });
    expect(document.activeElement).toBe(alpha);

    fireEvent.keyDown(alpha, { key: "ArrowUp" });
    expect(document.activeElement).toBe(subFolder);
  });

  it("stops at the last visible item on ArrowDown", () => {
    render(<DirectorySidebar files={FILES} currentPath="alpha.png" onSelect={vi.fn()} />);

    const alpha = screen.getByRole("button", { name: "alpha.png" });
    alpha.focus();
    expect(document.activeElement).toBe(alpha);

    fireEvent.keyDown(alpha, { key: "ArrowDown" });
    expect(document.activeElement).toBe(alpha);
  });

  it("selects the focused file on Enter", () => {
    const onSelect = vi.fn();
    render(<DirectorySidebar files={FILES} currentPath="alpha.png" onSelect={onSelect} />);

    const alpha = screen.getByRole("button", { name: "alpha.png" });
    alpha.focus();

    fireEvent.keyDown(alpha, { key: "Enter" });
    expect(onSelect).toHaveBeenCalledWith("alpha.png");
  });

  it("toggles folders on Enter", () => {
    render(<DirectorySidebar files={FILES} currentPath="alpha.png" onSelect={vi.fn()} />);

    const subFolder = screen.getByRole("button", { name: "sub" });
    subFolder.focus();
    expect(subFolder.getAttribute("aria-expanded")).toBe("false");

    fireEvent.keyDown(subFolder, { key: "Enter" });
    expect(subFolder.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByRole("button", { name: "bravo.png" })).toBeTruthy();

    fireEvent.keyDown(subFolder, { key: "Enter" });
    expect(subFolder.getAttribute("aria-expanded")).toBe("false");
  });

  it("expands on ArrowRight and collapses on ArrowLeft", () => {
    render(<DirectorySidebar files={FILES} currentPath="alpha.png" onSelect={vi.fn()} />);

    const subFolder = screen.getByRole("button", { name: "sub" });
    subFolder.focus();
    expect(subFolder.getAttribute("aria-expanded")).toBe("false");

    fireEvent.keyDown(subFolder, { key: "ArrowRight" });
    expect(subFolder.getAttribute("aria-expanded")).toBe("true");

    fireEvent.keyDown(subFolder, { key: "ArrowLeft" });
    expect(subFolder.getAttribute("aria-expanded")).toBe("false");
  });

  it("keeps arrow-key events scoped to the sidebar when focused", () => {
    render(<DirectorySidebar files={FILES} currentPath="alpha.png" onSelect={vi.fn()} />);

    let documentKeydownCalls = 0;
    const handler = () => {
      documentKeydownCalls += 1;
    };
    document.addEventListener("keydown", handler);

    try {
      const subFolder = screen.getByRole("button", { name: "sub" });
      subFolder.focus();

      fireEvent.keyDown(subFolder, { key: "ArrowDown" });
      expect(documentKeydownCalls).toBe(0);
    } finally {
      document.removeEventListener("keydown", handler);
    }
  });
});
