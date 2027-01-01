<script setup>
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { logout, state } from '../client.js'
import { savedTheme, saveTheme } from '../lib/theme.js'
import AppIcon from './AppIcon.vue'

const route = useRoute()
const router = useRouter()
const theme = ref(savedTheme())
const ITEMS = [
  { to: '/admin', label: 'Dashboard', icon: 'home' },
  { to: '/admin/users', label: 'Pengguna', icon: 'users' },
]
const initial = computed(() => state.user?.name?.[0]?.toUpperCase() || '?')

function toggleTheme() {
  theme.value = theme.value === 'dark' ? 'light' : 'dark'
  saveTheme(theme.value)
}

function leave() {
  logout()
  router.push({ name: 'login' })
}
</script>

<template>
  <header class="admin-nav">
    <div class="admin-wrap">
      <div class="admin-bar">
        <div class="admin-brand">
          <span class="brand-mark"><AppIcon name="shield" /></span>
          <span><strong>Catat</strong> <span class="brand-role">Admin</span></span>
        </div>
        <div class="admin-actions">
          <button type="button" class="icon-btn" :aria-label="theme === 'dark' ? 'Mode Terang' : 'Mode Gelap'"
            @click="toggleTheme">
            <AppIcon :name="theme === 'dark' ? 'sun' : 'moon'" />
          </button>
          <RouterLink to="/" class="btn btn-secondary small">
            <AppIcon name="back" :size="16" /><span class="admin-back">Ke Aplikasi</span>
          </RouterLink>
          <span class="avatar small" aria-hidden="true">{{ initial }}</span>
          <button type="button" class="icon-btn" aria-label="Keluar" @click="leave">
            <AppIcon name="logout" />
          </button>
        </div>
      </div>
      <nav class="admin-links" aria-label="Admin">
        <RouterLink v-for="item in ITEMS" :key="item.to" :to="item.to" :class="{ current: route.path === item.to }">
          <AppIcon :name="item.icon" />{{ item.label }}
        </RouterLink>
      </nav>
    </div>
  </header>
</template>
