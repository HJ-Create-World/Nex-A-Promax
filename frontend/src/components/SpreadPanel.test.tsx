import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor, cleanup } from "@testing-library/react";
import { SpreadPanel } from "./SpreadPanel";

const mocks = vi.hoisted(() => ({
  spreadDiffForTab: vi.fn(),
  spreadXlsxReadForTab: vi.fn(),
  spreadXlsxWriteForTab: vi.fn(),
}));

vi.mock("../../wailsjs/go/main/App", () => ({
  SpreadDiffForTab: mocks.spreadDiffForTab,
  SpreadXlsxReadForTab: mocks.spreadXlsxReadForTab,
  SpreadXlsxWriteForTab: mocks.spreadXlsxWriteForTab,
}));

vi.mock("../i18n", () => ({
  useI18n: () => ({ t: (k: string) => k, lang: "en", setLang: vi.fn() }),
}));

vi.mock("./Icon", () => ({ Icon: () => <i data-testid="icon" /> }));

describe("SpreadPanel", () => {
  beforeEach(() => {
    cleanup();
    vi.clearAllMocks();
  });

  function fill(a: string, b: string) {
    fireEvent.change(screen.getByPlaceholderText("spread.oldPh"), { target: { value: a } });
    fireEvent.change(screen.getByPlaceholderText("spread.newPh"), { target: { value: b } });
  }

  it("diff validates both versions required", async () => {
    render(<SpreadPanel />);
    fireEvent.click(screen.getByText("spread.diff"));
    expect(screen.getByText("both versions are required")).toBeTruthy();
    expect(mocks.spreadDiffForTab).not.toHaveBeenCalled();
  });

  it("diff calls backend with keys and renders result", async () => {
    mocks.spreadDiffForTab.mockResolvedValue("## BOM Diff — +1 ~0 -0\n+ SKU-1");
    render(<SpreadPanel />);
    fireEvent.change(screen.getByPlaceholderText("spread.keysPh"), { target: { value: "SKU" } });
    fill("a,b\n1,2", "a,b\n1,3");
    fireEvent.click(screen.getByText("spread.diff"));
    await waitFor(() => expect(mocks.spreadDiffForTab).toHaveBeenCalledWith("a,b\n1,2", "a,b\n1,3", "SKU"));
    expect(screen.getByText(/SKU-1/)).toBeTruthy();
  });

  it("diff failure surfaces message", async () => {
    mocks.spreadDiffForTab.mockRejectedValue(new Error("csv bad"));
    render(<SpreadPanel />);
    fill("x", "y");
    fireEvent.click(screen.getByText("spread.diff"));
    await waitFor(() => expect(screen.getByText(/csv bad/)).toBeTruthy());
  });

  it("export validates empty input", async () => {
    render(<SpreadPanel />);
    fireEvent.click(screen.getByText(/old → xlsx/));
    expect(screen.getByText("nothing to export")).toBeTruthy();
    expect(mocks.spreadXlsxWriteForTab).not.toHaveBeenCalled();
  });

  it("export calls backend with side csv", async () => {
    render(<SpreadPanel />);
    fill("a\n1", "");
    fireEvent.click(screen.getByText(/old → xlsx/));
    await waitFor(() => expect(mocks.spreadXlsxWriteForTab).toHaveBeenCalledWith("a\n1", "old-export.xlsx"));
    expect(screen.getByText("written: old-export.xlsx")).toBeTruthy();
  });
});