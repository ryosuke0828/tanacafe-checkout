<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import client from '../api/client'
import { useCheckoutStore } from '../stores/checkout'

const router = useRouter()
const checkout = useCheckoutStore()

const error = ref('')
const loading = ref(false)
const done = ref(false)
const payPayUrl = ref('')

onMounted(() => {
  if (!checkout.pendingProduct) {
    router.replace({ name: 'scan' })
  }
})

function cancel() {
  checkout.clear()
  router.push({ name: 'scan' })
}

async function pay() {
  if (!checkout.pendingProduct) return
  loading.value = true
  error.value = ''
  try {
    const { data } = await client.post('/purchases', {
      product_id: checkout.pendingProduct.id,
    })
    done.value = true
    if (data.paypay_url) {
      payPayUrl.value = data.paypay_url
      window.location.href = data.paypay_url
    }
  } catch (e) {
    error.value = e.response?.data?.error || '決済処理に失敗しました'
  } finally {
    loading.value = false
  }
}

function scanNext() {
  checkout.clear()
  router.push({ name: 'scan' })
}
</script>

<template>
  <div v-if="checkout.pendingProduct">
    <h2>お会計確認</h2>
    <div class="card">
      <p class="muted">商品名</p>
      <p style="font-size: 1.3rem; font-weight: bold">{{ checkout.pendingProduct.name }}</p>
      <p class="muted" style="margin-top: 0.75rem">金額</p>
      <p style="font-size: 1.8rem; font-weight: bold">¥{{ checkout.pendingProduct.price.toLocaleString() }}</p>
    </div>

    <p v-if="error" class="error-text">{{ error }}</p>

    <template v-if="!done">
      <button class="btn" :disabled="loading" @click="pay">PayPayで送金する</button>
      <button class="btn btn-secondary" style="margin-top: 0.5rem" :disabled="loading" @click="cancel">
        キャンセル
      </button>
    </template>

    <template v-else>
      <p class="muted">
        購入を記録しました。PayPayの送金ページが開かない場合は下記のリンクをタップしてください。
      </p>
      <a v-if="payPayUrl" :href="payPayUrl" class="btn">PayPayを開く</a>
      <p v-else class="error-text">
        PayPay送金先が未設定です。管理者に設定を依頼してください。
      </p>
      <button class="btn btn-secondary" style="margin-top: 0.5rem" @click="scanNext">
        次の商品をスキャンする
      </button>
    </template>
  </div>
</template>
