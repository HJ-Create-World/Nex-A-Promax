import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor, cleanup } from "@testing-library/react";
import { SearchOverlay } from "./SearchOverlay";

const mocks = vi.hoisted(() => ({
  globalSearchForTab: vi.fn(),
}));

vi.mock("../../wailsjs/go/main/App", () => ({
  GlobalSearchForTab: mocks.globalSearchForTab,
}));

vi.mock("../i18n", () => ({
  useI18n: () => ({ t: (k: string) => k, lang: "en", setLang: vi.fn() }),
}));

describe("SearchOverlay", () => {
  beforeEach(() => {
    cleanup();
    vi.clearAllMocks();
  });

  it("empty query does not search", () => {
    render(<SearchOverlay tabId="t1" onClose={vi.fn()} onJump={vi.fn()} />);
    fireEvent.click(screen.getByText("search.run"));
    expect(mocks.globalSearchForTab).not.toHaveBeenCalled();
  });

  it("renders grouped results with highlight", async () => {
    mocks.globalSearchForTab.mockResolvedValue({
      total: 2,
      groups: { "Tab A": [{ role: "user", snippet: "hello world" }, { role: "assistant", snippet: "hi there" }] },
    });
    render(<SearchOverlay tabId="t1" onClose={vi.fn()} onJump={vi.fn()} />);
    fireEvent.change(screen.getByPlaceholderText("search.placeholder"), { target: { value: "hello" } });
    fireEvent.click(screen.getByText("search.run"));
    await waitFor(() => expect(screen.getByText("2search.hits")).toBeTruthy());
    expect(screen.getAllByText((_content, el) => (el?.className === "searchgroup" ? el.textContent.includes("Tab A") : false)).length).toBeGreaterThan(0);
    expect(screen.getAllByText((_content, el) => (el?.className === "searchhit" ? el.textContent.includes("hello world") : false)).length).toBeGreaterThan(0);
  });

  it("zero results shows none message", async () => {
    mocks.globalSearchForTab.mockResolvedValue({ total: 0, groups: {} });
    render(<SearchOverlay tabId="t1" onClose={vi.fn()} onJump={vi.fn()} />);
    fireEvent.change(screen.getByPlaceholderText("search.placeholder"), { target: { value: "zzz" } });
    fireEvent.click(screen.getByText("search.run"));
    await waitFor(() => expect(screen.getByText("search.none")).toBeTruthy());
  });

  it("failure surfaces error", async () => {
    mocks.globalSearchForTab.mockRejectedValue(new Error("search down"));
    render(<SearchOverlay tabId="t1" onClose={vi.fn()} onJump={vi.fn()} />);
    fireEvent.change(screen.getByPlaceholderText("search.placeholder"), { target: { value: "q" } });
    fireEvent.click(screen.getByText("search.run"));
    await waitFor(() => expect(screen.getByText(/search down/)).toBeTruthy());
  });

  it("jump closes overlay and calls onJump", async () => {
    const onJump = vi.fn();
    const onClose = vi.fn();
    mocks.globalSearchForTab.mockResolvedValue({ total: 1, groups: { "Tab B": [{ role: "user", snippet: "x" }] } });
    render(<SearchOverlay tabId="t1" onClose={onClose} onJump={onJump} />);
    fireEvent.change(screen.getByPlaceholderText("search.placeholder"), { target: { value: "x" } });
    fireEvent.click(screen.getByText("search.run"));
    await waitFor(() => expect(screen.getByText(/Tab B \(1\)/)).toBeTruthy());
    fireEvent.click(screen.getByText(/Tab B \(1\)/));
    expect(onJump).toHaveBeenCalledWith("Tab B");
    expect(onClose).toHaveBeenCalled();
  });
});