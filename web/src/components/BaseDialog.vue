<script setup>
import { onBeforeUnmount, onMounted, ref, useId } from 'vue'
import AppIcon from './AppIcon.vue'

const props = defineProps({
  title: { type: String, required: true },
  // sheet: lembar dari bawah. modal: kotak di tengah.
  variant: { type: String, default: 'sheet' },
  busy: Boolean,
})
const emit = defineEmits(['close'])

// <dialog> bawaan menangani jebakan fokus, Esc, dan pengembalian fokus.
const dialog = ref(null)
const titleId = useId()

onMounted(() => dialog.value.showModal())
onBeforeUnmount(() => dialog.value.close())

function cancel() {
  if (!props.busy) emit('close')
}
</script>

<template>
  <Teleport to="body">
    <!-- Isi dibungkus .dialog-body, jadi klik pada dialog sendiri berarti latar. -->
    <dialog ref="dialog" :class="variant" :aria-labelledby="titleId" @cancel.prevent="cancel"
      @close="emit('close')" @click.self="cancel">
      <div class="dialog-body">
        <template v-if="variant === 'sheet'">
          <div class="handle" aria-hidden="true" />
          <div class="sheet-header">
            <h2 :id="titleId">{{ title }}</h2>
            <button type="button" class="icon-btn" aria-label="Tutup" :disabled="busy" @click="cancel">
              <AppIcon name="close" :size="24" />
            </button>
          </div>
        </template>
        <slot :title-id="titleId" />
      </div>
    </dialog>
  </Teleport>
</template>
