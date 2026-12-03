import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor, cleanup } from "@testing-library/react";
import { AboutPanel } from "./AboutPanel";

const mocks = vi.hoisted(() => ({
  appVersionForTab: vi.fn(),
  checkUpdateForTab: vi.fn(),
  applyUpdateForTab: vi.fn(),
}));

vi.mock("../../wailsjs/go/main/App", () => ({
  AppVersionForTab: mocks.appVersionForTab,
  CheckUpdateForTab: mocks.checkUpdateForTab,
  ApplyUpdateForTab: mocks.applyUpdateForTab,
}));

vi.mock("../i18n", () => ({
  useI18n: () => ({ t: (k: string) => k, lang: "en", setLang: vi.fn() }),
}));

describe("AboutPanel", () => {
  beforeEach(() => {
    cleanup();
    vi.clearAllMocks();
    mocks.appVersionForTab.mockResolvedValue("0.1.0");
  });

  it("renders version badge", async () => {
    render(<AboutPanel />);
    await waitFor(() => expect(screen.getByText("— v0.1.0")).toBeTruthy());
  });

  it("latest version message when no manifest", async () => {
    mocks.checkUpdateForTab.mockResolvedValue(null);
    render(<AboutPanel />);
    fireEvent.click(screen.getByText("Check for updates"));
    expect(screen.getByText("Checking…")).toBeTruthy();
    await waitFor(() => expect(screen.getByText("You are on the latest version.")).toBeTruthy());
  });

  it("shows manifest and applies update with restart hint", async () => {
    mocks.checkUpdateForTab.mockResolvedValue({ version: "0.2.0", url: "http://x", sha256: "aa", notes: "release notes here" });
    mocks.applyUpdateForTab.mockResolvedValue(null);
    render(<AboutPanel />);
    fireEvent.click(screen.getByText("Check for updates"));
    await waitFor(() => expect(screen.getByText("0.2.0")).toBeTruthy());
    expect(screen.getByText(/release notes here/)).toBeTruthy();
    fireEvent.click(screen.getByText("about.download"));
    await waitFor(() => expect(mocks.applyUpdateForTab).toHaveBeenCalledWith({ version: "0.2.0", url: "http://x", sha256: "aa", notes: "release notes here" }));
    await waitFor(() => expect(screen.getByText(/Restart the app to use version 0.2.0/)).toBeTruthy());
  });

  it("check failure surfaces message", async () => {
    mocks.checkUpdateForTab.mockRejectedValue(new Error("network down"));
    render(<AboutPanel />);
    fireEvent.click(screen.getByText("Check for updates"));
    await waitFor(() => expect(screen.getByText(/network down/)).toBeTruthy());
  });
});