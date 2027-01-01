<script setup>
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { api, state } from '../client.js'
import AppIcon from '../components/AppIcon.vue'
import CategoryIcon from '../components/CategoryIcon.vue'
import CategorySheet from '../components/CategorySheet.vue'
import TypeToggle from '../components/TypeToggle.vue'

const categories = ref({ EXPENSE: [], INCOME: [] })
const tab = ref('EXPENSE')
const loading = ref(false)
const loaded = ref(false)
const error = ref('')
const heading = ref(null)
// undefined: dialog tertutup; null: tambah; objek: ubah.
const form = ref(undefined)

const visible = computed(() => categories.value[tab.value])
const noun = computed(() => (tab.value === 'INCOME' ? 'pemasukan' : 'pengeluaran'))
const typeLabel = computed(() => (tab.value === 'INCOME' ? 'Pemasukan' : 'Pengeluaran'))

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [expense, income] = await Promise.all([api.categories('EXPENSE'), api.categories('INCOME')])
    categories.value = { EXPENSE: expense, INCOME: income }
    loaded.value = true
  } catch (err) {
    error.value = err.message
  } finally {
    loading.value = false
  }
}

function saved() {
  form.value = undefined
  state.version++
}

onMounted(load)
watch(
  () => state.version,
  async () => {
    await load()
    await nextTick()
    if (document.activeElement === document.body) heading.value?.focus()
  },
)
</script>

<template>
  <div class="page">
    <header class="list-head fade-in">
      <h1 ref="heading" class="page-title" tabindex="-1">Kategori</h1>
      <TypeToggle v-model="tab" />
    </header>

    <div v-if="error" class="card center-card" role="alert">
      <p class="field-error">{{ error }}</p>
      <button type="button" class="btn btn-secondary" @click="load">Coba Lagi</button>
    </div>

    <div v-if="loading && !loaded" class="card center-card" role="status">
      <span class="spinner" /><span class="visually-hidden">Memuat data...</span>
    </div>

    <div v-else-if="loaded" class="slide-up">
      <div v-if="!visible.length" class="card empty">
        <span class="empty-icon"><AppIcon name="tag" :size="32" :stroke="1.5" /></span>
        <p class="body-text">Belum ada kategori {{ noun }}</p>
        <p class="muted small">Tambah kategori untuk mengorganisir {{ noun }}mu</p>
      </div>

      <ul v-else class="card group-list">
        <li v-for="category in visible" :key="category.id">
          <button type="button" class="list-item" @click="form = category">
            <span class="badge-icon soft" :class="tab === 'INCOME' ? 'is-income' : 'is-expense'">
              <CategoryIcon :icon="category.icon_url" :type="tab" />
            </span>
            <span class="item-details">
              <span class="item-title">{{ category.name }}</span>
              <span class="item-sub muted">{{ typeLabel }}</span>
            </span>
            <AppIcon name="chevron" class="muted" />
          </button>
        </li>
      </ul>
    </div>

    <button type="button" class="fab" aria-label="Tambah kategori" @click="form = null">
      <AppIcon name="plus" :size="24" />
    </button>

    <CategorySheet v-if="form !== undefined" :category="form" :default-type="tab" @close="form = undefined"
      @saved="saved" />
  </div>
</template>
