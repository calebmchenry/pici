import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/preact";
import { afterEach, describe, expect, it, vi } from "vitest";
import { DirectorySidebar } from "./DirectorySidebar";

const FILES = [
  { name: "alpha.png", path: "alpha.png" },
  { name: "bravo.png", path: "sub/bravo.png" },
  { name: "charlie.png", path: "sub/deep/charlie.png" }
];

const FILES_WITH_EXTRA_FOLDER = [
  ...FILES,
  { name: "delta.png", path: "other/delta.png" }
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

    const alphaButton = screen.getByRole("button", { name: "alpha.png" });
    const thumbnail = alphaButton.querySelector("img.sidebar-thumbnail");

    expect(thumbnail).toBeTruthy();
    expect(thumbnail?.getAttribute("src")).toBe("/api/thumbnail?path=alpha.png");
    expect(thumbnail?.getAttribute("loading")).toBe("lazy");
    expect(thumbnail?.getAttribute("aria-hidden")).toBe("true");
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

  it("does not collapse a protected ancestor folder on click", () => {
    render(<DirectorySidebar files={FILES} currentPath="sub/deep/charlie.png" onSelect={vi.fn()} />);

    const subFolder = screen.getByRole("button", { name: "sub" });
    expect(subFolder.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByRole("button", { name: "charlie.png" })).toBeTruthy();

    fireEvent.click(subFolder);
    expect(subFolder.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByRole("button", { name: "charlie.png" })).toBeTruthy();
  });

  it("does not collapse a protected grandparent folder on click", () => {
    const deepFiles = [
      { name: "alpha.png", path: "alpha.png" },
      { name: "echo.png", path: "a/b/c/d/echo.png" }
    ];
    render(
      <DirectorySidebar files={deepFiles} currentPath="a/b/c/d/echo.png" onSelect={vi.fn()} />
    );

    const grandparent = screen.getByRole("button", { name: "a" });
    expect(grandparent.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByRole("button", { name: "echo.png" })).toBeTruthy();

    fireEvent.click(grandparent);
    expect(grandparent.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByRole("button", { name: "echo.png" })).toBeTruthy();
  });

  it("does not collapse a protected ancestor folder on ArrowLeft", () => {
    render(<DirectorySidebar files={FILES} currentPath="sub/deep/charlie.png" onSelect={vi.fn()} />);

    const deepFolder = screen.getByRole("button", { name: "deep" });
    deepFolder.focus();
    fireEvent.keyDown(deepFolder, { key: "ArrowLeft" });

    expect(deepFolder.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByRole("button", { name: "charlie.png" })).toBeTruthy();
  });

  it("does not collapse a protected folder on Enter or Space", () => {
    render(<DirectorySidebar files={FILES} currentPath="sub/deep/charlie.png" onSelect={vi.fn()} />);

    const deepFolder = screen.getByRole("button", { name: "deep" });
    deepFolder.focus();

    fireEvent.keyDown(deepFolder, { key: "Enter" });
    expect(deepFolder.getAttribute("aria-expanded")).toBe("true");

    fireEvent.keyDown(deepFolder, { key: " " });
    expect(deepFolder.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByRole("button", { name: "charlie.png" })).toBeTruthy();
  });

  it("still collapses non-protected folders", () => {
    render(
      <DirectorySidebar
        files={FILES_WITH_EXTRA_FOLDER}
        currentPath="sub/deep/charlie.png"
        onSelect={vi.fn()}
      />
    );

    const otherFolder = screen.getByRole("button", { name: "other" });
    expect(otherFolder.getAttribute("aria-expanded")).toBe("false");

    fireEvent.click(otherFolder);
    expect(otherFolder.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByRole("button", { name: "delta.png" })).toBeTruthy();

    fireEvent.click(otherFolder);
    expect(otherFolder.getAttribute("aria-expanded")).toBe("false");
    expect(screen.queryByRole("button", { name: "delta.png" })).toBeNull();
  });

  it("allows previously protected folders to collapse after the active path changes", () => {
    const onSelect = vi.fn();
    const { rerender } = render(
      <DirectorySidebar files={FILES} currentPath="sub/deep/charlie.png" onSelect={onSelect} />
    );

    const deepFolder = screen.getByRole("button", { name: "deep" });
    fireEvent.click(deepFolder);
    expect(deepFolder.getAttribute("aria-expanded")).toBe("true");

    rerender(<DirectorySidebar files={FILES} currentPath="alpha.png" onSelect={onSelect} />);

    const deepAfterPathChange = screen.getByRole("button", { name: "deep" });
    fireEvent.click(deepAfterPathChange);

    expect(deepAfterPathChange.getAttribute("aria-expanded")).toBe("false");
    expect(screen.queryByRole("button", { name: "charlie.png" })).toBeNull();
  });

  it("falls back to a placeholder tile when a thumbnail fails", async () => {
    render(<DirectorySidebar files={FILES} currentPath="alpha.png" onSelect={vi.fn()} />);

    const alphaButton = screen.getByRole("button", { name: "alpha.png" });
    const thumbnail = alphaButton.querySelector("img.sidebar-thumbnail");
    if (!(thumbnail instanceof HTMLImageElement)) {
      throw new Error("Thumbnail image not found");
    }

    fireEvent.error(thumbnail);

    await waitFor(() => {
      const fallback = alphaButton.querySelector("div.sidebar-thumbnail-fallback");
      expect(fallback).toBeTruthy();
      expect(fallback?.getAttribute("aria-hidden")).toBe("true");
    });
  });

  it("keeps file selection working after thumbnail fallback", async () => {
    const onSelect = vi.fn();
    render(<DirectorySidebar files={FILES} currentPath="alpha.png" onSelect={onSelect} />);

    const alphaButton = screen.getByRole("button", { name: "alpha.png" });
    const thumbnail = alphaButton.querySelector("img.sidebar-thumbnail");
    if (!(thumbnail instanceof HTMLImageElement)) {
      throw new Error("Thumbnail image not found");
    }

    fireEvent.error(thumbnail);
    await waitFor(() => {
      expect(alphaButton.querySelector("div.sidebar-thumbnail-fallback")).toBeTruthy();
    });

    fireEvent.click(alphaButton);
    expect(onSelect).toHaveBeenCalledWith("alpha.png");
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
