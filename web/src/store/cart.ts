import { defineStore } from "pinia";
import api from "../api/client";

export const useCart = defineStore("cart", {
  state: () => ({ items: [] as any[], total_cents: 0, currency: "GBP" }),
  actions: {
    async refresh() {
      const { data } = await api.get("/api/cart");
      this.items = data.items; this.total_cents = data.total_cents; this.currency = data.currency;
    },
    async add(productID: number, quantity=1) {
      await api.post("/api/cart/items", { productID, quantity }); await this.refresh();
    },
    async remove(productID: number) {
      await api.delete(`/api/cart/items/${productID}`); await this.refresh();
    }
  }
});
