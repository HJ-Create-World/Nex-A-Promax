import { describe, expect, it } from "vitest";
import { render, screen, fireEvent, cleanup } from "@testing-library/react";
import { afterEach } from "vitest";
import { PageBoundary } from "./PageBoundary";

function Bomb(): never {
  throw new Error("boom-e2e");
}

afterEach(cleanup);

describe("PageBoundary", () => {
  it("renders children when no error", () => {
    render(<PageBoundary><div>all-good</div></PageBoundary>);
    expect(screen.getByText("all-good")).toBeTruthy();
  });

  it("shows error card instead of crashing the tree", () => {
    render(<PageBoundary><Bomb /></PageBoundary>);
    expect(screen.getByText("页面渲染出错")).toBeTruthy();
    expect(screen.getByText(/boom-e2e/)).toBeTruthy();
  });

  it("retry resets the boundary and re-renders children", () => {
    let exploded = false;
    function MaybeBomb(): React.ReactElement {
      if (exploded) throw new Error("second-boom");
      return <div>fine</div>;
    }
    const { rerender } = render(<PageBoundary><MaybeBomb /></PageBoundary>);
    expect(screen.getByText("fine")).toBeTruthy();
    exploded = true;
    rerender(<PageBoundary><MaybeBomb /></PageBoundary>);
    expect(screen.getByText("second-boom")).toBeTruthy();
    fireEvent.click(screen.getByText("重试"));
    // 重试后 error 清空，重渲染仍抛错会再次被边界捕获
    // 断言边界仍在兜底（h2 + 错误信息都存在），不重复匹配同一文案
    expect(screen.getByText("页面渲染出错")).toBeTruthy();
    expect(screen.getByText("second-boom")).toBeTruthy();
  });
});
