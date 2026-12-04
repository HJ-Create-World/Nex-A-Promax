import { describe, expect, it, afterEach, beforeEach } from "vitest";
import { render, screen, fireEvent, cleanup } from "@testing-library/react";
import { ThemePackSection } from "./ThemePackSection";
import { I18nProvider } from "../i18n";

afterEach(cleanup);

function el(): HTMLTextAreaElement {
  return screen.getByPlaceholderText(/theme pack JSON/i) as HTMLTextAreaElement;
}

describe("ThemePackSection", () => {
  beforeEach(() => { localStorage.clear(); });

  it("export fills the textarea with token JSON", () => {
    render(<I18nProvider><ThemePackSection /></I18nProvider>);
    fireEvent.click(screen.getByText("Export current"));
    const v = el().value;
    const parsed = JSON.parse(v);
    expect(parsed.name).toBe("custom");
    expect(Object.keys(parsed.vars)).toContain("--bg");
  });

  it("import bad JSON surfaces error", () => {
    render(<I18nProvider><ThemePackSection /></I18nProvider>);
    fireEvent.change(el(), { target: { value: "not-json" } });
    fireEvent.click(screen.getByText("Apply pasted"));
    expect(screen.getByText(/invalid theme pack/)).toBeTruthy();
  });

  it("import good pack applies and persists", () => {
    render(<I18nProvider><ThemePackSection /></I18nProvider>);
    fireEvent.change(el(), { target: { value: JSON.stringify({ name: "x", vars: { "--bg": "#123456" } }) } });
    fireEvent.click(screen.getByText("Apply pasted"));
    expect(screen.getByText(/theme pack applied/)).toBeTruthy();
    expect(JSON.parse(localStorage.getItem("nexa.themepack") || "{}").vars["--bg"]).toBe("#123456");
  });

  it("reset clears storage", () => {
    localStorage.setItem("nexa.themepack", "{}");
    render(<I18nProvider><ThemePackSection /></I18nProvider>);
    fireEvent.click(screen.getByText("Reset"));
    expect(localStorage.getItem("nexa.themepack")).toBeNull();
  });
});
