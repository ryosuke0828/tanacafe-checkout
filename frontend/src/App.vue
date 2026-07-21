<script setup>
import { useAuthStore } from './stores/auth'
import NavBar from './components/NavBar.vue'

const auth = useAuthStore()
</script>

<template>
  <div class="app-shell">
    <NavBar v-if="auth.isLoggedIn" />
    <main class="content">
      <RouterView />
    </main>
  </div>
</template>

<style scoped>
.app-shell {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}
.content {
  flex: 1;
  padding: 1rem;
  max-width: 480px;
  width: 100%;
  margin: 0 auto;
  box-sizing: border-box;
}
</style>
