import { defineStore } from 'pinia'

// スキャンした商品情報を一時的に保持し、確認画面に受け渡すためのストア（永続化しない）
export const useCheckoutStore = defineStore('checkout', {
  state: () => ({
    pendingProduct: null,
  }),
  actions: {
    setPendingProduct(product) {
      this.pendingProduct = product
    },
    clear() {
      this.pendingProduct = null
    },
  },
})
