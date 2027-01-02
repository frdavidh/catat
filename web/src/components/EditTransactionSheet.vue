<script setup>
import { computed, nextTick, ref } from 'vue'
import { api, state } from '../client.js'
import {
  categoryForType,
  categoryOptions,
  formFromTransaction,
  updatePayload,
  validateForm,
} from '../lib/transaction.js'
import { DESCRIPTION_MAX } from '../lib/limits.js'
import AmountInput from './AmountInput.vue'
import AppIcon from './AppIcon.vue'
import BaseDialog from './BaseDialog.vue'
import CharCount from './CharCount.vue'
import TypeToggle from './TypeToggle.vue'

const props = defineProps({
  transaction: { type: Object, required: true },
  categories: { type: Array, required: true },
})
const emit = defineEmits(['close'])

const form = ref(formFromTransaction(props.transaction))
const errors = ref({})
const saving = ref(false)
const saveError = ref('')
const confirming = ref(false)

const options = computed(() => categoryOptions(props.categories, form.value.type, props.transaction))
const needsChoice = computed(() => !options.value.some((option) => option.value === ''))

function changeType(type) {
  form.value.type = type
  form.value.categoryId = categoryForType(type, props.transaction)
  errors.value = {}
}

async function submit(action) {
  saving.value = true
  saveError.value = ''
  try {
    await action()
    state.version++
    emit('close')
  } catch (err) {
    saveError.value = err.message
  } finally {
    saving.value = false
  }
}

async function save() {
  errors.value = validateForm(form.value, props.transaction)
  if (Object.keys(errors.value).length) {
    await nextTick()
    document.querySelector('dialog [aria-invalid="true"]')?.focus()
    return
  }
  await submit(async () => {
    const changes = updatePayload(form.value, props.transaction)
    if (Object.keys(changes).length) await api.updateTransaction(props.transaction.id, changes)
  })
}

const remove = () => submit(() => api.deleteTransaction(props.transaction.id))

async function askRemove(value) {
  confirming.value = value
  saveError.value = ''
  await nextTick()
  document.querySelector(value ? '.confirm button' : '.actions .btn-danger')?.focus()
}
</script>

<template>
  <BaseDialog title="Edit Transaksi" :busy="saving" @close="emit('close')">
    <div v-if="confirming" class="confirm">
      <p>Yakin ingin menghapus transaksi ini?</p>
      <p v-if="saveError" class="field-error" role="alert">{{ saveError }}</p>
      <div class="actions">
        <button type="button" class="btn btn-secondary grow" :disabled="saving" @click="askRemove(false)">Batal</button>
        <button type="button" class="btn btn-danger grow" :disabled="saving" @click="remove">
          <span v-if="saving" class="spinner small" aria-label="Menghapus" />
          <span v-else>Hapus</span>
        </button>
      </div>
    </div>

    <form v-else class="fields" novalidate @submit.prevent="save">
      <TypeToggle :model-value="form.type" @update:model-value="changeType" />
      <AmountInput v-model="form.amount" :error="errors.amount" />

      <div class="field">
        <label for="edit-description">Deskripsi</label>
        <input id="edit-description" v-model="form.description" class="input" :maxlength="DESCRIPTION_MAX" autocomplete="off"
          placeholder="Tambahkan catatan..." aria-describedby="edit-description-count" />
        <CharCount id="edit-description-count" :value="form.description" :max="DESCRIPTION_MAX" />
      </div>

      <label class="field">
        <span>Kategori</span>
        <select v-model="form.categoryId" class="input" :aria-invalid="Boolean(errors.categoryId)">
          <option v-if="needsChoice" value="" disabled>Pilih kategori</option>
          <option v-for="option in options" :key="option.value" :value="option.value">{{ option.label }}</option>
        </select>
      </label>
      <p v-if="errors.categoryId" class="field-error">{{ errors.categoryId }}</p>

      <label class="field">
        <span>Tanggal</span>
        <input v-model="form.date" class="input" type="date" :aria-invalid="Boolean(errors.date)" />
      </label>
      <p v-if="errors.date" class="field-error">{{ errors.date }}</p>

      <p v-if="saveError" class="field-error" role="alert">{{ saveError }}</p>

      <div class="actions">
        <button type="button" class="btn btn-danger" aria-label="Hapus transaksi" @click="askRemove(true)">
          <AppIcon name="trash" />
        </button>
        <button type="submit" class="btn btn-primary grow" :disabled="saving">
          <span v-if="saving" class="spinner small on-color" aria-label="Menyimpan" />
          <span v-else>Simpan Perubahan</span>
        </button>
      </div>
    </form>
  </BaseDialog>
</template>
