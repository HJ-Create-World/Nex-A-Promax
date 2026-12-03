import { afterEach, describe, expect, it } from "vitest";
import { render } from "@testing-library/react";
import { cleanup } from "@testing-library/react";
import { Icon } from "./Icon";

afterEach(cleanup);

describe("Icon", () => {
  it("renders svg with default size 16", () => {
    const { container } = render(<Icon name="gear" />);
    const svg = container.querySelector("svg");
    expect(svg).toBeTruthy();
    expect(svg!.getAttribute("width")).toBe("16");
    expect(svg!.getAttribute("aria-hidden")).toBe("true");
  });

  it("applies custom size and class", () => {
    const { container } = render(<Icon name="warn" size={28} className="xcls" />);
    const svg = container.querySelector("svg")!;
    expect(svg.getAttribute("width")).toBe("28");
    expect(svg.getAttribute("class")).toContain("xcls");
  });

  it("renders empty svg for unknown name without crashing", () => {
    const { container } = render(<Icon name={"nope" as never} />);
    expect(container.querySelector("svg")).toBeTruthy();
  });
});
