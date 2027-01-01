<script setup>
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, session, state } from '../client.js'
import AppIcon from '../components/AppIcon.vue'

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
    await router.push({ name: 'home' })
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
  <div class="splash">
    <div class="blob top" aria-hidden="true" />
    <div class="blob bottom" aria-hidden="true" />

    <div class="splash-body">
      <div class="login-brand fade-in">
        <span class="logo"><AppIcon name="check" :size="48" :stroke="2.5" /></span>
        <h1>Catat</h1>
        <p class="muted">Kelola keuanganmu dengan mudah</p>
      </div>

      <div class="card login-card slide-up">
        <div class="login-intro">
          <h2>Selamat Datang</h2>
          <p class="muted small">Masuk untuk mulai mencatat keuanganmu</p>
        </div>

        <div v-if="error || state.notice" class="login-error" role="alert">
          <span class="login-error-icon"><AppIcon name="warning" :size="16" /></span>
          <p>{{ error || state.notice }}</p>
        </div>

        <button type="button" class="google" :disabled="Boolean(busy)" @click="loginGoogle">
          <template v-if="busy === 'google'">
            <span class="spinner small" /><span class="muted">Menghubungkan ke Google...</span>
          </template>
          <template v-else>
            <svg width="20" height="20" viewBox="0 0 24 24" aria-hidden="true">
              <path fill="#4285F4"
                d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z" />
              <path fill="#34A853"
                d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z" />
              <path fill="#FBBC05"
                d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z" />
              <path fill="#EA4335"
                d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z" />
            </svg>
            <span>Masuk dengan Google</span>
          </template>
        </button>

        <template v-if="demoAvailable">
          <button type="button" class="btn btn-secondary block demo" :disabled="Boolean(busy)" @click="loginDemo">
            <span v-if="busy === 'demo'">Menyiapkan…</span>
            <span v-else>{{ hasDemo ? 'Lanjutkan akun demo' : 'Coba akun demo' }}</span>
          </button>
          <p class="subtle tiny demo-note">Akun demo berisi data contoh dan dihapus setelah 24 jam.</p>
        </template>
      </div>
    </div>
  </div>
</template>
