import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { ItemList } from "@/components/features/buy/ItemList";
import { MAX_QUANTITY, type CartItem } from "@/store/useCartStore";

const cola: CartItem = { item: { item_id: 1, item_name: "コーラ", price: 100, jan_code: "111" }, quantity: 2 };
const tea: CartItem = { item: { item_id: 2, item_name: "お茶", price: 150, jan_code: "222" }, quantity: 1 };

const setup = () => {
  const onDecrement = vi.fn();
  const onIncrement = vi.fn();
  render(<ItemList Items={[cola, tea]} onDecrement={onDecrement} onIncrement={onIncrement} />);
  return { onDecrement, onIncrement };
};

describe("ItemList（数量ステッパー）", () => {
  it("商品ごとに「− 数量 ＋」を出し、金額は数量ぶんになる", () => {
    setup();
    expect(screen.getAllByRole("button").map((b) => b.textContent)).toEqual(["−", "＋", "−", "＋"]);
    expect(screen.getByText("2")).toBeTruthy();
    expect(screen.getByText("200")).toBeTruthy();
  });

  it("1個のときの「−」は削除として読み上げる", () => {
    setup();
    expect(screen.getByRole("button", { name: "削除" })).toBeTruthy();
    expect(screen.getAllByRole("button", { name: "1個減らす" })).toHaveLength(1);
  });

  it("「−」は商品の ID で onDecrement、「＋」は商品で onIncrement を呼ぶ", () => {
    const { onDecrement, onIncrement } = setup();
    fireEvent.click(screen.getByRole("button", { name: "1個減らす" }));
    expect(onDecrement).toHaveBeenLastCalledWith(1);
    fireEvent.click(screen.getAllByRole("button", { name: "1個増やす" })[1]);
    expect(onIncrement).toHaveBeenLastCalledWith(tea.item);
    expect(onDecrement).toHaveBeenCalledTimes(1);
    expect(onIncrement).toHaveBeenCalledTimes(1);
  });

  it("数量が上限のときだけ「＋」を押せない", () => {
    const full: CartItem = { ...cola, quantity: MAX_QUANTITY };
    const onIncrement = vi.fn();
    render(<ItemList Items={[full, tea]} onDecrement={() => {}} onIncrement={onIncrement} />);
    const [fullPlus, teaPlus] = screen.getAllByRole("button", { name: "1個増やす" });
    expect((fullPlus as HTMLButtonElement).disabled).toBe(true);
    expect((teaPlus as HTMLButtonElement).disabled).toBe(false);
    fireEvent.click(fullPlus);
    expect(onIncrement).not.toHaveBeenCalled();
  });
});
