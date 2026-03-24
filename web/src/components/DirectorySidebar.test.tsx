import { cleanup, fireEvent, render, screen } from "@testing-library/preact";
import { afterEach, describe, expect, it, vi } from "vitest";
import { DirectorySidebar } from "./DirectorySidebar";

const FILES = [
  { name: "alpha.png", path: "alpha.png" },
  { name: "bravo.jpg", path: "bravo.jpg" }
];

describe("DirectorySidebar", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders file list entries", () => {
    render(<DirectorySidebar files={FILES} currentPath="alpha.png" onSelect={vi.fn()} />);

    expect(screen.getByText("alpha.png")).toBeTruthy();
    expect(screen.getByText("bravo.jpg")).toBeTruthy();
  });

  it("highlights the active item", () => {
    render(<DirectorySidebar files={FILES} currentPath="bravo.jpg" onSelect={vi.fn()} />);

    const activeButton = screen.getByRole("button", { name: "bravo.jpg" });
    const inactiveButton = screen.getByRole("button", { name: "alpha.png" });
    expect(activeButton.className).toContain("sidebar-item-active");
    expect(inactiveButton.className).not.toContain("sidebar-item-active");
  });

  it("calls onSelect with the clicked path", () => {
    const onSelect = vi.fn();
    render(<DirectorySidebar files={FILES} currentPath="alpha.png" onSelect={onSelect} />);

    fireEvent.click(screen.getByRole("button", { name: "bravo.jpg" }));
    expect(onSelect).toHaveBeenCalledWith("bravo.jpg");
  });
});
