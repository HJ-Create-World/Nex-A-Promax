import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import { Markdown } from "./Markdown";

describe("Markdown", () => {
  it("renders fenced code blocks", () => {
    render(<Markdown text={"before\n```go\nfmt.Println(1)\n```\nafter"} />);
    expect(screen.getByText("fmt.Println(1)")).toBeTruthy();
    expect(screen.getByText("before")).toBeTruthy();
  });
  it("renders inline code, bold, italic", () => {
    render(<Markdown text={"run `go test` for **all** *pkgs*"} />);
    expect(screen.getByText("go test").tagName).toBe("CODE");
    expect(screen.getByText("all").tagName).toBe("STRONG");
    expect(screen.getByText("pkgs").tagName).toBe("EM");
  });
  it("renders lists and headings", () => {
    render(<Markdown text={"## Title\n- a\n- b"} />);
    expect(screen.getByText("Title").tagName).toBe("H2");
    expect(document.querySelectorAll("li").length).toBe(2);
  });
});
