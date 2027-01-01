<script setup>
import { onBeforeUnmount, onMounted, ref, useId } from 'vue'

const props = defineProps({
  title: { type: String, required: true },
  busy: Boolean,
  error: { type: String, default: '' },
})
const emit = defineEmits(['close', 'submit'])

// <dialog> bawaan sudah menangani jebakan fokus, Esc, dan pengembalian fokus.
const dialog = ref(null)
const titleId = useId()

onMounted(() => dialog.value.showModal())
onBeforeUnmount(() => dialog.value.close())

function cancel() {
  if (!props.busy) emit('close')
}
</script>

<template>
  <dialog ref="dialog" :aria-labelledby="titleId" @cancel.prevent="cancel" @close="emit('close')">
    <form novalidate @submit.prevent="emit('submit')">
      <h2 :id="titleId">{{ title }}</h2>
      <p v-if="error" class="error" role="alert">{{ error }}</p>
      <slot />
      <div class="actions">
        <button type="button" :disabled="busy" @click="cancel">Batal</button>
        <button type="submit" class="primary" :disabled="busy">{{ busy ? 'Menyimpan…' : 'Simpan' }}</button>
      </div>
    </form>
  </dialog>
</template>
