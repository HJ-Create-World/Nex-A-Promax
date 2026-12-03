import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor, cleanup } from "@testing-library/react";
import { MemoryPanel } from "./MemoryPanel";

const mocks = vi.hoisted(() => ({
  memoryExportForTab: vi.fn(),
  memoryImportForTab: vi.fn(),
  listMemoryForTab: vi.fn(),
  listMemoryRevisionsForTab: vi.fn(),
}));

vi.mock("../../wailsjs/go/main/App", () => ({
  MemoryExportForTab: mocks.memoryExportForTab,
  MemoryImportForTab: mocks.memoryImportForTab,
  ListMemoryForTab: mocks.listMemoryForTab,
  ListMemoryRevisionsForTab: mocks.listMemoryRevisionsForTab,
  AddMemoryForTab: vi.fn(),
  DeleteMemoryForTab: vi.fn(),
  ResolveMemoryRevisionForTab: vi.fn(),
}));

vi.mock("../i18n", () => ({
  useI18n: () => ({ t: (k: string) => ({ "mem.exported": "Exported {n} entries", "mem.imported": "Imported {n} entries" } as Record<string, string>)[k] ?? k, lang: "en", setLang: vi.fn() }),
}));

describe("MemoryPanel transfer", () => {
  beforeEach(() => {
    cleanup();
    vi.clearAllMocks();
    mocks.listMemoryForTab.mockResolvedValue([]);
    mocks.listMemoryRevisionsForTab.mockResolvedValue([]);
  });

  it("export shows count and path", async () => {
    mocks.memoryExportForTab.mockResolvedValue({ count: 3, path: "C:/data/memory-bundle.json" });
    render(<MemoryPanel />);
    fireEvent.click(screen.getByText("mem.export"));
    await waitFor(() => expect(screen.getByText(/Exported 3 entries/)).toBeTruthy());
    expect(screen.getByText(/3 entries/)).toBeTruthy();
    expect(screen.getByText(/memory-bundle.json/)).toBeTruthy();
  });

  it("import with path calls backend", async () => {
    mocks.memoryImportForTab.mockResolvedValue(2);
    render(<MemoryPanel />);
    const inp = screen.getByPlaceholderText("mem.importPathPh");
    fireEvent.change(inp, { target: { value: "C:/b/bundle.json" } });
    fireEvent.click(screen.getByText("mem.import"));
    await waitFor(() => expect(mocks.memoryImportForTab).toHaveBeenCalledWith("C:/b/bundle.json", true));
    expect(screen.getByText(/Imported 2/)).toBeTruthy();
  });

  it("export failure surfaces message", async () => {
    mocks.memoryExportForTab.mockRejectedValue(new Error("boom"));
    render(<MemoryPanel />);
    fireEvent.click(screen.getByText("mem.export"));
    await waitFor(() => expect(screen.getByText(/boom/)).toBeTruthy());
  });
});