<script setup>
import { nextTick, onMounted, ref } from 'vue'
import { api } from '../client.js'
import FormDialog from '../components/FormDialog.vue'
import { categoryUpdatePayload } from '../lib/category.js'
import { TYPES } from '../lib/transaction.js'

const categories = ref({ EXPENSE: [], INCOME: [] })
const loading = ref(false)
const loaded = ref(false)
const error = ref('')
const heading = ref(null)

const form = ref(null)
const editing = ref(null)
const nameError = ref('')
const saving = ref(false)
const saveError = ref('')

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

function open(category = null) {
  editing.value = category
  form.value = { name: category?.name ?? '', type: category?.type ?? 'EXPENSE' }
  nameError.value = ''
  saveError.value = ''
}

function close() {
  form.value = null
}

async function save() {
  const name = form.value.name.trim()
  nameError.value = name ? '' : 'Isi nama kategori.'
  if (!name) {
    await nextTick()
    document.querySelector('dialog [aria-invalid="true"]')?.focus()
    return
  }

  saving.value = true
  saveError.value = ''
  try {
    if (editing.value) {
      await api.updateCategory(editing.value.id, categoryUpdatePayload(editing.value, name))
    } else {
      await api.createCategory({ name, type: form.value.type })
    }
    close()
    await load()
  } catch (err) {
    // Nama kategori yang sudah dihapus tetap terpakai di server.
    saveError.value =
      err.status === 409
        ? 'Nama itu sudah dipakai untuk jenis ini, termasuk oleh kategori yang pernah dihapus.'
        : err.message
  } finally {
    saving.value = false
  }
}

async function remove(category) {
  if (!window.confirm(`Hapus kategori "${category.name}"? Transaksi lama tetap tersimpan.`)) return
  try {
    await api.deleteCategory(category.id)
    await load()
    heading.value?.focus()
  } catch (err) {
    error.value = err.message
  }
}

onMounted(load)
</script>

<template>
  <div class="page-header">
    <h1 ref="heading" tabindex="-1">Kategori</h1>
    <button type="button" class="primary" :disabled="!loaded" @click="open()">Tambah kategori</button>
  </div>

  <div v-if="error" class="error" role="alert">
    <p>{{ error }}</p>
    <button type="button" @click="load">Coba lagi</button>
  </div>
  <p v-if="loading" class="muted" role="status">Memuat…</p>

  <div v-if="loaded" class="columns">
    <section v-for="type in TYPES" :key="type.value" class="panel">
      <h2>{{ type.label }}</h2>
      <p v-if="!categories[type.value].length" class="muted">Belum ada kategori.</p>
      <ul v-else class="list">
        <li v-for="category in categories[type.value]" :key="category.id">
          <span class="details">{{ category.name }}</span>
          <div class="actions">
            <button type="button" :aria-label="`Ubah ${category.name}`" @click="open(category)">Ubah</button>
            <button type="button" class="danger" :aria-label="`Hapus ${category.name}`" @click="remove(category)">
              Hapus
            </button>
          </div>
        </li>
      </ul>
    </section>
  </div>

  <FormDialog
    v-if="form"
    :title="editing ? 'Ubah kategori' : 'Tambah kategori'"
    :busy="saving"
    :error="saveError"
    @close="close"
    @submit="save"
  >
    <fieldset v-if="!editing">
      <legend>Jenis</legend>
      <label v-for="type in TYPES" :key="type.value" class="inline">
        <input v-model="form.type" type="radio" name="type" :value="type.value" />
        {{ type.label }}
      </label>
    </fieldset>

    <label>
      Nama
      <input
        v-model="form.name"
        maxlength="255"
        autocomplete="off"
        :aria-invalid="Boolean(nameError)"
        :aria-describedby="nameError ? 'name-error' : undefined"
      />
    </label>
    <p v-if="nameError" id="name-error" class="field-error">{{ nameError }}</p>
  </FormDialog>
</template>
