<script setup>
import { useRoute } from 'vue-router'
import { state } from '../client.js'
import AppIcon from './AppIcon.vue'

const route = useRoute()
const ITEMS = [
  { to: '/', label: 'Home', icon: 'home' },
  { to: '/dashboard', label: 'Dashboard', icon: 'chart' },
  { to: '/transaksi', label: 'Transaksi', icon: 'clipboardList' },
  { to: '/profil', label: 'Profil', icon: 'user' },
]
</script>

<template>
  <nav class="bottom-nav" aria-label="Utama">
    <div class="bottom-nav-inner">
      <RouterLink v-for="(item, index) in ITEMS" :key="item.to" :to="item.to" :class="['nav-item', `slot-${index}`]">
        <AppIcon :name="item.icon" :size="24" :stroke="route.path === item.to ? 2.5 : 1.5" />
        <span>{{ item.label }}</span>
      </RouterLink>
      <button type="button" class="nav-add" aria-label="Tambah transaksi" @click="state.adding = true">
        <AppIcon name="plus" :size="28" :stroke="2.5" />
      </button>
    </div>
  </nav>
</template>
