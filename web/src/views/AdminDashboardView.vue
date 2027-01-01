<script setup>
import { onMounted, ref } from 'vue'
import { api, loadUser } from '../client.js'
import AdminNav from '../components/AdminNav.vue'
import AppIcon from '../components/AppIcon.vue'

const stats = ref(null)
const users = ref([])
const loading = ref(false)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [totals, list] = await Promise.all([api.adminStats(), api.adminUsers({ page: 1, limit: 5 }), loadUser()])
    stats.value = totals
    users.value = list.users ?? []
  } catch (err) {
    error.value = err.message
  } finally {
    loading.value = false
  }
}

const isAdmin = (user) => user.role?.toUpperCase() === 'ADMIN'

onMounted(load)
</script>

<template>
  <div class="admin-page">
    <AdminNav />

    <div class="admin-wrap admin-content">
      <header class="admin-title">
        <h1 class="page-title">Admin Dashboard</h1>
        <p class="muted">Selamat datang di panel admin Catat</p>
      </header>

      <div v-if="error" class="card center-card" role="alert">
        <p class="field-error">{{ error }}</p>
        <button type="button" class="btn btn-secondary" @click="load">Coba Lagi</button>
      </div>

      <div class="admin-grid">
        <div class="card stat">
          <span class="badge-icon soft large is-income"><AppIcon name="users" :size="24" /></span>
          <div>
            <p class="muted small">Total Pengguna</p>
            <p class="stat-value">{{ stats?.total_users ?? '…' }}</p>
          </div>
        </div>
        <div class="card wide">
          <h2 class="section-title">Aksi Cepat</h2>
          <RouterLink to="/admin/users" class="btn btn-primary inline">
            <AppIcon name="users" />Kelola Pengguna
          </RouterLink>
        </div>
      </div>

      <section class="card" aria-labelledby="newest-title">
        <div class="card-head">
          <h2 id="newest-title" class="large-title">Pengguna Terbaru</h2>
          <RouterLink to="/admin/users" class="link">Lihat Semua</RouterLink>
        </div>
        <div v-if="loading" class="center-card" role="status">
          <span class="spinner" /><span class="visually-hidden">Memuat data...</span>
        </div>
        <p v-else-if="!users.length" class="muted center-card">Belum ada pengguna</p>
        <ul v-else class="stack">
          <li v-for="user in users" :key="user.id" class="list-item static">
            <span class="avatar initial" aria-hidden="true">{{ (user.name || user.email)?.[0]?.toUpperCase() }}</span>
            <span class="item-details">
              <span class="item-title">{{ user.name || '-' }}</span>
              <span class="item-sub muted">{{ user.email }}</span>
            </span>
            <span class="badge" :class="isAdmin(user) ? 'badge-income' : 'badge-neutral'">
              {{ isAdmin(user) ? 'Admin' : 'User' }}
            </span>
          </li>
        </ul>
      </section>
    </div>
  </div>
</template>
