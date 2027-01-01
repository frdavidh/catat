<script setup>
import { nextTick, ref } from 'vue'
import { useRouter } from 'vue-router'
import { session, state } from './client.js'
import { formatDateTime } from './lib/format.js'

const router = useRouter()
const main = ref(null)

// Fokus dipindah ke konten setelah berpindah halaman, kecuali saat pertama dibuka.
router.afterEach((to, from, failure) => {
  if (!failure && from.name) nextTick(() => main.value?.focus())
})

function logout() {
  session.logout()
  state.notice = ''
  router.push({ name: 'login' })
}
</script>

<template>
  <a class="skip-link" href="#konten" @click.prevent="main.focus()">Lewati ke konten</a>

  <header v-if="state.session" class="app-header">
    <div class="container">
      <strong class="brand">Catat</strong>
      <nav aria-label="Utama">
        <RouterLink to="/">Dashboard</RouterLink>
        <RouterLink to="/transaksi">Transaksi</RouterLink>
        <RouterLink to="/kategori">Kategori</RouterLink>
      </nav>
      <button type="button" @click="logout">Keluar</button>
    </div>
  </header>

  <main id="konten" ref="main" class="container" tabindex="-1">
    <p v-if="state.session?.demo" class="banner">
      Akun demo. Data dihapus setelah {{ formatDateTime(state.session.expiresAt) }}.
    </p>
    <p v-if="state.notice" class="error" role="alert">{{ state.notice }}</p>
    <RouterView />
  </main>
</template>
