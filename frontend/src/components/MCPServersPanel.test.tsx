import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor, cleanup } from "@testing-library/react";
import { MCPServersPanel } from "./MCPServersPanel";

const mocks = vi.hoisted(() => ({
  listMCPServersForTab: vi.fn(),
  startMCPServerForTab: vi.fn(),
  stopMCPServerForTab: vi.fn(),
  removeMCPServerForTab: vi.fn(),
}));

vi.mock("../../wailsjs/go/main/App", () => ({
  ListMCPServersForTab: mocks.listMCPServersForTab,
  StartMCPServerForTab: mocks.startMCPServerForTab,
  StopMCPServerForTab: mocks.stopMCPServerForTab,
  RemoveMCPServerForTab: mocks.removeMCPServerForTab,
}));

vi.mock("../i18n", () => ({
  useI18n: () => ({ t: (k: string) => k, lang: "en", setLang: vi.fn() }),
}));

describe("MCPServersPanel", () => {
  beforeEach(() => {
    cleanup();
    vi.clearAllMocks();
    mocks.listMCPServersForTab.mockResolvedValue([{ name: "fs-server", tools: ["read", "write"] }]);
  });

  it("renders servers with tool count", async () => {
    render(<MCPServersPanel />);
    await waitFor(() => expect(screen.getByText("fs-server")).toBeTruthy());
    expect(screen.getByText(/2 tools/)).toBeTruthy();
  });

  it("empty state", async () => {
    mocks.listMCPServersForTab.mockResolvedValue([]);
    render(<MCPServersPanel />);
    await waitFor(() => expect(screen.getByText("mcp.empty")).toBeTruthy());
  });

  it("start validates name and command", async () => {
    render(<MCPServersPanel />);
    await waitFor(() => expect(screen.getByText("mcp.start")).toBeTruthy());
    fireEvent.click(screen.getByText("mcp.start"));
    expect(screen.getByText("name and command are required")).toBeTruthy();
    expect(mocks.startMCPServerForTab).not.toHaveBeenCalled();
  });

  it("start splits args and calls backend", async () => {
    mocks.startMCPServerForTab.mockResolvedValue(null);
    render(<MCPServersPanel />);
    await waitFor(() => expect(screen.getByPlaceholderText("mcp.namePh")).toBeTruthy());
    fireEvent.change(screen.getByPlaceholderText("mcp.namePh"), { target: { value: "git" } });
    fireEvent.change(screen.getByPlaceholderText("mcp.cmdPh"), { target: { value: "mcp-git" } });
    fireEvent.change(screen.getByPlaceholderText("mcp.argsPh"), { target: { value: "--verbose   serve" } });
    fireEvent.click(screen.getByText("mcp.start"));
    await waitFor(() => expect(mocks.startMCPServerForTab).toHaveBeenCalledWith(
      { name: "git", command: "mcp-git", args: ["--verbose", "serve"], env: {} }));
  });

  it("stop and remove call backend", async () => {
    mocks.stopMCPServerForTab.mockResolvedValue(null);
    mocks.removeMCPServerForTab.mockResolvedValue(null);
    render(<MCPServersPanel />);
    await waitFor(() => expect(screen.getByText("mcp.stop")).toBeTruthy());
    fireEvent.click(screen.getByText("mcp.stop"));
    await waitFor(() => expect(mocks.stopMCPServerForTab).toHaveBeenCalledWith("fs-server"));
    fireEvent.click(screen.getByText("mcp.remove"));
    await waitFor(() => expect(mocks.removeMCPServerForTab).toHaveBeenCalledWith("fs-server"));
  });

  it("load failure surfaces message", async () => {
    mocks.listMCPServersForTab.mockRejectedValue(new Error("mcp down"));
    render(<MCPServersPanel />);
    await waitFor(() => expect(screen.getByText(/mcp down/)).toBeTruthy());
  });
});