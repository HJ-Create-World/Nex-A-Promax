import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor, cleanup } from "@testing-library/react";
import { UpdatePanel, TelemetrySection } from "./UpdatePanel";

const mocks = vi.hoisted(() => ({
  checkUpdateForTab: vi.fn(),
  applyUpdateForTab: vi.fn(),
  telemetryStatusForTab: vi.fn(),
  telemetrySetEnabledForTab: vi.fn(),
  telemetryResetForTab: vi.fn(),
  telemetryExportForTab: vi.fn(),
  restartForTab: vi.fn(),
}));

vi.mock("../../wailsjs/go/main/App", () => ({
  CheckUpdateForTab: mocks.checkUpdateForTab,
  ApplyUpdateForTab: mocks.applyUpdateForTab,
  TelemetryStatusForTab: mocks.telemetryStatusForTab,
  TelemetrySetEnabledForTab: mocks.telemetrySetEnabledForTab,
  TelemetryResetForTab: mocks.telemetryResetForTab,
  TelemetryExportForTab: mocks.telemetryExportForTab,
  RestartForTab: mocks.restartForTab,
}));

vi.mock("../i18n", () => ({
  useI18n: () => ({ t: (k: string) => k, lang: "en", setLang: vi.fn() }),
}));

describe("UpdatePanel", () => {
  beforeEach(() => {
    cleanup();
    vi.clearAllMocks();
  });

  it("up to date message when manifest null", async () => {
    mocks.checkUpdateForTab.mockResolvedValue(null);
    render(<UpdatePanel />);
    fireEvent.click(screen.getByText("Check for updates"));
    await waitFor(() => expect(screen.getByText("You are up to date.")).toBeTruthy());
  });

  it("renders manifest and applies update", async () => {
    mocks.checkUpdateForTab.mockResolvedValue({ version: "0.2.0", url: "http://x/e.exe", sha256: "abc", notes: "fix stuff" });
    mocks.applyUpdateForTab.mockResolvedValue("ok");
    render(<UpdatePanel />);
    fireEvent.click(screen.getByText("Check for updates"));
    await waitFor(() => expect(screen.getByText("0.2.0")).toBeTruthy());
    expect(screen.getByText(/fix stuff/)).toBeTruthy();
    fireEvent.click(screen.getByText("Download & apply"));
    await waitFor(() => expect(mocks.applyUpdateForTab).toHaveBeenCalledWith({ version: "0.2.0", url: "http://x/e.exe", sha256: "abc", notes: "fix stuff" }));
    expect(screen.getByText(/Update applied: ok/)).toBeTruthy();
    fireEvent.click(screen.getByText("upd.restart"));
    expect(mocks.restartForTab).toHaveBeenCalledTimes(1);
  });

  it("check failure surfaces message", async () => {
    mocks.checkUpdateForTab.mockRejectedValue(new Error("ota down"));
    render(<UpdatePanel />);
    fireEvent.click(screen.getByText("Check for updates"));
    await waitFor(() => expect(screen.getByText(/ota down/)).toBeTruthy());
  });
});

describe("TelemetrySection", () => {
  beforeEach(() => {
    cleanup();
    vi.clearAllMocks();
  });

  it("renders null when status unavailable", () => {
    mocks.telemetryStatusForTab.mockRejectedValue(new Error("no tele"));
    const { container } = render(<TelemetrySection />);
    expect(container.textContent).toBe("");
  });

  it("renders counters and export csv", async () => {
    mocks.telemetryStatusForTab.mockResolvedValue({ enabled: true, total: 5, byName: { "tool.shell": 5 }, byDay: {} });
    mocks.telemetryExportForTab.mockResolvedValue(["C:/tmp/exp.csv", 5]);
    render(<TelemetrySection />);
    await waitFor(() => expect(screen.getByText(/Events: 5/)).toBeTruthy());
    expect(screen.getByText(/tool.shell: 5/)).toBeTruthy();
    fireEvent.click(screen.getByText("tele.exportCsv"));
    await waitFor(() => expect(screen.getByText(/exported: C:\/tmp\/exp.csv \(5 rows\)/)).toBeTruthy());
  });

  it("toggle flips enabled and reloads", async () => {
    mocks.telemetryStatusForTab.mockResolvedValue({ enabled: false, total: 0, byName: {}, byDay: {} });
    mocks.telemetrySetEnabledForTab.mockResolvedValue(null);
    render(<TelemetrySection />);
    await waitFor(() => expect(screen.getByRole("checkbox")).toBeTruthy());
    fireEvent.click(screen.getByRole("checkbox"));
    await waitFor(() => expect(mocks.telemetrySetEnabledForTab).toHaveBeenCalledWith(true));
  });
});