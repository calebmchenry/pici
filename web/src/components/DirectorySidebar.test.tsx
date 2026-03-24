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
});
