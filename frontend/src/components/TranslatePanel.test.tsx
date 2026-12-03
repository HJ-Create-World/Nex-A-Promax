import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor, cleanup } from "@testing-library/react";
import { TranslatePanel } from "./TranslatePanel";

const mocks = vi.hoisted(() => ({
  translateTextForTab: vi.fn(),
  parallelTranslateForTab: vi.fn(),
}));

vi.mock("../../wailsjs/go/main/App", () => ({
  TranslateTextForTab: mocks.translateTextForTab,
  ParallelTranslateForTab: mocks.parallelTranslateForTab,
}));

vi.mock("../i18n", () => ({
  useI18n: () => ({ t: (k: string, fb?: string) => fb || k, lang: "en", setLang: vi.fn() }),
}));

vi.mock("./Icon", () => ({ Icon: () => <i data-testid="icon" /> }));

describe("TranslatePanel", () => {
  beforeEach(() => {
    cleanup();
    vi.clearAllMocks();
  });

  it("validates empty text", () => {
    render(<TranslatePanel />);
    fireEvent.click(screen.getByText("tr.translate"));
    expect(screen.getByText("tr.needText")).toBeTruthy();
    expect(mocks.translateTextForTab).not.toHaveBeenCalled();
  });

  it("translate calls backend and shows result", async () => {
    mocks.translateTextForTab.mockResolvedValue("你好");
    render(<TranslatePanel />);
    fireEvent.change(screen.getByPlaceholderText("tr.textPh"), { target: { value: "hello" } });
    fireEvent.change(screen.getByPlaceholderText("tr.langPh"), { target: { value: "中文" } });
    fireEvent.click(screen.getByText("tr.translate"));
    await waitFor(() => expect(mocks.translateTextForTab).toHaveBeenCalledWith("hello", "中文"));
    expect(screen.getByText("你好")).toBeTruthy();
  });

  it("parallel splits provider ids and passes glossary", async () => {
    mocks.parallelTranslateForTab.mockResolvedValue("PAR");
    render(<TranslatePanel />);
    fireEvent.change(screen.getByPlaceholderText("tr.textPh"), { target: { value: "hi" } });
    fireEvent.change(screen.getByPlaceholderText("tr.provPh"), { target: { value: " a , b ,, " } });
    fireEvent.change(screen.getByPlaceholderText("tr.glossPh"), { target: { value: '{"nex":"恩克斯"}' } });
    fireEvent.click(screen.getByText("tr.parallel"));
    await waitFor(() => expect(mocks.parallelTranslateForTab).toHaveBeenCalledWith("hi", "中文", ["a", "b"], { nex: "恩克斯" }));
    expect(screen.getByText("PAR")).toBeTruthy();
  });

  it("bad glossary JSON surfaces error", async () => {
    render(<TranslatePanel />);
    fireEvent.change(screen.getByPlaceholderText("tr.textPh"), { target: { value: "hi" } });
    fireEvent.change(screen.getByPlaceholderText("tr.glossPh"), { target: { value: "{bad" } });
    fireEvent.click(screen.getByText("tr.parallel"));
    expect(screen.getByText("tr.badGlossary")).toBeTruthy();
    expect(mocks.parallelTranslateForTab).not.toHaveBeenCalled();
  });

  it("translate failure surfaces message", async () => {
    mocks.translateTextForTab.mockRejectedValue(new Error("provider down"));
    render(<TranslatePanel />);
    fireEvent.change(screen.getByPlaceholderText("tr.textPh"), { target: { value: "hi" } });
    fireEvent.click(screen.getByText("tr.translate"));
    await waitFor(() => expect(screen.getByText(/provider down/)).toBeTruthy());
  });
});