<script setup>
import { onMounted, onBeforeUnmount, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Html5Qrcode, Html5QrcodeSupportedFormats } from 'html5-qrcode'
import client from '../api/client'
import { useCheckoutStore } from '../stores/checkout'

const router = useRouter()
const checkout = useCheckoutStore()

const READER_ID = 'barcode-reader'
const manualBarcode = ref('')
const error = ref('')
const scanning = ref(false)
const cameraAvailable = ref(true)

let html5QrCode = null
let handling = false

async function lookupAndGo(barcode) {
  if (handling) return
  handling = true
  error.value = ''
  try {
    const { data } = await client.get(`/products/barcode/${encodeURIComponent(barcode)}`)
    checkout.setPendingProduct(data)
    await stopScanner()
    router.push({ name: 'checkout' })
  } catch (e) {
    error.value = e.response?.data?.error || '商品が見つかりませんでした'
    handling = false
  }
}

async function startScanner() {
  try {
    html5QrCode = new Html5Qrcode(READER_ID, {
      formatsToSupport: [
        Html5QrcodeSupportedFormats.EAN_13,
        Html5QrcodeSupportedFormats.EAN_8,
        Html5QrcodeSupportedFormats.UPC_A,
        Html5QrcodeSupportedFormats.UPC_E,
        Html5QrcodeSupportedFormats.CODE_128,
        Html5QrcodeSupportedFormats.CODE_39,
      ],
      verbose: false,
    })
    await html5QrCode.start(
      { facingMode: 'environment' },
      { fps: 10, qrbox: { width: 260, height: 160 } },
      (decodedText) => {
        lookupAndGo(decodedText)
      },
      () => {}
    )
    scanning.value = true
  } catch (e) {
    cameraAvailable.value = false
  }
}

async function stopScanner() {
  if (html5QrCode && scanning.value) {
    try {
      await html5QrCode.stop()
      html5QrCode.clear()
    } catch (e) {
      // すでに停止している場合は無視
    }
    scanning.value = false
  }
}

function handleManualSubmit() {
  if (manualBarcode.value.trim()) {
    lookupAndGo(manualBarcode.value.trim())
  }
}

onMounted(() => {
  startScanner()
})

onBeforeUnmount(() => {
  stopScanner()
})
</script>

<template>
  <div>
    <h2>バーコードをスキャン</h2>
    <div class="card">
      <div id="barcode-reader"></div>
      <p v-if="!cameraAvailable" class="error-text">
        カメラを利用できませんでした。下記フォームからバーコード番号を直接入力してください。
      </p>
    </div>

    <p v-if="error" class="error-text">{{ error }}</p>

    <form class="card" @submit.prevent="handleManualSubmit">
      <div class="field">
        <label for="manual-barcode">バーコード番号を直接入力</label>
        <input id="manual-barcode" v-model="manualBarcode" type="text" inputmode="numeric" placeholder="例: 4901234567894" />
      </div>
      <button class="btn btn-secondary" type="submit">検索</button>
    </form>
  </div>
</template>

<style scoped>
#barcode-reader {
  width: 100%;
}
</style>
