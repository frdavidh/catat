<script setup>
import { computed, onMounted, ref } from 'vue'
import { api } from '../client.js'
import { fillTrend, formatDate, formatRupiah, PERIODS, periodRange } from '../lib/format.js'

const period = ref('30d')
const data = ref(null)
const loading = ref(false)
const error = ref('')
let latestRequest = 0

async function load() {
  const request = ++latestRequest
  loading.value = true
  error.value = ''

  const range = periodRange(period.value)
  const query = { start_date: range.start.toISOString(), end_date: range.end.toISOString() }

  try {
    const [balance, summary, categories, trend] = await Promise.all([
      api.balance(),
      api.summary(query),
      api.expensesByCategory(query),
      api.dailyTrend(query),
    ])
    // Jawaban untuk periode yang sudah diganti diabaikan.
    if (request !== latestRequest) return

    data.value = {
      balance: balance.current_balance,
      income: summary.total_income,
      expense: summary.total_expense,
      categories: [...categories].sort((a, b) => b.total_amount - a.total_amount),
      days: fillTrend(trend, range),
    }
  } catch (err) {
    if (request !== latestRequest) return
    data.value = null
    error.value = err.message
  } finally {
    if (request === latestRequest) loading.value = false
  }
}

const maxCategory = computed(() => Math.max(0, ...data.value.categories.map((c) => Number(c.total_amount))))
const maxDay = computed(() => Math.max(0, ...data.value.days.map((d) => d.total)))
const spendingDays = computed(() => data.value.days.filter((d) => d.total > 0))
const trendSummary = computed(() => {
  const top = spendingDays.value.find((d) => d.total === maxDay.value)
  return `Grafik pengeluaran harian. Tertinggi ${formatRupiah(top.total)} pada ${formatDate(top.date)}.`
})
const percent = (value, max) => (max > 0 ? `${(Number(value) / max) * 100}%` : '0%')

onMounted(load)
</script>

<template>
  <div class="page-header">
    <h1>Dashboard</h1>
    <label class="inline">
      Periode
      <select v-model="period" @change="load">
        <option v-for="item in PERIODS" :key="item.value" :value="item.value">{{ item.label }}</option>
      </select>
    </label>
  </div>

  <p v-if="loading" class="muted" role="status">Memuat…</p>
  <div v-if="error" class="error" role="alert">
    <p>{{ error }}</p>
    <button type="button" @click="load">Coba lagi</button>
  </div>

  <template v-if="data">
    <dl class="summary">
      <div class="panel">
        <dt>Saldo total</dt>
        <dd>{{ formatRupiah(data.balance) }}</dd>
      </div>
      <div class="panel">
        <dt>Pemasukan</dt>
        <dd class="income">{{ formatRupiah(data.income) }}</dd>
      </div>
      <div class="panel">
        <dt>Pengeluaran</dt>
        <dd class="expense">{{ formatRupiah(data.expense) }}</dd>
      </div>
    </dl>

    <section class="panel">
      <h2>Pengeluaran per kategori</h2>
      <p v-if="!data.categories.length" class="muted">Belum ada pengeluaran pada periode ini.</p>
      <ul v-else class="bars">
        <li v-for="category in data.categories" :key="category.category_name">
          <span>{{ category.category_name }}</span>
          <span class="amount">{{ formatRupiah(category.total_amount) }}</span>
          <span class="track" aria-hidden="true">
            <span class="fill" :style="{ width: percent(category.total_amount, maxCategory) }" />
          </span>
        </li>
      </ul>
    </section>

    <section class="panel">
      <h2>Pengeluaran harian</h2>
      <p v-if="!spendingDays.length" class="muted">Belum ada pengeluaran pada periode ini.</p>
      <template v-else>
        <div class="trend" role="img" :aria-label="trendSummary">
          <span
            v-for="day in data.days"
            :key="day.date"
            :style="{ height: percent(day.total, maxDay) }"
            :title="`${formatDate(day.date)}: ${formatRupiah(day.total)}`"
          />
        </div>
        <details>
          <summary>Lihat angka harian</summary>
          <table>
            <thead>
              <tr>
                <th scope="col">Tanggal</th>
                <th scope="col" class="amount">Pengeluaran</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="day in spendingDays" :key="day.date">
                <td>{{ formatDate(day.date) }}</td>
                <td class="amount">{{ formatRupiah(day.total) }}</td>
              </tr>
            </tbody>
          </table>
        </details>
      </template>
    </section>
  </template>
</template>
