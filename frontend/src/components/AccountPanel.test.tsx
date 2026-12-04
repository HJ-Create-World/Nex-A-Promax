import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor, cleanup } from "@testing-library/react";
import { AccountPanel } from "./AccountPanel";

const mocks = vi.hoisted(() => ({
  accountListForTab: vi.fn(),
  accountSetDisabledForTab: vi.fn(),
  accountResetPasswordForTab: vi.fn(),
  accountDeleteForTab: vi.fn(),
  accountChangePasswordForTab: vi.fn(),
}));

vi.mock("../../wailsjs/go/main/App", () => ({
  AccountListForTab: mocks.accountListForTab,
  AccountSetDisabledForTab: mocks.accountSetDisabledForTab,
  AccountResetPasswordForTab: mocks.accountResetPasswordForTab,
  AccountDeleteForTab: mocks.accountDeleteForTab,
  AccountChangePasswordForTab: mocks.accountChangePasswordForTab,
}));

vi.mock("../i18n", () => ({
  useI18n: () => ({ t: (k: string) => k, lang: "en", setLang: vi.fn() }),
}));

const users = [
  { id: "u1", name: "admin", displayName: "Boss", role: "admin", disabled: false, createdAt: "2026-01-01", lastLoginAt: "2026-01-02" },
  { id: "u2", name: "bob", displayName: "", role: "member", disabled: true, createdAt: "2026-01-01", lastLoginAt: "" },
];

describe("AccountPanel", () => {
  beforeEach(() => {
    cleanup();
    vi.clearAllMocks();
    mocks.accountListForTab.mockResolvedValue(users);
    mocks.accountSetDisabledForTab.mockResolvedValue(undefined);
  });

  it("renders user table with role and status", async () => {
    render(<AccountPanel role="admin" selfName="admin" />);
    await waitFor(() => expect(screen.getByText("Boss")).toBeTruthy());
    expect(screen.getByText("bob")).toBeTruthy();
    expect(screen.getAllByText("admin").length).toBeGreaterThan(0);
    expect(screen.getByText("acct.disabled")).toBeTruthy();
  });

  it("admin sees ops buttons and can disable user", async () => {
    render(<AccountPanel role="admin" selfName="admin" />);
    await waitFor(() => expect(screen.getAllByText("acct.disable").length).toBeGreaterThan(0));
    fireEvent.click(screen.getAllByText("acct.disable")[0]);
    await waitFor(() => expect(mocks.accountSetDisabledForTab).toHaveBeenCalledWith("u1", true));
  });

  it("member view hides ops and shows adminOnly hint", async () => {
    render(<AccountPanel role="member" selfName="bob" />);
    await waitFor(() => expect(screen.getByText("Boss")).toBeTruthy());
    expect(screen.queryByText("acct.reset")).toBeNull();
    expect(screen.getByText("acct.adminOnly")).toBeTruthy();
  });

  it("reset flow opens inline form and calls API", async () => {
    mocks.accountResetPasswordForTab.mockResolvedValue(undefined);
    render(<AccountPanel role="admin" selfName="admin" />);
    await waitFor(() => expect(screen.getAllByText("acct.reset").length).toBeGreaterThan(0));
    fireEvent.click(screen.getAllByText("acct.reset")[0]);
    const input = document.querySelector(".acctreset input") as HTMLInputElement;
    fireEvent.change(input, { target: { value: "newpass123" } });
    fireEvent.click(screen.getAllByText("acct.apply")[0]);
    await waitFor(() => expect(mocks.accountResetPasswordForTab).toHaveBeenCalledWith("u1", "newpass123"));
  });

  it("cannot delete self (no delete button on own row)", async () => {
    render(<AccountPanel role="admin" selfName="admin" />);
    await waitFor(() => expect(screen.getAllByText("acct.delete").length).toBeGreaterThan(0));
    // 只有 bob 行有删除按钮（admin 是 self）
    expect(screen.getAllByText("acct.delete").length).toBe(1);
  });
});
