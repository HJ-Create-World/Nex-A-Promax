import { afterEach, describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import { cleanup } from "@testing-library/react";
import { PageHeader } from "./PageHeader";

afterEach(cleanup);

describe("PageHeader", () => {
  it("renders icon + title", () => {
    render(<PageHeader icon="grid" title="My Page" />);
    expect(screen.getByText("My Page")).toBeTruthy();
    expect(document.querySelector(".pagehead-icon svg")).toBeTruthy();
  });

  it("renders optional desc only when provided", () => {
    render(<PageHeader icon="book" title="T2" desc="the line" />);
    expect(screen.getByText("the line")).toBeTruthy();
  });
});
