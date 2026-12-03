import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor, cleanup } from "@testing-library/react";
import { WorkspaceBar } from "./WorkspaceBar";

const mocks = vi.hoisted(() => ({
  getWorkDirForTab: vi.fn(),
  listRecentWorkspacesForTab: vi.fn(),
  listWorkspaceDirsForTab: vi.fn(),
  setWorkDirForTab: vi.fn(),
}));

vi.mock("../../wailsjs/go/main/App", () => ({
  GetWorkDirForTab: mocks.getWorkDirForTab,
  ListRecentWorkspacesForTab: mocks.listRecentWorkspacesForTab,
  ListWorkspaceDirsForTab: mocks.listWorkspaceDirsForTab,
  SetWorkDirForTab: mocks.setWorkDirForTab,
}));

vi.mock("../i18n", () => ({
  useI18n: () => ({ t: (k: string) => k, lang: "en", setLang: vi.fn() }),
}));

describe("WorkspaceBar", () => {
  beforeEach(() => {
    cleanup();
    vi.clearAllMocks();
    mocks.getWorkDirForTab.mockResolvedValue("D:/work/demo");
    mocks.listRecentWorkspacesForTab.mockResolvedValue(["D:/work/demo", "C:/old/proj"]);
    mocks.listWorkspaceDirsForTab.mockResolvedValue(["src/", "README.md"]);
  });

  it("shows short dir name and opens popover", async () => {
    render(<WorkspaceBar />);
    await waitFor(() => expect(screen.getByText("demo")).toBeTruthy());
    expect(screen.queryByText("src/")).toBeNull(); // 收起时不渲染树
    fireEvent.click(screen.getByText("demo"));
    expect(screen.getByText("src/")).toBeTruthy();
    expect(screen.getByText("README.md")).toBeTruthy();
  });

  it("no workspace fallback", async () => {
    mocks.getWorkDirForTab.mockResolvedValue("");
    render(<WorkspaceBar />);
    await waitFor(() => expect(screen.getByText("no workspace")).toBeTruthy());
  });

  it("switch via recent calls SetWorkDirForTab and reloads", async () => {
    mocks.setWorkDirForTab.mockResolvedValue(null);
    render(<WorkspaceBar />);
    await waitFor(() => expect(screen.getByText("demo")).toBeTruthy());
    fireEvent.click(screen.getByText("demo")); // open
    fireEvent.click(screen.getByText("C:/old/proj"));
    await waitFor(() => expect(mocks.setWorkDirForTab).toHaveBeenCalledWith("C:/old/proj"));
  });

  it("manual path input sets workspace", async () => {
    mocks.setWorkDirForTab.mockResolvedValue(null);
    render(<WorkspaceBar />);
    await waitFor(() => expect(screen.getByText("demo")).toBeTruthy());
    fireEvent.click(screen.getByText("demo"));
    fireEvent.change(screen.getByPlaceholderText("path…"), { target: { value: "E:/new" } });
    fireEvent.click(screen.getByText("Set"));
    await waitFor(() => expect(mocks.setWorkDirForTab).toHaveBeenCalledWith("E:/new"));
  });

  it("load failure surfaces message", async () => {
    mocks.getWorkDirForTab.mockRejectedValue(new Error("ws boom"));
    render(<WorkspaceBar />);
    fireEvent.click(screen.getByText("no workspace"));
    await waitFor(() => expect(screen.getByText(/ws boom/)).toBeTruthy());
  });
});