import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor, cleanup } from "@testing-library/react";
import { ArchivePanel } from "./ArchivePanel";

const mocks = vi.hoisted(() => ({
  listFoldedSessionsForTab: vi.fn(),
  restoreTabForTab: vi.fn(),
}));

vi.mock("../../wailsjs/go/main/App", () => ({
  ListFoldedSessionsForTab: mocks.listFoldedSessionsForTab,
  RestoreTabForTab: mocks.restoreTabForTab,
}));

vi.mock("../i18n", () => ({
  useI18n: () => ({ t: (k: string) => k, lang: "en", setLang: vi.fn() }),
}));

const session = (over: Partial<Record<string, unknown>> = {}) => ({
  SessionID: "s1", Title: "old chat", UpdatedAt: "2026-12-03T10:00:00Z", ...over,
} as any);

describe("ArchivePanel", () => {
  beforeEach(() => {
    cleanup();
    vi.clearAllMocks();
  });

  it("loading then empty state", async () => {
    mocks.listFoldedSessionsForTab.mockResolvedValue([]);
    render(<ArchivePanel />);
    await waitFor(() => expect(screen.getByText("arch.empty")).toBeTruthy());
    expect(screen.getByText("arch.title")).toBeTruthy();
  });

  it("renders folded sessions with title fallback to id", async () => {
    mocks.listFoldedSessionsForTab.mockResolvedValue([session(), session({ SessionID: "s2", Title: "" })]);
    render(<ArchivePanel />);
    await waitFor(() => expect(screen.getByText("old chat")).toBeTruthy());
    expect(screen.getByText("s2")).toBeTruthy();
  });

  it("restore calls backend with id+title and shows message", async () => {
    mocks.listFoldedSessionsForTab.mockResolvedValue([session()]);
    mocks.restoreTabForTab.mockResolvedValue(null);
    render(<ArchivePanel />);
    await waitFor(() => expect(screen.getByText("arch.restore")).toBeTruthy());
    fireEvent.click(screen.getByText("arch.restore"));
    await waitFor(() => expect(mocks.restoreTabForTab).toHaveBeenCalledWith("s1", "old chat"));
    await waitFor(() => expect(screen.getByText(/restored: old chat/)).toBeTruthy());
  });

  it("restore failure surfaces error", async () => {
    mocks.listFoldedSessionsForTab.mockResolvedValue([session()]);
    mocks.restoreTabForTab.mockRejectedValue(new Error("restore boom"));
    render(<ArchivePanel />);
    await waitFor(() => expect(screen.getByText("arch.restore")).toBeTruthy());
    fireEvent.click(screen.getByText("arch.restore"));
    await waitFor(() => expect(screen.getByText(/restore boom/)).toBeTruthy());
  });

  it("load failure surfaces error", async () => {
    mocks.listFoldedSessionsForTab.mockRejectedValue(new Error("db gone"));
    render(<ArchivePanel />);
    await waitFor(() => expect(screen.getByText(/db gone/)).toBeTruthy());
  });
});