import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor, cleanup } from "@testing-library/react";
import { ProvidersPanel } from "./ProvidersPanel";

const mocks = vi.hoisted(() => ({
  setProviderKeyForTab: vi.fn(),
  setDefaultProviderForTab: vi.fn(),
  upsertProviderForTab: vi.fn(),
  deleteProviderForTab: vi.fn(),
  getWorkDirForTab: vi.fn(),
  listRecentWorkspacesForTab: vi.fn(),
}));

vi.mock("../../wailsjs/go/main/App", () => ({
  SetProviderKeyForTab: mocks.setProviderKeyForTab,
  SetDefaultProviderForTab: mocks.setDefaultProviderForTab,
  UpsertProviderForTab: mocks.upsertProviderForTab,
  DeleteProviderForTab: mocks.deleteProviderForTab,
  GetWorkDirForTab: mocks.getWorkDirForTab,
  ListRecentWorkspacesForTab: mocks.listRecentWorkspacesForTab,
  ListWorkspaceDirsForTab: vi.fn(),
  SetWorkDirForTab: vi.fn(),
}));

vi.mock("../i18n", () => ({
  useI18n: () => ({ t: (k: string) => k, lang: "en", setLang: vi.fn() }),
}));

const provs = [
  { id: "deepseek", name: "DeepSeek", wire: "openai-compat", baseUrl: "https://api.deepseek.com", model: "deepseek-chat" },
  { id: "my-glm", name: "My GLM", wire: "openai-compat", baseUrl: "https://open.bigmodel.cn", model: "glm-4.7" },
];

function renderPanel() {
  return render(<ProvidersPanel providers={provs} hasKey={{ deepseek: true }} defaultId="deepseek" onKeySaved={vi.fn()} />);
}

describe("ProvidersPanel", () => {
  beforeEach(() => {
    cleanup();
    vi.clearAllMocks();
    mocks.getWorkDirForTab.mockResolvedValue("C:/w");
    mocks.listRecentWorkspacesForTab.mockResolvedValue([]);
  });

  it("renders provider rows with tags", () => {
    renderPanel();
    expect(screen.getByText("DeepSeek")).toBeTruthy();
    expect(screen.getByText("My GLM")).toBeTruthy();
    expect(screen.getByText("prov.default")).toBeTruthy();
    expect(screen.getByText("prov.keySet")).toBeTruthy();
  });

  it("save key calls backend and clears draft", async () => {
    mocks.setProviderKeyForTab.mockResolvedValue(null);
    renderPanel();
    const inp = screen.getAllByPlaceholderText("prov.apiKey")[0];
    fireEvent.change(inp, { target: { value: "sk-test" } });
    fireEvent.click(screen.getAllByText("prov.save")[0]);
    await waitFor(() => expect(mocks.setProviderKeyForTab).toHaveBeenCalledWith("deepseek", "sk-test"));
    expect((inp as HTMLInputElement).value).toBe("");
  });

  it("save key failure surfaces message", async () => {
    mocks.setProviderKeyForTab.mockRejectedValue(new Error("key rejected"));
    renderPanel();
    fireEvent.change(screen.getAllByPlaceholderText("prov.apiKey")[0], { target: { value: "bad" } });
    fireEvent.click(screen.getAllByText("prov.save")[0]);
    await waitFor(() => expect(screen.getByText(/key rejected/)).toBeTruthy());
  });

  it("make default calls backend", async () => {
    renderPanel();
    fireEvent.click(screen.getAllByText("prov.setIdDefault")[1]);
    await waitFor(() => expect(mocks.setDefaultProviderForTab).toHaveBeenCalledWith("my-glm"));
  });

  it("custom provider shows delete and calls backend", async () => {
    mocks.deleteProviderForTab.mockResolvedValue(null);
    renderPanel();
    const del = screen.getAllByText("prov.delete");
    expect(del.length).toBe(1); // 预置 deepseek 不给删除钮
    fireEvent.click(del[0]);
    await waitFor(() => expect(mocks.deleteProviderForTab).toHaveBeenCalledWith("my-glm"));
  });

  it("add custom provider calls upsert with trimmed fields", async () => {
    mocks.upsertProviderForTab.mockResolvedValue(null);
    renderPanel();
    fireEvent.change(screen.getByPlaceholderText("prov.idPh"), { target: { value: "  custom-x  " } });
    fireEvent.change(screen.getByPlaceholderText("prov.namePh"), { target: { value: "X" } });
    fireEvent.change(screen.getByPlaceholderText("prov.baseUrlPh"), { target: { value: " https://x.dev " } });
    fireEvent.change(screen.getByPlaceholderText("prov.modelPh"), { target: { value: "m1" } });
    fireEvent.click(screen.getByText("prov.add"));
    await waitFor(() => expect(mocks.upsertProviderForTab).toHaveBeenCalledWith({
      id: "custom-x", name: "X", wire: "openai-compat", baseUrl: "https://x.dev", model: "m1",
    }));
  });
});