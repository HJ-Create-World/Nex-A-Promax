import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor, cleanup } from "@testing-library/react";
import { DailyPanel } from "./DailyPanel";

const mocks = vi.hoisted(() => ({
  dailyReportsForTab: vi.fn(),
  dailyReportForTab: vi.fn(),
  listDailySourcesForTab: vi.fn(),
  addDailySourceForTab: vi.fn(),
  removeDailySourceForTab: vi.fn(),
  dailyGenerateForTab: vi.fn(),
  exportReportForTab: vi.fn(),
  dailyTemplateGetForTab: vi.fn(),
  dailyTemplateSaveForTab: vi.fn(),
}));

vi.mock("../../wailsjs/go/main/App", () => ({
  DailyReportsForTab: mocks.dailyReportsForTab,
  DailyReportForTab: mocks.dailyReportForTab,
  ListDailySourcesForTab: mocks.listDailySourcesForTab,
  AddDailySourceForTab: mocks.addDailySourceForTab,
  RemoveDailySourceForTab: mocks.removeDailySourceForTab,
  DailyGenerateForTab: mocks.dailyGenerateForTab,
  ExportReportForTab: mocks.exportReportForTab,
  DailyTemplateGetForTab: mocks.dailyTemplateGetForTab,
  DailyTemplateSaveForTab: mocks.dailyTemplateSaveForTab,
}));

vi.mock("../i18n", () => ({
  useI18n: () => ({ t: (k: string) => k, lang: "en", setLang: vi.fn() }),
}));

const reports = [
  { day: "2026-12-02", itemCount: 7, sources: "github-trending", content: "# report body" },
  { day: "2026-12-01", itemCount: 3, sources: "rss", content: "# old body" },
];

describe("DailyPanel", () => {
  beforeEach(() => {
    cleanup();
    vi.clearAllMocks();
    mocks.dailyReportsForTab.mockResolvedValue(reports);
    mocks.listDailySourcesForTab.mockResolvedValue([{ name: "hacker", url: "https://r.example/rss" }]);
    mocks.dailyTemplateGetForTab.mockResolvedValue({ header: "# day" });
  });

  it("renders reports list and sources", async () => {
    render(<DailyPanel />);
    await waitFor(() => expect(screen.getByText("2026-12-02")).toBeTruthy());
    expect(screen.getByText("7 items")).toBeTruthy();
    expect(screen.getByText("hacker")).toBeTruthy();
    expect(screen.getByText(/# day/)).toBeTruthy(); // template loaded into textarea
  });

  it("view loads report content", async () => {
    mocks.dailyReportForTab.mockResolvedValue(reports[0]);
    render(<DailyPanel />);
    await waitFor(() => expect(screen.getByText("2026-12-02")).toBeTruthy());
    fireEvent.click(screen.getAllByText("daily.view")[0]);
    await waitFor(() => expect(screen.getByText("# report body")).toBeTruthy());
    expect(mocks.dailyReportForTab).toHaveBeenCalledWith("2026-12-02");
  });

  it("generate calls backend and reloads", async () => {
    mocks.dailyGenerateForTab.mockResolvedValue(null);
    render(<DailyPanel />);
    await waitFor(() => expect(screen.getByText("daily.generate")).toBeTruthy());
    fireEvent.click(screen.getByText("daily.generate"));
    await waitFor(() => expect(mocks.dailyGenerateForTab).toHaveBeenCalled());
    expect(screen.getByText("daily.generated")).toBeTruthy();
  });

  it("add source validates empty input", async () => {
    render(<DailyPanel />);
    await waitFor(() => expect(screen.getByText("daily.add")).toBeTruthy());
    fireEvent.click(screen.getByText("daily.add"));
    expect(screen.getByText("daily.needNameUrl")).toBeTruthy();
    expect(mocks.addDailySourceForTab).not.toHaveBeenCalled();
  });

  it("add + remove source round trip", async () => {
    mocks.addDailySourceForTab.mockResolvedValue(null);
    mocks.removeDailySourceForTab.mockResolvedValue(null);
    render(<DailyPanel />);
    await waitFor(() => expect(screen.getByText("daily.add")).toBeTruthy());
    fireEvent.change(screen.getByPlaceholderText("daily.namePh"), { target: { value: "news" } });
    fireEvent.change(screen.getByPlaceholderText("daily.urlPh"), { target: { value: "https://x/rss" } });
    fireEvent.click(screen.getByText("daily.add"));
    await waitFor(() => expect(mocks.addDailySourceForTab).toHaveBeenCalledWith("news", "https://x/rss"));
    fireEvent.click(screen.getAllByText("daily.remove")[0]);
    await waitFor(() => expect(mocks.removeDailySourceForTab).toHaveBeenCalledWith("hacker"));
  });

  it("bad template JSON surfaces error", async () => {
    render(<DailyPanel />);
    await waitFor(() => expect(screen.getByText("daily.tplSave")).toBeTruthy());
    const ta = screen.getByPlaceholderText(/header/);
    fireEvent.change(ta, { target: { value: "{not json" } });
    fireEvent.click(screen.getByText("daily.tplSave"));
    expect(screen.getByText(/daily.tplBadJson/)).toBeTruthy();
  });
});