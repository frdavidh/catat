<script setup>
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, session, state } from '../client.js'

const router = useRouter()
const busy = ref('')
const error = ref('')
const demoAvailable = ref(true)
const hasDemo = ref(Boolean(session.cachedDemo()))

// Tombol kembali dari halaman Google bisa memulihkan halaman dalam keadaan sibuk.
const reset = () => (busy.value = '')
onMounted(() => window.addEventListener('pageshow', reset))
onBeforeUnmount(() => window.removeEventListener('pageshow', reset))

function start(action) {
  busy.value = action
  error.value = ''
  state.notice = ''
}

async function loginGoogle() {
  start('google')
  try {
    const { auth_url: authUrl } = await api.googleLogin()
    session.beginOAuth()
    window.location.assign(authUrl)
  } catch (err) {
    error.value = err.message
    busy.value = ''
  }
}

async function loginDemo() {
  start('demo')
  try {
    if (!session.resumeDemo()) session.loginDemo(await api.createDemo())
    await router.push({ name: 'dashboard' })
  } catch (err) {
    if (err.status === 404) {
      demoAvailable.value = false
      error.value = 'Mode demo tidak tersedia.'
    } else {
      error.value = err.message
    }
    busy.value = ''
  }
}
</script>

<template>
  <section class="login panel">
    <h1>Masuk ke Catat</h1>
    <p class="muted">Catat pemasukan dan pengeluaran pribadi.</p>

    <p v-if="error" class="error" role="alert">{{ error }}</p>

    <button type="button" class="primary" :disabled="Boolean(busy)" @click="loginGoogle">
      {{ busy === 'google' ? 'Mengalihkan…' : 'Masuk dengan Google' }}
    </button>
    <button v-if="demoAvailable" type="button" :disabled="Boolean(busy)" @click="loginDemo">
      {{ busy === 'demo' ? 'Menyiapkan…' : hasDemo ? 'Lanjutkan akun demo' : 'Coba akun demo' }}
    </button>
    <p v-if="demoAvailable" class="muted small">Akun demo berisi data contoh dan dihapus setelah 24 jam.</p>
  </section>
</template>
