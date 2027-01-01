<script setup>
import { nextTick, ref } from 'vue'
import { useRouter } from 'vue-router'
import { state } from './client.js'
import AddTransactionSheet from './components/AddTransactionSheet.vue'
import BottomNav from './components/BottomNav.vue'
import { formatDateTime } from './lib/format.js'

const router = useRouter()
const main = ref(null)

// Fokus dipindah ke konten setelah berpindah halaman, kecuali saat pertama dibuka.
router.afterEach((to, from, failure) => {
  if (!failure && from.name) nextTick(() => main.value?.focus({ preventScroll: true }))
})
</script>

<template>
  <a class="skip-link" href="#konten" @click.prevent="main.focus()">Lewati ke konten</a>

  <main id="konten" ref="main" tabindex="-1">
    <RouterView v-slot="{ Component, route }">
      <p v-if="route.meta.nav && state.session?.demo" class="demo-banner">
        Akun demo. Data dihapus setelah {{ formatDateTime(state.session.expiresAt) }}.
      </p>
      <Transition name="fade" mode="out-in">
        <component :is="Component" :key="route.path" />
      </Transition>
    </RouterView>
  </main>

  <BottomNav v-if="$route.meta.nav" />
  <AddTransactionSheet v-if="state.adding && state.session" @close="state.adding = false" />
</template>
