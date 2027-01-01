<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { api, state } from '../client.js'
import AppIcon from '../components/AppIcon.vue'
import { pieSegments } from '../lib/chart.js'
import {
  compactRupiah,
  fillTrend,
  formatDate,
  formatDayMonth,
  formatRupiah,
  PERIODS,
  periodRange,
  rangeQuery,
} from '../lib/format.js'

const period = ref('30d')
const data = ref(null)
const loading = ref(false)
const error = ref('')
const hovered = ref(null)
let latestRequest = 0

const range = computed(() => periodRange(period.value))
const rangeLabel = computed(() => `${formatDayMonth(range.value.start)} - ${formatDayMonth(range.value.end)}`)

async function load() {
  const request = ++latestRequest
  loading.value = true
  error.value = ''
  hovered.value = null

  const current = range.value
  const query = rangeQuery(current)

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
      days: fillTrend(trend, current),
    }
  } catch (err) {
    if (request !== latestRequest) return
    data.value = null
    error.value = err.message
  } finally {
    if (request === latestRequest) loading.value = false
  }
}

function select(value) {
  period.value = value
  load()
}

const maxDay = computed(() => Math.max(0, ...data.value.days.map((d) => d.total)))
const spendingDays = computed(() => data.value.days.filter((d) => d.total > 0))
const segments = computed(() => pieSegments(data.value.categories))
const totalSpent = computed(() => segments.value.reduce((sum, s) => sum + s.amount, 0))
const active = computed(() => (hovered.value === null ? null : segments.value[hovered.value]))
const trendSummary = computed(() => {
  const top = spendingDays.value.find((d) => d.total === maxDay.value)
  return `Grafik pengeluaran harian. Tertinggi ${formatRupiah(top.total)} pada ${formatDate(top.date)}.`
})

// Batang yang ada isinya minimal 5% agar terlihat.
const barHeight = (total) => (total > 0 ? `${Math.max((total / maxDay.value) * 100, 5)}%` : '0%')
// Tooltip di dekat tepi dibuka ke arah dalam agar tidak keluar layar.
function tooltipSide(index) {
  const position = (index + 0.5) / data.value.days.length
  if (position < 1 / 3) return 'first'
  return position > 2 / 3 ? 'last' : ''
}
// Label tanggal dijarangkan bila batangnya banyak.
const labelEvery = computed(() => Math.ceil(data.value.days.length / 10))
const dayNumber = (date) => Number(date.slice(8))

onMounted(load)
watch(() => state.version, load)
</script>

<template>
  <div class="page">
    <header class="dashboard-head">
      <div>
        <h1 class="page-title">Dashboard</h1>
        <p class="muted small">{{ rangeLabel }}</p>
      </div>
      <div class="periods" role="group" aria-label="Periode">
        <button v-for="item in PERIODS" :key="item.value" type="button" :aria-pressed="period === item.value"
          :aria-label="`${item.short}, ${item.label}`" :title="item.label" @click="select(item.value)">
          {{ item.short }}
        </button>
      </div>
    </header>

    <div v-if="loading" class="page-loading" role="status">
      <span class="spinner" />
      <p class="muted">Memuat data...</p>
    </div>

    <div v-else-if="error" class="card center-card" role="alert">
      <span class="alert-icon"><AppIcon name="alert" :size="24" /></span>
      <p class="field-error">{{ error }}</p>
      <button type="button" class="btn btn-secondary" @click="load">Coba Lagi</button>
    </div>

    <template v-else-if="data">
      <div class="card balance-card">
        <div class="balance-head">
          <p class="balance-label">Total Saldo</p>
          <AppIcon name="coin" class="balance-coin" />
        </div>
        <p class="balance-value flush">{{ formatRupiah(data.balance) }}</p>
      </div>

      <dl class="summary">
        <div class="card summary-income">
          <dt><span class="summary-icon"><AppIcon name="trendUp" :size="16" /></span>Pemasukan</dt>
          <dd>{{ formatRupiah(data.income) }}</dd>
        </div>
        <div class="card summary-expense">
          <dt><span class="summary-icon"><AppIcon name="trendDown" :size="16" /></span>Pengeluaran</dt>
          <dd>{{ formatRupiah(data.expense) }}</dd>
        </div>
      </dl>

      <section class="card chart-card">
        <div class="card-head">
          <h2>Trend Pengeluaran</h2>
          <span class="muted tiny">Harian</span>
        </div>

        <div v-if="!spendingDays.length" class="chart-empty">
          <AppIcon name="chart" :size="48" :stroke="1.5" />
          <p class="small">Belum ada data pengeluaran</p>
        </div>
        <template v-else>
          <div class="trend" role="img" :aria-label="trendSummary">
            <div v-for="(day, index) in data.days" :key="day.date" class="trend-day">
              <div class="trend-column">
                <div class="trend-bar" :style="{ height: barHeight(day.total) }">
                  <span class="tooltip" :class="tooltipSide(index)">
                    {{ formatDate(day.date) }}: {{ formatRupiah(day.total) }}
                  </span>
                </div>
              </div>
              <span class="trend-label">{{ index % labelEvery === 0 ? dayNumber(day.date) : '' }}</span>
            </div>
          </div>
          <details>
            <summary>Lihat angka harian</summary>
            <table>
              <thead>
                <tr>
                  <th scope="col">Tanggal</th>
                  <th scope="col" class="number">Pengeluaran</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="day in spendingDays" :key="day.date">
                  <td>{{ formatDate(day.date) }}</td>
                  <td class="number">{{ formatRupiah(day.total) }}</td>
                </tr>
              </tbody>
            </table>
          </details>
        </template>
      </section>

      <section class="card chart-card">
        <div class="card-head">
          <h2>Pengeluaran per Kategori</h2>
          <span class="muted tiny">{{ data.categories.length }} Kategori</span>
        </div>

        <div v-if="!segments.length" class="chart-empty">
          <AppIcon name="pie" :size="48" :stroke="1.5" />
          <p class="small">Belum ada data kategori</p>
        </div>
        <template v-else>
          <div class="donut">
            <svg viewBox="0 0 200 200" aria-hidden="true">
              <path v-for="(segment, index) in segments" :key="segment.name" :d="segment.path" :fill="segment.color"
                :class="{ dim: hovered !== null && hovered !== index, lift: hovered === index }"
                @mouseenter="hovered = index" @mouseleave="hovered = null" />
              <circle cx="100" cy="100" r="50" class="donut-hole" />
            </svg>
            <div class="donut-center">
              <p class="muted tiny">{{ active ? active.name : 'Total' }}</p>
              <p class="donut-value">
                {{ active ? `${active.percentage.toFixed(1)}%` : compactRupiah(totalSpent) }}
              </p>
              <p v-if="active" class="subtle tiny">{{ compactRupiah(active.amount) }}</p>
            </div>
          </div>

          <ul class="legend">
            <li v-for="(segment, index) in segments" :key="segment.name" tabindex="0"
              :class="{ active: hovered === index }" @mouseenter="hovered = index" @mouseleave="hovered = null"
              @focus="hovered = index" @blur="hovered = null">
              <span class="dot" :style="{ backgroundColor: segment.color }" aria-hidden="true" />
              <span class="legend-text">
                <span class="legend-name">{{ segment.name }}</span>
                <span class="legend-share">
                  {{ segment.percentage.toFixed(1) }}%
                  <span class="visually-hidden">, {{ formatRupiah(segment.amount) }}</span>
                </span>
              </span>
            </li>
          </ul>
        </template>
      </section>
    </template>
  </div>
</template>
