<script setup>
import { ref, onMounted, reactive } from 'vue'
import client from '../api/client'

const users = ref([])
const error = ref('')
const loading = ref(false)
const editingId = ref(null)

const form = reactive({ email: '', password: '', display_name: '', is_admin: false })

function resetForm() {
  form.email = ''
  form.password = ''
  form.display_name = ''
  form.is_admin = false
  editingId.value = null
}

async function load() {
  loading.value = true
  try {
    const { data } = await client.get('/users')
    users.value = data || []
  } catch (e) {
    error.value = 'ユーザ一覧の取得に失敗しました'
  } finally {
    loading.value = false
  }
}

function startEdit(user) {
  editingId.value = user.id
  form.email = user.email
  form.password = ''
  form.display_name = user.display_name
  form.is_admin = user.is_admin
}

async function submit() {
  error.value = ''
  try {
    if (editingId.value) {
      await client.put(`/users/${editingId.value}`, form)
    } else {
      await client.post('/users', form)
    }
    resetForm()
    await load()
  } catch (e) {
    error.value = e.response?.data?.error || '保存に失敗しました'
  }
}

async function remove(id) {
  if (!confirm('このユーザを削除しますか？')) return
  try {
    await client.delete(`/users/${id}`)
    await load()
  } catch (e) {
    error.value = '削除に失敗しました'
  }
}

onMounted(load)
</script>

<template>
  <div>
    <h2>ユーザ管理</h2>

    <form class="card" @submit.prevent="submit">
      <h3>{{ editingId ? 'ユーザを編集' : 'メンバを追加' }}</h3>
      <div class="field">
        <label>メールアドレス</label>
        <input v-model="form.email" type="email" required />
      </div>
      <div class="field">
        <label>パスワード{{ editingId ? '（変更する場合のみ入力）' : '' }}</label>
        <input v-model="form.password" type="password" :required="!editingId" minlength="8" />
      </div>
      <div class="field">
        <label>表示名</label>
        <input v-model="form.display_name" type="text" required />
      </div>
      <div class="field" style="flex-direction: row; align-items: center; gap: 0.5rem">
        <input id="is_admin" v-model="form.is_admin" type="checkbox" style="width: auto" />
        <label for="is_admin" style="margin: 0">管理者権限を付与する</label>
      </div>
      <p v-if="error" class="error-text">{{ error }}</p>
      <button class="btn" type="submit">{{ editingId ? '更新する' : '追加する' }}</button>
      <button v-if="editingId" class="btn btn-secondary" type="button" style="margin-top: 0.5rem" @click="resetForm">
        キャンセル
      </button>
    </form>

    <p v-if="loading" class="muted">読み込み中...</p>

    <div class="card" v-for="user in users" :key="user.id">
      <p style="font-weight: bold">{{ user.display_name }} <span v-if="user.is_admin">（管理者）</span></p>
      <p class="muted">{{ user.email }}</p>
      <div style="display: flex; gap: 0.5rem; margin-top: 0.5rem">
        <button class="btn btn-secondary" @click="startEdit(user)">編集</button>
        <button class="btn btn-danger" @click="remove(user.id)">削除</button>
      </div>
    </div>
  </div>
</template>
