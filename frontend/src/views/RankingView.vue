<script setup>
import { ref, onMounted } from 'vue'
import client from '../api/client'

const period = ref('monthly')
const entries = ref([])
const loading = ref(false)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    const { data } = await client.get(`/ranking/${period.value}`)
    entries.value = data || []
  } catch (e) {
    error.value = 'ランキングの取得に失敗しました'
  } finally {
    loading.value = false
  }
}

function switchPeriod(p) {
  period.value = p
  load()
}

onMounted(load)
</script>

<template>
  <div>
    <h2>利用金額ランキング</h2>
    <div class="tabs">
      <button class="tab" :class="{ active: period === 'monthly' }" @click="switchPeriod('monthly')">
        今月
      </button>
      <button class="tab" :class="{ active: period === 'total' }" @click="switchPeriod('total')">
        総合
      </button>
    </div>

    <p v-if="loading" class="muted">読み込み中...</p>
    <p v-if="error" class="error-text">{{ error }}</p>

    <div class="card" v-if="!loading && entries.length === 0">
      <p class="muted">まだ利用履歴がありません</p>
    </div>

    <table v-else-if="!loading">
      <thead>
        <tr>
          <th>順位</th>
          <th>名前</th>
          <th>利用回数</th>
          <th>合計金額</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="(entry, i) in entries" :key="entry.user_id">
          <td>{{ i + 1 }}</td>
          <td>{{ entry.display_name }}</td>
          <td>{{ entry.count }}</td>
          <td>¥{{ entry.total_amount.toLocaleString() }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
