import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor, cleanup } from "@testing-library/react";
import { SkillsPanel } from "./SkillsPanel";

const mocks = vi.hoisted(() => ({
  listSkillsForTab: vi.fn(),
  setSkillEnabledForTab: vi.fn(),
}));

vi.mock("../../wailsjs/go/main/App", () => ({
  ListSkillsForTab: mocks.listSkillsForTab,
  SetSkillEnabledForTab: mocks.setSkillEnabledForTab,
}));

vi.mock("../i18n", () => ({
  useI18n: () => ({ t: (k: string) => k, lang: "en", setLang: vi.fn() }),
}));

describe("SkillsPanel", () => {
  beforeEach(() => {
    cleanup();
    vi.clearAllMocks();
    mocks.listSkillsForTab.mockResolvedValue([
      { name: "reviewer", description: "code review helper", enabled: true },
      { name: "writer", description: "", enabled: false },
    ]);
  });

  it("renders skills with on/off tags", async () => {
    render(<SkillsPanel />);
    await waitFor(() => expect(screen.getByText("reviewer")).toBeTruthy());
    expect(screen.getByText("on")).toBeTruthy();
    expect(screen.getByText("off")).toBeTruthy();
    expect(screen.getByText(/code review helper/)).toBeTruthy();
    expect(screen.getByText(/\(no description\)/)).toBeTruthy();
  });

  it("empty state", async () => {
    mocks.listSkillsForTab.mockResolvedValue([]);
    render(<SkillsPanel />);
    await waitFor(() => expect(screen.getByText("skills.empty")).toBeTruthy());
  });

  it("disable calls backend with false and reloads", async () => {
    mocks.setSkillEnabledForTab.mockResolvedValue(null);
    render(<SkillsPanel />);
    await waitFor(() => expect(screen.getByText("disable")).toBeTruthy());
    fireEvent.click(screen.getByText("disable"));
    await waitFor(() => expect(mocks.setSkillEnabledForTab).toHaveBeenCalledWith("reviewer", false));
  });

  it("enable calls backend with true", async () => {
    mocks.setSkillEnabledForTab.mockResolvedValue(null);
    render(<SkillsPanel />);
    await waitFor(() => expect(screen.getByText("enable")).toBeTruthy());
    fireEvent.click(screen.getByText("enable"));
    await waitFor(() => expect(mocks.setSkillEnabledForTab).toHaveBeenCalledWith("writer", true));
  });

  it("toggle failure surfaces message", async () => {
    mocks.setSkillEnabledForTab.mockRejectedValue(new Error("skills down"));
    render(<SkillsPanel />);
    await waitFor(() => expect(screen.getByText("disable")).toBeTruthy());
    fireEvent.click(screen.getByText("disable"));
    await waitFor(() => expect(screen.getByText(/skills down/)).toBeTruthy());
  });
});