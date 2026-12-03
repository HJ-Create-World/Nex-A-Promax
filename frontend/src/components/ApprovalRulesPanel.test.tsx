import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor, cleanup } from "@testing-library/react";
import { ApprovalRulesPanel } from "./ApprovalRulesPanel";

const mocks = vi.hoisted(() => ({
  listApprovalRulesForTab: vi.fn(),
  saveApprovalRulesForTab: vi.fn(),
}));

vi.mock("../../wailsjs/go/main/App", () => ({
  ListApprovalRulesForTab: mocks.listApprovalRulesForTab,
  SaveApprovalRulesForTab: mocks.saveApprovalRulesForTab,
}));

vi.mock("../i18n", () => ({
  useI18n: () => ({ t: (k: string) => k, lang: "en", setLang: vi.fn() }),
}));

const rule = {
  name: "deny-rm", hookPoint: "tool.before", scope: { kind: "tool", id: "" },
  match: "shell", inputContains: "rm -rf", verdict: "deny", replacement: "",
  reason: "dangerous", disabled: false,
};

describe("ApprovalRulesPanel", () => {
  beforeEach(() => {
    cleanup();
    vi.clearAllMocks();
    mocks.listApprovalRulesForTab.mockResolvedValue([rule]);
  });

  it("renders rules table with scope kind", async () => {
    render(<ApprovalRulesPanel />);
    await waitFor(() => expect(screen.getByText("deny-rm")).toBeTruthy());
    expect(screen.getByText("shell")).toBeTruthy();
    expect(screen.getByText("rm -rf")).toBeTruthy();
    expect(screen.getAllByText("deny").length).toBeGreaterThan(0);
  });

  it("add rule validates empty name/match", async () => {
    render(<ApprovalRulesPanel />);
    await waitFor(() => expect(screen.getByText("appr.addRule")).toBeTruthy());
    fireEvent.click(screen.getByText("appr.addRule"));
    expect(screen.getByText("appr.needNameMatch")).toBeTruthy();
    expect(mocks.saveApprovalRulesForTab).not.toHaveBeenCalled();
  });

  it("add rule saves with scope object", async () => {
    mocks.saveApprovalRulesForTab.mockResolvedValue(undefined);
    mocks.listApprovalRulesForTab.mockResolvedValue([rule, { ...rule, name: "deny2", match: "fetch" }]);
    render(<ApprovalRulesPanel />);
    await waitFor(() => expect(screen.getByText("appr.addRule")).toBeTruthy());
    fireEvent.change(screen.getByPlaceholderText("appr.namePh"), { target: { value: "deny2" } });
    fireEvent.change(screen.getByPlaceholderText("appr.matchPh"), { target: { value: "fetch" } });
    fireEvent.click(screen.getByText("appr.addRule"));
    await waitFor(() => {
      const saved = mocks.saveApprovalRulesForTab.mock.calls[0][0] as Array<{ name: string; scope: { kind: string } }>;
      expect(saved[1].name).toBe("deny2");
      expect(saved[1].scope.kind).toBe("tool");
    });
  });

  it("toggle disable flips flag", async () => {
    mocks.saveApprovalRulesForTab.mockResolvedValue(undefined);
    render(<ApprovalRulesPanel />);
    await waitFor(() => expect(screen.getByText("appr.disable")).toBeTruthy());
    fireEvent.click(screen.getByText("appr.disable"));
    await waitFor(() => {
      const saved = mocks.saveApprovalRulesForTab.mock.calls[0][0] as Array<{ disabled: boolean }>;
      expect(saved[0].disabled).toBe(true);
    });
  });

  it("remove filters by name", async () => {
    mocks.saveApprovalRulesForTab.mockResolvedValue(undefined);
    render(<ApprovalRulesPanel />);
    await waitFor(() => expect(screen.getByText("appr.del")).toBeTruthy());
    fireEvent.click(screen.getByText("appr.del"));
    await waitFor(() => {
      const saved = mocks.saveApprovalRulesForTab.mock.calls[0][0] as unknown[];
      expect(saved.length).toBe(0);
    });
  });

  it("load failure surfaces message", async () => {
    mocks.listApprovalRulesForTab.mockRejectedValue(new Error("rules locked"));
    render(<ApprovalRulesPanel />);
    await waitFor(() => expect(screen.getByText(/rules locked/)).toBeTruthy());
  });
});