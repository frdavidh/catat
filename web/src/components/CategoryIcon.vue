<script setup>
import { computed } from 'vue'
import { categoryIcons } from '../lib/categoryIcons.js'

const props = defineProps({
  icon: { type: String, default: 'default' },
  type: { type: String, default: 'EXPENSE' },
})

const data = computed(() => categoryIcons[props.icon] ?? categoryIcons.default)
</script>

<template>
  <svg width="20" height="20" :viewBox="data.viewBox" fill="currentColor" aria-hidden="true"
    :class="type === 'INCOME' ? 'tone-income' : 'tone-expense'">
    <path v-if="data.stroke" :d="data.path" fill="none" stroke="currentColor" stroke-width="2"
      stroke-linecap="round" stroke-linejoin="round" />
    <path v-else :d="data.path" />
  </svg>
</template>
