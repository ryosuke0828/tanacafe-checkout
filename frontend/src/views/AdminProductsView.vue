<script setup>
import { ref, onMounted, reactive } from 'vue'
import client from '../api/client'

const products = ref([])
const error = ref('')
const loading = ref(false)
const editingId = ref(null)

const form = reactive({ barcode: '', name: '', price: null })

function resetForm() {
  form.barcode = ''
  form.name = ''
  form.price = null
  editingId.value = null
}

async function load() {
  loading.value = true
  try {
    const { data } = await client.get('/products')
    products.value = data || []
  } catch (e) {
    error.value = '商品一覧の取得に失敗しました'
  } finally {
    loading.value = false
  }
}

function startEdit(product) {
  editingId.value = product.id
  form.barcode = product.barcode
  form.name = product.name
  form.price = product.price
}

async function submit() {
  error.value = ''
  try {
    if (editingId.value) {
      await client.put(`/products/${editingId.value}`, form)
    } else {
      await client.post('/products', form)
    }
    resetForm()
    await load()
  } catch (e) {
    error.value = e.response?.data?.error || '保存に失敗しました'
  }
}

async function remove(id) {
  if (!confirm('この商品を削除しますか？')) return
  try {
    await client.delete(`/products/${id}`)
    await load()
  } catch (e) {
    error.value = '削除に失敗しました'
  }
}

onMounted(load)
</script>

<template>
  <div>
    <h2>商品管理</h2>

    <form class="card" @submit.prevent="submit">
      <h3>{{ editingId ? '商品を編集' : '商品を追加' }}</h3>
      <div class="field">
        <label>バーコード</label>
        <input v-model="form.barcode" type="text" required />
      </div>
      <div class="field">
        <label>商品名</label>
        <input v-model="form.name" type="text" required />
      </div>
      <div class="field">
        <label>価格（円）</label>
        <input v-model.number="form.price" type="number" min="0" required />
      </div>
      <p v-if="error" class="error-text">{{ error }}</p>
      <button class="btn" type="submit">{{ editingId ? '更新する' : '追加する' }}</button>
      <button v-if="editingId" class="btn btn-secondary" type="button" style="margin-top: 0.5rem" @click="resetForm">
        キャンセル
      </button>
    </form>

    <p v-if="loading" class="muted">読み込み中...</p>

    <div class="card" v-for="product in products" :key="product.id">
      <p style="font-weight: bold">{{ product.name }}</p>
      <p class="muted">バーコード: {{ product.barcode }}</p>
      <p>¥{{ product.price.toLocaleString() }}</p>
      <div style="display: flex; gap: 0.5rem; margin-top: 0.5rem">
        <button class="btn btn-secondary" @click="startEdit(product)">編集</button>
        <button class="btn btn-danger" @click="remove(product.id)">削除</button>
      </div>
    </div>
  </div>
</template>
