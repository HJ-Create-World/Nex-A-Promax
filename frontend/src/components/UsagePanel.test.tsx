import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, waitFor, cleanup } from "@testing-library/react";
import { UsagePanel } from "./UsagePanel";

const mocks = vi.hoisted(() => ({
  usageSummaryForTab: vi.fn(),
}));

vi.mock("../../wailsjs/go/main/App", () => ({
  UsageSummaryForTab: mocks.usageSummaryForTab,
}));

vi.mock("../i18n", () => ({
  useI18n: () => ({ t: (k: string) => k, lang: "en", setLang: vi.fn() }),
}));

describe("UsagePanel", () => {
  beforeEach(() => {
    cleanup();
    vi.clearAllMocks();
  });

  it("totals across days and shows bars", async () => {
    mocks.usageSummaryForTab.mockResolvedValue([
      { day: "2026-12-01", model: "deepseek-chat", inputTokens: 100, outputTokens: 50, reasoningTokens: 0 },
      { day: "2026-12-02", model: "glm-4.7", inputTokens: 30, outputTokens: 20, reasoningTokens: 10 },
    ]);
    render(<UsagePanel />);
    await waitFor(() => expect(screen.getByText("input 130")).toBeTruthy());
    expect(screen.getByText("output 70")).toBeTruthy();
    expect(screen.getByText("reasoning 10")).toBeTruthy();
    expect(screen.getAllByRole("listitem").length).toBe(2);
    expect(mocks.usageSummaryForTab).toHaveBeenCalledTimes(1); // 30 天窗口
  });

  it("empty state", async () => {
    mocks.usageSummaryForTab.mockResolvedValue([]);
    render(<UsagePanel />);
    await waitFor(() => expect(screen.getByText("usage.empty")).toBeTruthy());
    expect(screen.getByText("input 0")).toBeTruthy();
  });

  it("load failure surfaces message", async () => {
    mocks.usageSummaryForTab.mockRejectedValue(new Error("db locked"));
    render(<UsagePanel />);
    await waitFor(() => expect(screen.getByText(/db locked/)).toBeTruthy());
  });
});