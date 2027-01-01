<script setup>
import { nextTick } from 'vue'
import { groupAmount } from '../lib/format.js'

const model = defineModel({ type: String, required: true })
defineProps({ error: { type: String, default: '' } })

// Posisi kursor dihitung dari jumlah digit di depannya, bukan dari titik.
function onInput(event) {
  const input = event.target
  const before = input.value.slice(0, input.selectionStart).replace(/[^\d,]/g, '').length
  const value = groupAmount(input.value)
  input.value = value
  model.value = value

  let position = 0
  for (let seen = 0; position < value.length && seen < before; position++) {
    if (value[position] !== '.') seen++
  }
  nextTick(() => input.setSelectionRange(position, position))
}
</script>

<template>
  <div class="field">
    <label for="amount">Nominal</label>
    <div class="affix">
      <span aria-hidden="true">Rp</span>
      <input id="amount" class="input amount-input" inputmode="decimal" autocomplete="off" placeholder="0"
        :value="model" :aria-invalid="Boolean(error)" :aria-describedby="error ? 'amount-error' : undefined"
        @input="onInput" />
    </div>
    <p v-if="error" id="amount-error" class="field-error">{{ error }}</p>
  </div>
</template>
