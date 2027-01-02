<script setup>
defineProps({
  value: { type: String, required: true },
  max: { type: Number, required: true },
})
</script>

<template>
  <p class="char-count tiny" :class="value.length >= max ? 'field-error' : 'subtle'">
    {{ value.length }}/{{ max }} karakter<span v-if="value.length >= max">, batas tercapai</span>
  </p>
</template>
