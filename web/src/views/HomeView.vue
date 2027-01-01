<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { api, loadUser, state } from '../client.js'
import AppIcon from '../components/AppIcon.vue'
import TransactionItem from '../components/TransactionItem.vue'
import { ALL_TIME, formatRupiah, greeting } from '../lib/format.js'

const data = ref(null)
const loading = ref(false)
const error = ref('')

const hello = greeting(new Date().getHours())
const firstName = computed(() => state.user?.name?.split(' ')[0] || 'User')

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [balance, totals, recent, expense, income] = await Promise.all([
      api.balance(),
      api.summary(ALL_TIME),
      api.transactions(1, 10),
      api.categories('EXPENSE'),
      api.categories('INCOME'),
      loadUser(),
    ])
    data.value = {
      balance: balance.current_balance,
      income: totals.total_income,
      expense: totals.total_expense,
      recent,
      names: new Map([...expense, ...income].map((c) => [c.id, c.name])),
    }
  } catch (err) {
    error.value = err.message
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(() => state.version, load)
</script>

<template>
  <div class="page">
    <header class="greeting fade-in">
      <div>
        <p class="muted small">Selamat {{ hello }},</p>
        <h1>{{ firstName }} 👋</h1>
      </div>
      <RouterLink to="/profil" class="icon-btn" aria-label="Profil">
        <span class="avatar bordered"><AppIcon name="user" /></span>
      </RouterLink>
    </header>

    <div v-if="error" class="card center-card" role="alert">
      <p class="field-error">{{ error }}</p>
      <button type="button" class="btn btn-secondary" @click="load">Coba Lagi</button>
    </div>

    <div class="card balance-card slide-up">
      <p class="balance-label">Total Saldo</p>
      <p class="balance-value">{{ data ? formatRupiah(data.balance) : '…' }}</p>
      <div class="balance-split">
        <div>
          <p class="balance-label"><span class="round"><AppIcon name="up" :size="12" /></span>Pemasukan</p>
          <p class="balance-part">{{ data ? formatRupiah(data.income) : '…' }}</p>
        </div>
        <div>
          <p class="balance-label"><span class="round"><AppIcon name="down" :size="12" /></span>Pengeluaran</p>
          <p class="balance-part">{{ data ? formatRupiah(data.expense) : '…' }}</p>
        </div>
      </div>
    </div>

    <div class="quick-actions slide-up">
      <button type="button" class="btn btn-primary block tall" @click="state.adding = true">
        <AppIcon name="plus" />Tambah Transaksi
      </button>
    </div>

    <section class="slide-up" aria-labelledby="recent-title">
      <div class="section-head">
        <h2 id="recent-title" class="section-title">Transaksi Terbaru</h2>
        <RouterLink to="/transaksi" class="link">Lihat Semua</RouterLink>
      </div>

      <div v-if="loading && !data" class="card center-card" role="status">
        <span class="spinner" /><span class="visually-hidden">Memuat data...</span>
      </div>
      <div v-else-if="data && !data.recent.length" class="card empty">
        <span class="empty-icon"><AppIcon name="clipboard" :size="32" :stroke="1.5" /></span>
        <p class="muted">Belum ada transaksi</p>
        <p class="subtle small">Mulai catat pengeluaranmu</p>
      </div>
      <ul v-else-if="data" class="stack">
        <li v-for="transaction in data.recent" :key="transaction.id">
          <TransactionItem :transaction="transaction" :names="data.names" />
        </li>
      </ul>
    </section>
  </div>
</template>
