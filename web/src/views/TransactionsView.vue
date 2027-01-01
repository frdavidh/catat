<script setup>
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { api, state } from '../client.js'
import AppIcon from '../components/AppIcon.vue'
import EditTransactionSheet from '../components/EditTransactionSheet.vue'
import TransactionItem from '../components/TransactionItem.vue'
import { longDayLabel } from '../lib/format.js'
import { loadPages } from '../lib/pagination.js'
import { groupByDay } from '../lib/transaction.js'

const PAGE_SIZE = 20
// Daftar diambil dalam potongan sebesar batas server, agar hemat request.
const CHUNK = 100
const FILTERS = [
  { value: 'all', label: 'Semua', tone: '' },
  { value: 'INCOME', label: 'Pemasukan', tone: 'is-income' },
  { value: 'EXPENSE', label: 'Pengeluaran', tone: 'is-expense' },
]

const rows = ref([])
const limit = ref(PAGE_SIZE)
const hasMore = ref(false)
const categories = ref([])
const filter = ref('all')
const editing = ref(null)
const loading = ref(false)
const loaded = ref(false)
const error = ref('')
const heading = ref(null)
let latestRequest = 0

const names = computed(() => new Map(categories.value.map((c) => [c.id, c.name])))
// Backend belum bisa menyaring per jenis, jadi saringan berlaku pada yang sudah dimuat.
const shown = computed(() => rows.value.filter((t) => filter.value === 'all' || t.type === filter.value))
const groups = computed(() => groupByDay(shown.value))

async function load(wanted = limit.value) {
  const request = ++latestRequest
  loading.value = true
  error.value = ''
  try {
    const [result, expense, income] = await Promise.all([
      loadPages(api.transactions, Math.ceil(wanted / CHUNK), CHUNK),
      api.categories('EXPENSE'),
      api.categories('INCOME'),
    ])
    if (request !== latestRequest) return
    rows.value = result.rows.slice(0, wanted)
    limit.value = wanted
    hasMore.value = result.hasMore || result.rows.length > wanted
    categories.value = [...expense, ...income]
    loaded.value = true
  } catch (err) {
    if (request === latestRequest) error.value = err.message
  } finally {
    if (request === latestRequest) loading.value = false
  }
}

function loadMore() {
  if (!loading.value) load(limit.value + PAGE_SIZE)
}

onMounted(() => load())
watch(
  () => state.version,
  async () => {
    await load()
    // Baris yang tadi difokus bisa sudah hilang.
    await nextTick()
    if (document.activeElement === document.body) heading.value?.focus()
  },
)
</script>

<template>
  <div class="page">
    <header class="list-head fade-in">
      <h1 ref="heading" class="page-title" tabindex="-1">Transaksi</h1>
      <div class="segmented compact" role="group" aria-label="Saring jenis">
        <button v-for="item in FILTERS" :key="item.value" type="button" :class="item.tone"
          :aria-pressed="filter === item.value" @click="filter = item.value">
          {{ item.label }}
        </button>
      </div>
    </header>

    <div v-if="error" class="card center-card" role="alert">
      <p class="field-error">{{ error }}</p>
      <button type="button" class="btn btn-secondary" @click="load()">Coba Lagi</button>
    </div>

    <div v-if="loading && !loaded" class="card center-card" role="status">
      <span class="spinner" /><span class="visually-hidden">Memuat data...</span>
    </div>

    <template v-else-if="loaded">
      <div v-if="!shown.length" class="card empty fade-in">
        <span class="empty-icon"><AppIcon name="clipboard" :size="32" :stroke="1.5" /></span>
        <p class="body-text">Tidak ada transaksi</p>
      </div>

      <div v-else class="groups slide-up">
        <section v-for="group in groups" :key="group.day">
          <h2 class="group-title">{{ longDayLabel(group.day) }}</h2>
          <ul class="card group-list">
            <li v-for="transaction in group.items" :key="transaction.id">
              <TransactionItem as="button" :transaction="transaction" :names="names" @click="editing = transaction" />
            </li>
          </ul>
        </section>
      </div>

      <p v-if="hasMore && filter !== 'all'" class="filter-note subtle small" role="status">
        Saringan hanya mencakup transaksi yang sudah dimuat.
      </p>

      <button v-if="hasMore" type="button" class="btn btn-secondary block more" :aria-disabled="loading"
        @click="loadMore">
        <span v-if="loading" class="spinner small" aria-label="Memuat" />
        <span v-else>Muat lebih banyak</span>
      </button>
    </template>

    <EditTransactionSheet v-if="editing" :transaction="editing" :categories="categories" @close="editing = null" />
  </div>
</template>
