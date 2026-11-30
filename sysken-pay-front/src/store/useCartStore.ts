import { create } from "zustand";
import type { components } from "../types/api-schema";

export type Item = components["schemas"]["GetItemResponse"];

/** 同じ商品をカートに入れられる上限（読み取りの誤動作や押しすぎで、とんでもない数量・金額にならないように） */
export const MAX_QUANTITY = 99;

export type CartItem = {
  item: Item;
  quantity: number;
};

type CartStore = {
  cartItems: CartItem[];
  /** 数量を1つ増やす（なければ追加）。すでに MAX_QUANTITY のときは何もしない */
  addItem: (item: Item) => void;
  removeItem: (itemId: number) => void;
  /** 数量を1つ減らす。1個のときは行ごと消す（読み間違いを1回分だけ取り消すため） */
  decrementItem: (itemId: number) => void;
  clearCart: () => void;
};

export const useCartStore = create<CartStore>((set) => ({
  cartItems: [],
  addItem: (item) =>
    set((state) => {
      const existing = state.cartItems.find((c) => c.item.item_id === item.item_id);
      if (existing) {
        if (existing.quantity >= MAX_QUANTITY) return state;
        return {
          cartItems: state.cartItems.map((c) =>
            c.item.item_id === item.item_id ? { ...c, quantity: c.quantity + 1 } : c
          ),
        };
      }
      return { cartItems: [...state.cartItems, { item, quantity: 1 }] };
    }),
  removeItem: (itemId) =>
    set((state) => ({
      cartItems: state.cartItems.filter((c) => c.item.item_id !== itemId),
    })),
  decrementItem: (itemId) =>
    set((state) => ({
      cartItems: state.cartItems
        .map((c) => (c.item.item_id === itemId ? { ...c, quantity: c.quantity - 1 } : c))
        .filter((c) => c.quantity > 0),
    })),
  clearCart: () => set({ cartItems: [] }),
}));
