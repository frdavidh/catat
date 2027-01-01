<script setup>
import { TYPES } from '../lib/transaction.js'

// Tombol beraliran radio: Pengeluaran merah, Pemasukan hijau.
const model = defineModel({ type: String, required: true })
defineProps({ label: { type: String, default: 'Jenis' } })
</script>

<template>
  <div class="segmented" role="group" :aria-label="label">
    <button v-for="type in TYPES" :key="type.value" type="button" :aria-pressed="model === type.value"
      :class="type.value === 'INCOME' ? 'is-income' : 'is-expense'" @click="model = type.value">
      {{ type.label }}
    </button>
  </div>
</template>
