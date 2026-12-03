import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor, cleanup } from "@testing-library/react";
import { Onboarding } from "./Onboarding";

const mocks = vi.hoisted(() => ({
  setProviderKeyForTab: vi.fn(),
  setDefaultProviderForTab: vi.fn(),
}));

vi.mock("../../wailsjs/go/main/App", () => ({
  SetProviderKeyForTab: mocks.setProviderKeyForTab,
  SetDefaultProviderForTab: mocks.setDefaultProviderForTab,
}));

vi.mock("../i18n", () => ({
  useI18n: () => ({ t: (k: string) => k, lang: "en", setLang: vi.fn() }),
}));

const providers = [
  { id: "deepseek", name: "DeepSeek", model: "deepseek-chat" },
  { id: "glm", name: "GLM", model: "glm-4" },
];

describe("Onboarding", () => {
  beforeEach(() => {
    cleanup();
    vi.clearAllMocks();
    localStorage.clear();
  });

  it("welcome step: skip finishes without backend calls", () => {
    const onDone = vi.fn();
    render(<Onboarding providers={providers as any} hasKey={{}} onDone={onDone} />);
    fireEvent.click(screen.getByText("ob.skip"));
    expect(localStorage.getItem("nexa.onboarded")).toBe("1");
    expect(onDone).toHaveBeenCalled();
    expect(mocks.setProviderKeyForTab).not.toHaveBeenCalled();
  });

  it("lets-go advances to provider pick and next to key step", () => {
    render(<Onboarding providers={providers as any} hasKey={{}} onDone={vi.fn()} />);
    fireEvent.click(screen.getByText("ob.letsGo"));
    expect(screen.getByText("ob.pickProvider")).toBeTruthy();
    fireEvent.click(screen.getByText("ob.next"));
    expect(screen.getByText("ob.apiKey")).toBeTruthy();
  });

  it("save key disabled until input, then sets key+default and finishes", async () => {
    const onDone = vi.fn();
    mocks.setProviderKeyForTab.mockResolvedValue(null);
    mocks.setDefaultProviderForTab.mockResolvedValue(null);
    render(<Onboarding providers={providers as any} hasKey={{}} onDone={onDone} />);
    fireEvent.click(screen.getByText("ob.letsGo"));
    fireEvent.click(screen.getByText("ob.next"));
    const btn = screen.getByText("ob.saveFinish") as HTMLButtonElement;
    expect(btn.disabled).toBe(true);
    fireEvent.change(screen.getByPlaceholderText("sk-..."), { target: { value: "sk-test" } });
    expect((screen.getByText("ob.saveFinish") as HTMLButtonElement).disabled).toBe(false);
    fireEvent.click(screen.getByText("ob.saveFinish"));
    await waitFor(() => expect(mocks.setProviderKeyForTab).toHaveBeenCalledWith("deepseek", "sk-test"));
    await waitFor(() => expect(mocks.setDefaultProviderForTab).toHaveBeenCalledWith("deepseek"));
    await waitFor(() => expect(onDone).toHaveBeenCalled());
    expect(localStorage.getItem("nexa.onboarded")).toBe("1");
  });

  it("save failure surfaces message and stays open", async () => {
    mocks.setProviderKeyForTab.mockRejectedValue(new Error("keyring locked"));
    render(<Onboarding providers={providers as any} hasKey={{}} onDone={vi.fn()} />);
    fireEvent.click(screen.getByText("ob.letsGo"));
    fireEvent.click(screen.getByText("ob.next"));
    fireEvent.change(screen.getByPlaceholderText("sk-..."), { target: { value: "sk-x" } });
    fireEvent.click(screen.getByText("ob.saveFinish"));
    await waitFor(() => expect(screen.getByText(/keyring locked/)).toBeTruthy());
    expect(screen.getByText("ob.apiKey")).toBeTruthy();
  });
});