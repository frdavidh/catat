<script setup>
import { computed, nextTick, onMounted, ref } from 'vue'
import { api } from '../client.js'
import FormDialog from '../components/FormDialog.vue'
import { formatDate, formatRupiah } from '../lib/format.js'
import { loadPage } from '../lib/pagination.js'
import {
  categoryForType,
  categoryOptions,
  createPayload,
  emptyForm,
  formFromTransaction,
  TYPES,
  updatePayload,
  validateForm,
} from '../lib/transaction.js'

const PAGE_SIZE = 10

const rows = ref([])
const page = ref(1)
const hasNext = ref(false)
const categories = ref([])
const loading = ref(false)
const loaded = ref(false)
const error = ref('')
const heading = ref(null)

// form bernilai null saat dialog tertutup; editing null berarti transaksi baru.
const form = ref(null)
const editing = ref(null)
const errors = ref({})
const saving = ref(false)
const saveError = ref('')

const categoryNames = computed(() => new Map(categories.value.map((c) => [c.id, c.name])))
const options = computed(() => categoryOptions(categories.value, form.value.type, editing.value))

function categoryName(transaction) {
  if (transaction.category_id == null) return 'Tanpa kategori'
  return categoryNames.value.get(transaction.category_id) ?? 'Kategori sudah dihapus'
}

const label = (transaction) => transaction.description || categoryName(transaction)

async function load(target = page.value) {
  loading.value = true
  error.value = ''
  try {
    const [result, expense, income] = await Promise.all([
      loadPage(api.transactions, target, PAGE_SIZE),
      api.categories('EXPENSE'),
      api.categories('INCOME'),
    ])
    rows.value = result.rows
    page.value = result.page
    hasNext.value = result.hasNext
    categories.value = [...expense, ...income]
    loaded.value = true
  } catch (err) {
    error.value = err.message
  } finally {
    loading.value = false
  }
}

// Tombol halaman memakai aria-disabled agar fokus keyboard tidak hilang.
function turn(step) {
  if (loading.value || (step < 0 ? page.value === 1 : !hasNext.value)) return
  load(page.value + step)
}

function open(transaction = null) {
  editing.value = transaction
  form.value = transaction ? formFromTransaction(transaction) : emptyForm()
  errors.value = {}
  saveError.value = ''
}

function close() {
  form.value = null
}

function changeType() {
  form.value.categoryId = categoryForType(form.value.type, editing.value)
  errors.value = {}
}

async function save() {
  errors.value = validateForm(form.value, editing.value)
  if (Object.keys(errors.value).length) {
    await nextTick()
    document.querySelector('dialog [aria-invalid="true"]')?.focus()
    return
  }

  saving.value = true
  saveError.value = ''
  try {
    if (editing.value) {
      const changes = updatePayload(form.value, editing.value)
      if (Object.keys(changes).length) await api.updateTransaction(editing.value.id, changes)
    } else {
      await api.createTransaction(createPayload(form.value))
    }
    const target = editing.value ? page.value : 1
    close()
    await load(target)
  } catch (err) {
    saveError.value = err.message
  } finally {
    saving.value = false
  }
}

async function remove(transaction) {
  const detail = `${label(transaction)}, ${formatRupiah(transaction.amount)}`
  if (!window.confirm(`Hapus transaksi "${detail}"?`)) return
  try {
    await api.deleteTransaction(transaction.id)
    await load()
    // Tombol yang tadi difokus sudah hilang.
    heading.value?.focus()
  } catch (err) {
    error.value = err.message
  }
}

onMounted(() => load())
</script>

<template>
  <div class="page-header">
    <h1 ref="heading" tabindex="-1">Transaksi</h1>
    <button type="button" class="primary" :disabled="!loaded" @click="open()">Tambah transaksi</button>
  </div>

  <div v-if="error" class="error" role="alert">
    <p>{{ error }}</p>
    <button type="button" @click="load()">Coba lagi</button>
  </div>
  <p v-if="loading" class="muted" role="status">Memuat…</p>

  <template v-if="loaded">
    <p v-if="!rows.length" class="panel muted">Belum ada transaksi.</p>
    <ul v-else class="panel list">
      <li v-for="transaction in rows" :key="transaction.id">
        <div class="details">
          <span class="title">{{ label(transaction) }}</span>
          <span class="muted small">
            {{ formatDate(transaction.transaction_date) }} · {{ categoryName(transaction) }}
          </span>
        </div>
        <span class="amount" :class="transaction.type === 'INCOME' ? 'income' : 'expense'">
          <span class="visually-hidden">{{ transaction.type === 'INCOME' ? 'Pemasukan' : 'Pengeluaran' }}</span>
          {{ transaction.type === 'INCOME' ? '+' : '−' }}{{ formatRupiah(transaction.amount) }}
        </span>
        <div class="actions">
          <button type="button" :aria-label="`Ubah ${label(transaction)}`" @click="open(transaction)">Ubah</button>
          <button type="button" class="danger" :aria-label="`Hapus ${label(transaction)}`" @click="remove(transaction)">
            Hapus
          </button>
        </div>
      </li>
    </ul>

    <nav class="pagination" aria-label="Halaman transaksi">
      <button type="button" :aria-disabled="page === 1" @click="turn(-1)">Sebelumnya</button>
      <span aria-live="polite">Halaman {{ page }}</span>
      <button type="button" :aria-disabled="!hasNext" @click="turn(1)">Berikutnya</button>
    </nav>
  </template>

  <FormDialog
    v-if="form"
    :title="editing ? 'Ubah transaksi' : 'Tambah transaksi'"
    :busy="saving"
    :error="saveError"
    @close="close"
    @submit="save"
  >
    <fieldset>
      <legend>Jenis</legend>
      <label v-for="type in TYPES" :key="type.value" class="inline">
        <input v-model="form.type" type="radio" name="type" :value="type.value" @change="changeType" />
        {{ type.label }}
      </label>
    </fieldset>

    <label>
      Jumlah (Rp)
      <input
        v-model="form.amount"
        inputmode="decimal"
        autocomplete="off"
        :aria-invalid="Boolean(errors.amount)"
        :aria-describedby="errors.amount ? 'amount-error' : undefined"
      />
    </label>
    <p v-if="errors.amount" id="amount-error" class="field-error">{{ errors.amount }}</p>

    <label>
      Kategori
      <select
        v-model="form.categoryId"
        :aria-invalid="Boolean(errors.categoryId)"
        :aria-describedby="errors.categoryId ? 'category-error' : undefined"
      >
        <option v-for="option in options" :key="option.value" :value="option.value">{{ option.label }}</option>
      </select>
    </label>
    <p v-if="errors.categoryId" id="category-error" class="field-error">{{ errors.categoryId }}</p>

    <label>
      Tanggal
      <input
        v-model="form.date"
        type="date"
        :aria-invalid="Boolean(errors.date)"
        :aria-describedby="errors.date ? 'date-error' : undefined"
      />
    </label>
    <p v-if="errors.date" id="date-error" class="field-error">{{ errors.date }}</p>

    <label>
      Keterangan (opsional)
      <input v-model="form.description" maxlength="500" autocomplete="off" />
    </label>
  </FormDialog>
</template>
