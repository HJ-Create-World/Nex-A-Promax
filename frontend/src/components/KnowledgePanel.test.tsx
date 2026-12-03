import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor, cleanup } from "@testing-library/react";
import { KnowledgePanel } from "./KnowledgePanel";

const mocks = vi.hoisted(() => ({
  kbListDocsForTab: vi.fn(),
  kbAddDocForTab: vi.fn(),
  kbRemoveDocForTab: vi.fn(),
  kbSearchForTab: vi.fn(),
}));

vi.mock("../../wailsjs/go/main/App", () => ({
  KbListDocsForTab: mocks.kbListDocsForTab,
  KbAddDocForTab: mocks.kbAddDocForTab,
  KbRemoveDocForTab: mocks.kbRemoveDocForTab,
  KbSearchForTab: mocks.kbSearchForTab,
}));

vi.mock("../i18n", () => ({
  useI18n: () => ({ t: (k: string) => k, lang: "en", setLang: vi.fn() }),
}));

const doc = { name: "handbook", chunkCount: 3, dim: 256, updatedAt: "2026-12-02" };

describe("KnowledgePanel", () => {
  beforeEach(() => {
    cleanup();
    vi.clearAllMocks();
    mocks.kbListDocsForTab.mockResolvedValue([doc]);
  });

  it("renders docs with chunk tag", async () => {
    render(<KnowledgePanel />);
    await waitFor(() => expect(screen.getByText("handbook")).toBeTruthy());
    expect(screen.getByText("3kb.chunks")).toBeTruthy();
    expect(screen.getByText(/dim 256/)).toBeTruthy();
  });

  it("empty state", async () => {
    mocks.kbListDocsForTab.mockResolvedValue([]);
    render(<KnowledgePanel />);
    await waitFor(() => expect(screen.getByText("kb.empty")).toBeTruthy());
  });

  it("add validates empty input", async () => {
    render(<KnowledgePanel />);
    await waitFor(() => expect(screen.getByText("kb.add")).toBeTruthy());
    fireEvent.click(screen.getByText("kb.add"));
    expect(screen.getByText("kb.needNameContent")).toBeTruthy();
    expect(mocks.kbAddDocForTab).not.toHaveBeenCalled();
  });

  it("add doc trims name and reloads", async () => {
    mocks.kbAddDocForTab.mockResolvedValue(null);
    render(<KnowledgePanel />);
    await waitFor(() => expect(screen.getByPlaceholderText("kb.namePh")).toBeTruthy());
    fireEvent.change(screen.getByPlaceholderText("kb.namePh"), { target: { value: "  notes  " } });
    fireEvent.change(screen.getByPlaceholderText("kb.pastePh"), { target: { value: "body text" } });
    fireEvent.click(screen.getByText("kb.add"));
    await waitFor(() => expect(mocks.kbAddDocForTab).toHaveBeenCalledWith("notes", "body text"));
  });

  it("remove doc and reload", async () => {
    mocks.kbRemoveDocForTab.mockResolvedValue(null);
    render(<KnowledgePanel />);
    await waitFor(() => expect(screen.getByText("kb.delete")).toBeTruthy());
    fireEvent.click(screen.getByText("kb.delete"));
    await waitFor(() => expect(mocks.kbRemoveDocForTab).toHaveBeenCalledWith("handbook"));
  });

  it("search renders hit cards", async () => {
    mocks.kbSearchForTab.mockResolvedValue([{ docName: "handbook", seq: 2, score: 0.8123, text: "matched chunk body" }]);
    render(<KnowledgePanel />);
    await waitFor(() => expect(screen.getByPlaceholderText("kb.searchPh")).toBeTruthy());
    fireEvent.change(screen.getByPlaceholderText("kb.searchPh"), { target: { value: "chunk" } });
    fireEvent.click(screen.getByText("kb.search"));
    await waitFor(() => expect(screen.getByText("1 hits")).toBeTruthy());
    expect(screen.getByText("handbook#2")).toBeTruthy();
    expect(screen.getByText("0.812")).toBeTruthy();
    expect(screen.getByText(/matched chunk body/)).toBeTruthy();
    expect(mocks.kbSearchForTab).toHaveBeenCalledWith("chunk", 5);
  });

  it("search failure surfaces message", async () => {
    mocks.kbSearchForTab.mockRejectedValue(new Error("kb down"));
    render(<KnowledgePanel />);
    await waitFor(() => expect(screen.getByPlaceholderText("kb.searchPh")).toBeTruthy());
    fireEvent.change(screen.getByPlaceholderText("kb.searchPh"), { target: { value: "q" } });
    fireEvent.click(screen.getByText("kb.search"));
    await waitFor(() => expect(screen.getByText(/kb down/)).toBeTruthy());
  });
});