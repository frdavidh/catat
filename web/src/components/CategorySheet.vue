<script setup>
import { computed, nextTick, ref } from 'vue'
import { api } from '../client.js'
import { categoryUpdatePayload } from '../lib/category.js'
import { categoryIcons, defaultIcon, ICON_KEYS } from '../lib/categoryIcons.js'
import { NAME_MAX } from '../lib/limits.js'
import AppIcon from './AppIcon.vue'
import BaseDialog from './BaseDialog.vue'
import CharCount from './CharCount.vue'
import CategoryIcon from './CategoryIcon.vue'
import TypeToggle from './TypeToggle.vue'

const props = defineProps({
  category: { type: Object, default: null },
  defaultType: { type: String, default: 'EXPENSE' },
})
const emit = defineEmits(['close', 'saved'])

const name = ref(props.category?.name ?? '')
const type = ref(props.category?.type ?? props.defaultType)
const initialIcon = props.category?.icon_url || defaultIcon(type.value)
const icon = ref(initialIcon)
const nameError = ref('')
const saving = ref(false)
const saveError = ref('')
const confirming = ref(false)

const icons = computed(() => ICON_KEYS[type.value])

function changeType(value) {
  type.value = value
  if (!ICON_KEYS[value].includes(icon.value)) icon.value = defaultIcon(value)
}

async function submit(action) {
  saving.value = true
  saveError.value = ''
  try {
    await action()
    emit('saved')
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

async function save() {
  const trimmed = name.value.trim()
  nameError.value = trimmed ? '' : 'Masukkan nama kategori'
  if (!trimmed) {
    await nextTick()
    document.querySelector('dialog [aria-invalid="true"]')?.focus()
    return
  }
  await submit(() => {
    if (!props.category) return api.createCategory({ name: trimmed, type: type.value, icon_url: icon.value })
    // Ikon asli dikirim ulang bila pilihannya tidak diganti.
    const chosen = icon.value === initialIcon ? props.category.icon_url : icon.value
    return api.updateCategory(props.category.id, categoryUpdatePayload(props.category, trimmed, chosen))
  })
}

const remove = () => submit(() => api.deleteCategory(props.category.id))

async function askRemove(value) {
  confirming.value = value
  saveError.value = ''
  await nextTick()
  document.querySelector(value ? '.confirm button' : '.actions .btn-danger')?.focus()
}
</script>

<template>
  <BaseDialog :title="category ? 'Edit Kategori' : 'Tambah Kategori'" :busy="saving" @close="emit('close')">
    <div v-if="confirming" class="confirm">
      <p>Yakin ingin menghapus kategori ini?</p>
      <p class="small">Transaksi lama tetap tersimpan.</p>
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
      <TypeToggle v-if="!category" :model-value="type" @update:model-value="changeType" />

      <div class="field">
        <label for="category-name">Nama Kategori</label>
        <input id="category-name" v-model="name" class="input" :maxlength="NAME_MAX" autocomplete="off"
          placeholder="Contoh: Makanan, Transport, Gaji..." :aria-invalid="Boolean(nameError)"
          aria-describedby="category-name-count" />
        <CharCount id="category-name-count" :value="name" :max="NAME_MAX" />
      </div>
      <p v-if="nameError" class="field-error">{{ nameError }}</p>

      <fieldset class="field">
        <legend>Ikon</legend>
        <div class="tiles five">
          <label v-for="key in icons" :key="key" class="tile square" :class="type === 'INCOME' ? 'is-income' : 'is-expense'">
            <input v-model="icon" type="radio" name="icon" :value="key" :aria-label="categoryIcons[key].name" />
            <CategoryIcon :icon="key" :type="type" />
          </label>
        </div>
      </fieldset>

      <div v-if="saveError" class="error-box" role="alert">
        <AppIcon name="alert" />
        <p>{{ saveError }}</p>
      </div>

      <div class="actions">
        <button v-if="category" type="button" class="btn btn-danger" aria-label="Hapus kategori" @click="askRemove(true)">
          <AppIcon name="trash" />
        </button>
        <button type="submit" class="btn btn-primary grow" :disabled="saving">
          <span v-if="saving" class="spinner small on-color" aria-label="Menyimpan" />
          <span v-else>{{ category ? 'Simpan Perubahan' : 'Tambah Kategori' }}</span>
        </button>
      </div>
    </form>
  </BaseDialog>
</template>
