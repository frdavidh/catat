<script setup>
import { computed, nextTick, onMounted, ref } from 'vue'
import { api, state } from '../client.js'
import { DESCRIPTION_MAX } from '../lib/limits.js'
import { categoryOptions, createPayload, emptyForm, validateForm } from '../lib/transaction.js'
import AmountInput from './AmountInput.vue'
import AppIcon from './AppIcon.vue'
import BaseDialog from './BaseDialog.vue'
import CharCount from './CharCount.vue'
import CategoryIcon from './CategoryIcon.vue'
import CategorySheet from './CategorySheet.vue'
import TypeToggle from './TypeToggle.vue'

const emit = defineEmits(['close'])

const form = ref(emptyForm())
const categories = ref([])
const errors = ref({})
const saving = ref(false)
const saveError = ref('')
const loaded = ref(false)

// undefined: dialog kategori tertutup; null: tambah; objek: ubah.
const categoryForm = ref(undefined)

const tiles = computed(() => {
  const names = new Map(categoryOptions(categories.value, form.value.type).map((o) => [o.value, o.label]))
  return categories.value.filter((category) => names.has(category.id))
})
const selected = computed(() => tiles.value.find((category) => category.id === form.value.categoryId))

async function loadCategories() {
  try {
    const [expense, income] = await Promise.all([api.categories('EXPENSE'), api.categories('INCOME')])
    categories.value = [...expense, ...income]
    loaded.value = true
    if (!selected.value) form.value.categoryId = ''
  } catch (err) {
    saveError.value = err.message
  }
}

function changeType(type) {
  form.value.type = type
  form.value.categoryId = ''
}

async function categorySaved() {
  categoryForm.value = undefined
  await loadCategories()
  state.version++
}

async function save() {
  errors.value = validateForm(form.value)
  if (Object.keys(errors.value).length) {
    await nextTick()
    document.querySelector('dialog [aria-invalid="true"]')?.focus()
    return
  }

  saving.value = true
  saveError.value = ''
  try {
    await api.createTransaction(createPayload(form.value))
    state.version++
    emit('close')
  } catch (err) {
    saveError.value = err.message
  } finally {
    saving.value = false
  }
}

onMounted(loadCategories)
</script>

<template>
  <BaseDialog title="Tambah Transaksi" :busy="saving" @close="emit('close')">
    <TypeToggle class="spaced" :model-value="form.type" @update:model-value="changeType" />

    <form class="fields" novalidate @submit.prevent="save">
      <AmountInput v-model="form.amount" :error="errors.amount" />

      <fieldset class="field">
        <div class="field-head">
          <legend>Kategori</legend>
          <button type="button" class="link small" @click="categoryForm = null">
            <AppIcon name="plus" :size="14" />Tambah
          </button>
        </div>
        <div v-if="tiles.length" class="tiles four">
          <div v-for="category in tiles" :key="category.id" class="tile-wrap">
            <label class="tile" :class="form.type === 'INCOME' ? 'is-income' : 'is-expense'">
              <input v-model="form.categoryId" type="radio" name="category" :value="category.id" />
              <span class="tile-icon"><CategoryIcon :icon="category.icon_url" :type="form.type" /></span>
              <span class="tile-name">{{ category.name }}</span>
            </label>
            <button v-if="form.categoryId === category.id" type="button" class="tile-edit"
              :aria-label="`Ubah kategori ${category.name}`" @click="categoryForm = category">
              <AppIcon name="pencil" :size="10" />
            </button>
          </div>
        </div>
        <div v-else-if="loaded" class="tiles-empty">
          <p>Belum ada kategori</p>
          <button type="button" class="link" @click="categoryForm = null">Tambah kategori pertama</button>
        </div>
      </fieldset>

      <div class="field">
        <label for="add-description">Deskripsi (opsional)</label>
        <input id="add-description" v-model="form.description" class="input" :maxlength="DESCRIPTION_MAX" autocomplete="off"
          placeholder="Tambahkan catatan..." aria-describedby="add-description-count" />
        <CharCount id="add-description-count" :value="form.description" :max="DESCRIPTION_MAX" />
      </div>

      <label class="field">
        <span>Tanggal</span>
        <input v-model="form.date" class="input" type="date" :aria-invalid="Boolean(errors.date)" />
      </label>
      <p v-if="errors.date" class="field-error">{{ errors.date }}</p>

      <p v-if="saveError" class="field-error" role="alert">{{ saveError }}</p>

      <button type="submit" class="btn btn-primary block submit" :disabled="saving">
        <span v-if="saving" class="spinner small on-color" aria-label="Menyimpan" />
        <span v-else>Simpan Transaksi</span>
      </button>
    </form>

    <CategorySheet v-if="categoryForm !== undefined" :category="categoryForm" :default-type="form.type"
      @close="categoryForm = undefined" @saved="categorySaved" />
  </BaseDialog>
</template>
