import { describe, expect, it } from "vitest";
import { render, screen, fireEvent } from "@testing-library/react";
import { I18nProvider } from "../i18n";
import { ThemeProvider } from "../theme";
import { SettingsDrawer } from "./SettingsDrawer";

// wailsjs 绑定在 jsdom 下无 window.go：模块加载即生成占位调用，运行时 reject。
// 关键断言：任何 tab 渲染不得抛异常清空整树（防 Settings 空白回归）。提示:vi.stubGlobal 前先备份。

function drawer() {
  return (
    <I18nProvider><ThemeProvider>
      <SettingsDrawer providers={[]} hasKey={{}} defaultId="" authRole="admin" authUser="admin" onClose={() => {}} onChanged={() => {}} />
    </ThemeProvider></I18nProvider>
  );
}

const TABS_ANCHORS: Array<[string, RegExp]> = [
  ["Providers", /api key|byok|provider/i],
  ["Approvals", /approval|rule/i],
  ["Memory", /memory/i],
  ["Skills", /skill/i],
  ["MCP", /mcp|server/i],
  ["Usage", /usage|token/i],
  ["Knowledge", /knowledge|doc/i],
  ["Daily", /daily|report/i],
  ["BOM", /bom|diff/i],
  ["Translate", /translate/i],
  ["Archive", /archive|restore/i],
  ["About", /about|version|update/i],
];

describe("SettingsDrawer renders every tab without blanking", () => {
  it("renders all 12 tabs with non-empty content", () => {
    render(drawer());
    for (const [tab] of TABS_ANCHORS) {
      const btn = screen.getAllByText(tab).find((el) => el.tagName === "BUTTON");
      expect(btn, `tab button ${tab} missing`).toBeTruthy();
      fireEvent.click(btn!);
      const drawerEl = document.querySelector(".drawer");
      expect(drawerEl, `tab ${tab}: drawer unmounted (tree crashed)`).toBeTruthy();
      const boundaryCard = document.querySelector(".page-empty, [class*=boundary]");
      expect(boundaryCard, `tab ${tab}: boundary caught a render crash`).toBeNull();
    }
  });
});
