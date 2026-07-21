<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
const router = useRouter()

const email = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function handleLogin() {
  error.value = ''
  loading.value = true
  try {
    await auth.login(email.value, password.value)
    router.push({ name: 'scan' })
  } catch (e) {
    error.value = e.response?.data?.error || 'ログインに失敗しました'
  } finally {
    loading.value = false
  }
}

async function handleGuest() {
  error.value = ''
  loading.value = true
  try {
    await auth.loginAsGuest()
    router.push({ name: 'scan' })
  } catch (e) {
    error.value = 'ゲストログインに失敗しました'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="login-view">
    <h1>tanacafe-checkout</h1>
    <p class="muted">研究室スナック・ドリンクの決済アプリ</p>

    <form class="card" @submit.prevent="handleLogin">
      <h2>ログイン</h2>
      <div class="field">
        <label for="email">メールアドレス</label>
        <input id="email" v-model="email" type="email" required autocomplete="username" />
      </div>
      <div class="field">
        <label for="password">パスワード</label>
        <input id="password" v-model="password" type="password" required autocomplete="current-password" />
      </div>
      <p v-if="error" class="error-text">{{ error }}</p>
      <button class="btn" type="submit" :disabled="loading">ログイン</button>
    </form>

    <button class="btn btn-secondary" :disabled="loading" @click="handleGuest">
      ゲストとして利用する
    </button>
    <p class="muted" style="margin-top: 0.5rem">
      ※ゲスト利用時はランキングの対象外・閲覧不可となります
    </p>
  </div>
</template>

<style scoped>
.login-view {
  padding-top: 2rem;
}
</style>
