<script setup>
import { ref, onMounted } from 'vue'
import client from '../api/client'

const payPayLink = ref('')
const error = ref('')
const success = ref('')
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const { data } = await client.get('/settings/paypay-link')
    payPayLink.value = data.paypay_link || ''
  } catch (e) {
    error.value = '設定の取得に失敗しました'
  } finally {
    loading.value = false
  }
}

async function save() {
  error.value = ''
  success.value = ''
  try {
    await client.put('/settings/paypay-link', { paypay_link: payPayLink.value })
    success.value = '保存しました'
  } catch (e) {
    error.value = e.response?.data?.error || '保存に失敗しました'
  }
}

onMounted(load)
</script>

<template>
  <div>
    <h2>設定</h2>
    <form class="card" @submit.prevent="save">
      <h3>PayPay送金先リンク</h3>
      <p class="muted">
        ボスのPayPay個人間送金用リンクを設定してください。決済時に金額（amountパラメータ）が付与されます。
      </p>
      <div class="field">
        <label>送金先URL</label>
        <input v-model="payPayLink" type="url" placeholder="https://pay.paypay.ne.jp/xxxxxxxx" required />
      </div>
      <p v-if="error" class="error-text">{{ error }}</p>
      <p v-if="success" style="color: var(--success)">{{ success }}</p>
      <button class="btn" type="submit" :disabled="loading">保存する</button>
    </form>
  </div>
</template>
