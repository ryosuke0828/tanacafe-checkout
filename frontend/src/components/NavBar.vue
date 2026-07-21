<script setup>
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
const router = useRouter()

function logout() {
  auth.logout()
  router.push({ name: 'login' })
}
</script>

<template>
  <nav class="navbar">
    <RouterLink to="/" class="nav-item">スキャン</RouterLink>
    <RouterLink v-if="!auth.isGuest" to="/ranking" class="nav-item">ランキング</RouterLink>
    <RouterLink v-if="auth.isAdmin" to="/admin/products" class="nav-item">商品管理</RouterLink>
    <RouterLink v-if="auth.isAdmin" to="/admin/users" class="nav-item">ユーザ管理</RouterLink>
    <RouterLink v-if="auth.isAdmin" to="/admin/settings" class="nav-item">設定</RouterLink>
    <button class="nav-item logout" @click="logout">ログアウト</button>
  </nav>
</template>

<style scoped>
.navbar {
  display: flex;
  overflow-x: auto;
  gap: 0.25rem;
  background: #1e293b;
  padding: 0.5rem;
  position: sticky;
  top: 0;
  z-index: 10;
}
.nav-item {
  flex: none;
  color: #f1f5f9;
  text-decoration: none;
  padding: 0.5rem 0.75rem;
  border-radius: 0.5rem;
  font-size: 0.85rem;
  white-space: nowrap;
  background: transparent;
  border: none;
  cursor: pointer;
}
.nav-item.router-link-exact-active {
  background: #334155;
  font-weight: bold;
}
.logout {
  margin-left: auto;
  color: #fca5a5;
}
</style>
