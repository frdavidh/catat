<script setup>
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { api, loadUser, logout, state } from '../client.js'
import AppIcon from '../components/AppIcon.vue'
import { formatMonthYear } from '../lib/format.js'
import { countAll } from '../lib/pagination.js'
import { savedTheme, saveTheme } from '../lib/theme.js'

const router = useRouter()
const counts = ref(null)
const quota = ref(null)
const number = new Intl.NumberFormat('id-ID')
const limits = computed(() =>
  quota.value
    ? [
        { label: 'Transaksi', ...quota.value.transactions },
        { label: 'Kategori', ...quota.value.categories },
      ]
    : [],
)
const error = ref('')
const theme = ref(savedTheme())
const confirming = ref(false)

const isAdmin = computed(() => state.user?.role?.toUpperCase() === 'ADMIN')
const initial = computed(() => (state.user?.name || 'U').charAt(0).toUpperCase())

async function load() {
  error.value = ''
  try {
    const [transactions, expense, income, usage] = await Promise.all([
      countAll(api.transactions),
      api.categories('EXPENSE'),
      api.categories('INCOME'),
      api.quota(),
      loadUser(),
    ])
    quota.value = usage
    counts.value = {
      transactions: transactions.more ? `${transactions.count}+` : transactions.count,
      categories: expense.length + income.length,
    }
  } catch (err) {
    error.value = err.message
  }
}

function toggleTheme() {
  theme.value = theme.value === 'dark' ? 'light' : 'dark'
  saveTheme(theme.value)
}

async function askLogout(value) {
  confirming.value = value
  await nextTick()
  document.querySelector(value ? '.logout .btn-secondary' : '.logout .btn-danger')?.focus()
}

function leave() {
  logout()
  router.push({ name: 'login' })
}

onMounted(load)
watch(() => state.version, load)
</script>

<template>
  <div class="page">
    <header class="profile-head fade-in">
      <h1 class="page-title">Profil</h1>
    </header>

    <div v-if="error" class="card center-card" role="alert">
      <p class="field-error">{{ error }}</p>
      <button type="button" class="btn btn-secondary" @click="load">Coba Lagi</button>
    </div>

    <div class="card profile-card slide-up">
      <span class="profile-avatar" aria-hidden="true">{{ initial }}</span>
      <div>
        <div class="profile-name">
          <h2>{{ state.user?.name || 'User' }}</h2>
          <span v-if="isAdmin" class="badge badge-income">Admin</span>
        </div>
        <p class="muted small email">{{ state.user?.email }}</p>
        <p v-if="state.user?.created_at" class="subtle tiny">Bergabung {{ formatMonthYear(state.user.created_at) }}</p>
      </div>
    </div>

    <dl class="stats slide-up">
      <div class="card">
        <dd>{{ counts?.transactions ?? '…' }}</dd>
        <dt>Transaksi</dt>
      </div>
      <div class="card">
        <dd>{{ counts?.categories ?? '…' }}</dd>
        <dt>Kategori</dt>
      </div>
    </dl>

    <section v-if="quota" class="quota slide-up" aria-labelledby="quota-title">
      <h2 id="quota-title" class="section-title">Batas Akun</h2>
      <div class="card">
        <dl>
          <div v-for="item in limits" :key="item.label" class="quota-row">
            <dt class="body-text small">{{ item.label }}</dt>
            <dd class="small" :class="item.used >= item.limit ? 'field-error' : 'muted'">
              {{ number.format(item.used) }} dari {{ number.format(item.limit) }}
              <template v-if="item.used >= item.limit">(penuh)</template>
            </dd>
          </div>
        </dl>
        <p class="subtle tiny">
          Yang sudah dihapus ikut dihitung.<template v-if="quota.demo"> Batas akun demo lebih kecil.</template>
        </p>
      </div>
    </section>

    <RouterLink v-if="isAdmin" to="/admin" class="card admin-link slide-up">
      <span class="badge-icon soft large is-income"><AppIcon name="shield" :size="24" /></span>
      <span class="item-details">
        <span class="item-title strong">Panel Admin</span>
        <span class="item-sub muted">Kelola pengguna dan sistem</span>
      </span>
      <AppIcon name="chevron" class="tone-income" />
    </RouterLink>

    <section class="slide-up" aria-labelledby="settings-title">
      <h2 id="settings-title" class="section-title">Pengaturan</h2>
      <ul class="card settings">
        <li>
          <RouterLink to="/kategori" class="list-item">
            <span class="item-details">
              <span class="item-title">Kelola Kategori</span>
              <span class="item-sub">Tambah, edit, atau hapus kategori</span>
            </span>
            <AppIcon name="chevron" class="subtle" />
          </RouterLink>
        </li>
        <li>
          <button type="button" class="list-item" role="switch" :aria-checked="theme === 'dark'" @click="toggleTheme">
            <span class="item-details">
              <span class="item-title">Mode Tampilan</span>
              <span class="item-sub">{{ theme === 'dark' ? 'Mode Gelap' : 'Mode Terang' }}</span>
            </span>
            <span class="switch" aria-hidden="true"><span /></span>
          </button>
        </li>
        <li class="list-item static">
          <span class="item-details">
            <span class="item-title">Tentang Catat</span>
            <span class="item-sub">Versi 1.0.0</span>
          </span>
        </li>
      </ul>
    </section>

    <div class="logout slide-up">
      <div v-if="confirming" class="card">
        <p class="body-text">Yakin ingin keluar dari akun?</p>
        <div class="actions">
          <button type="button" class="btn btn-secondary grow" @click="askLogout(false)">Batal</button>
          <button type="button" class="btn btn-danger grow" @click="leave">Keluar</button>
        </div>
      </div>
      <button v-else type="button" class="btn btn-danger block tall" @click="askLogout(true)">
        <AppIcon name="logout" />Keluar
      </button>
    </div>
  </div>
</template>
