<script setup>
import { nextTick, onMounted, ref } from 'vue'
import { api, loadUser } from '../client.js'
import AdminNav from '../components/AdminNav.vue'
import AppIcon from '../components/AppIcon.vue'
import BaseDialog from '../components/BaseDialog.vue'
import { formatDate } from '../lib/format.js'
import { NAME_MAX } from '../lib/limits.js'

const LIMIT = 20

const users = ref([])
const page = ref(1)
const total = ref(0)
const totalPages = ref(1)
const hasMore = ref(false)
const search = ref('')
const query = ref('')
const loading = ref(false)
const error = ref('')
const heading = ref(null)

// action: { kind: 'role' | 'delete', user }
const action = ref(null)
const role = ref('USER')
const saving = ref(false)
const saveError = ref('')

const isAdmin = (user) => user.role?.toUpperCase() === 'ADMIN'
const displayName = (user) => user.name || user.email

async function load(target = 1) {
  loading.value = true
  error.value = ''
  try {
    const result = await api.adminUsers({ page: target, limit: LIMIT, search: query.value })
    const batch = result.users ?? []
    users.value = target === 1 ? batch : [...users.value, ...batch]
    page.value = target
    total.value = result.total_count
    totalPages.value = result.total_pages || 1
    // total_count dari server tidak ikut tersaring, jadi lihat isi halamannya.
    hasMore.value = batch.length === LIMIT && (query.value !== '' || target < result.total_pages)
  } catch (err) {
    error.value = err.message
  } finally {
    loading.value = false
  }
}

function submitSearch() {
  query.value = search.value.trim()
  load(1)
}

function open(kind, user) {
  action.value = { kind, user }
  role.value = user.role?.toUpperCase()
  saveError.value = ''
}

const close = () => (action.value = null)

async function confirm() {
  const { kind, user } = action.value
  saving.value = true
  saveError.value = ''
  try {
    if (kind === 'role') await api.updateUserRole(user.id, role.value)
    else await api.deleteUser(user.id)
    close()
    await load(1)
    await nextTick()
    if (document.activeElement === document.body) heading.value?.focus()
  } catch (err) {
    saveError.value = err.message
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  load()
  loadUser().catch(() => {})
})
</script>

<template>
  <div class="admin-page">
    <AdminNav />

    <div class="admin-wrap admin-content">
      <header class="admin-title">
        <h1 ref="heading" class="page-title" tabindex="-1">Manajemen Pengguna</h1>
        <p class="muted">Kelola semua pengguna aplikasi</p>
      </header>

      <div class="admin-grid four">
        <div class="card">
          <p class="muted small">Total Pengguna</p>
          <p class="stat-value">{{ total }}</p>
        </div>
        <div class="card">
          <p class="muted small">Halaman</p>
          <p class="stat-value">{{ page }} / {{ totalPages }}</p>
        </div>
      </div>

      <form class="card search" role="search" @submit.prevent="submitSearch">
        <div class="affix">
          <span><AppIcon name="search" /></span>
          <input v-model="search" class="input" type="search" placeholder="Cari nama atau email..."
            aria-label="Cari nama atau email" :maxlength="NAME_MAX" />
        </div>
        <button type="submit" class="btn btn-primary">Cari</button>
      </form>

      <div v-if="error" class="card center-card" role="alert">
        <p class="field-error">{{ error }}</p>
        <button type="button" class="btn btn-secondary" @click="load(1)">Coba Lagi</button>
      </div>

      <div class="card table-card">
        <div v-if="loading && !users.length" class="center-card" role="status">
          <span class="spinner" />
          <p class="muted">Memuat data...</p>
        </div>
        <div v-else-if="!users.length" class="empty">
          <span class="empty-icon"><AppIcon name="users" :size="32" :stroke="1.5" /></span>
          <p class="body-text">Tidak ada pengguna ditemukan</p>
        </div>
        <div v-else class="table-scroll" tabindex="0" role="region" aria-label="Daftar pengguna">
          <table>
            <thead>
              <tr>
                <th scope="col">Pengguna</th>
                <th scope="col">Email</th>
                <th scope="col">Role</th>
                <th scope="col">Bergabung</th>
                <th scope="col" class="number">Aksi</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="user in users" :key="user.id">
                <td>
                  <span class="person">
                    <span class="avatar initial" aria-hidden="true">{{ displayName(user)?.[0]?.toUpperCase() }}</span>
                    <strong>{{ user.name || '-' }}</strong>
                  </span>
                </td>
                <td>{{ user.email }}</td>
                <td>
                  <span class="badge" :class="isAdmin(user) ? 'badge-income' : 'badge-neutral'">
                    {{ isAdmin(user) ? 'Admin' : 'User' }}
                  </span>
                </td>
                <td class="muted">{{ user.created_at ? formatDate(user.created_at) : '-' }}</td>
                <td>
                  <span class="row-actions">
                    <button type="button" class="icon-btn" title="Ubah Role" :aria-label="`Ubah role ${displayName(user)}`"
                      @click="open('role', user)">
                      <AppIcon name="pencil" />
                    </button>
                    <button type="button" class="icon-btn danger" title="Hapus" :aria-label="`Hapus ${displayName(user)}`"
                      @click="open('delete', user)">
                      <AppIcon name="trash" />
                    </button>
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-if="hasMore" class="table-more">
          <button type="button" class="btn btn-secondary block" :aria-disabled="loading"
            @click="loading || load(page + 1)">
            <span v-if="loading" class="spinner small" aria-label="Memuat" />
            <span v-else>Muat lebih banyak</span>
          </button>
        </div>
      </div>
    </div>

    <BaseDialog v-if="action" v-slot="{ titleId }" variant="modal"
      :title="action.kind === 'role' ? 'Ubah Role Pengguna' : 'Hapus Pengguna'" :busy="saving" @close="close">
      <template v-if="action.kind === 'role'">
        <h2 :id="titleId">Ubah Role Pengguna</h2>
        <label class="field">
          <span>{{ displayName(action.user) }}</span>
          <select v-model="role" class="input">
            <option value="USER">User</option>
            <option value="ADMIN">Admin</option>
          </select>
        </label>
      </template>
      <template v-else>
        <span class="callback-icon small-icon"><AppIcon name="warning" :size="32" /></span>
        <h2 :id="titleId" class="centered">Hapus Pengguna</h2>
        <p class="muted centered">
          Yakin ingin menghapus <strong>{{ displayName(action.user) }}</strong>?<br />Tindakan ini tidak dapat
          dibatalkan.
        </p>
      </template>

      <div v-if="saveError" class="error-box" role="alert">
        <p>{{ saveError }}</p>
      </div>

      <div class="actions">
        <button type="button" class="btn btn-secondary grow" :disabled="saving" @click="close">Batal</button>
        <button type="button" class="btn grow" :class="action.kind === 'role' ? 'btn-primary' : 'btn-danger'"
          :disabled="saving" @click="confirm">
          <span v-if="saving" class="spinner small" aria-label="Menyimpan" />
          <span v-else>{{ action.kind === 'role' ? 'Simpan' : 'Hapus' }}</span>
        </button>
      </div>
    </BaseDialog>
  </div>
</template>
