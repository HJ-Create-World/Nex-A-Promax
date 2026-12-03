import { describe, expect, it } from "vitest";
import { extractCitations } from "./CitationChips";

describe("extractCitations", () => {
  it("extracts numbers in order and dedups", () => {
    expect(extractCitations(`根据【知识1】和【知识2】，再看【知识1】。`)).toEqual([1, 2]);
  });
  it("returns empty for plain text", () => {
    expect(extractCitations("no citations here")).toEqual([]);
  });
  it("handles multi-digit numbers", () => {
    expect(extractCitations("【知识12】only")).toEqual([12]);
  });
  it("does not match knowledge-like but different brackets", () => {
    expect(extractCitations("【知识x】【知识-3】")).toEqual([]);
  });
});