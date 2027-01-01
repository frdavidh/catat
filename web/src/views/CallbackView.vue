<script setup>
import { state } from '../client.js'
import AppIcon from '../components/AppIcon.vue'

// Keberhasilan diproses langsung di main.js, jadi halaman ini hanya untuk kegagalan.
const message = state.callbackError
</script>

<template>
  <div class="splash">
    <div class="blob top" aria-hidden="true" />
    <div class="blob bottom" aria-hidden="true" />

    <div class="splash-body">
      <div class="card callback-card fade-in">
        <span class="callback-icon"><AppIcon name="warning" :size="40" /></span>
        <h1>Login Gagal</h1>
        <p class="muted" role="alert">{{ message }}</p>
        <RouterLink to="/masuk" class="btn btn-primary block">
          <AppIcon name="back" />Kembali ke Login
        </RouterLink>
      </div>
    </div>
  </div>
</template>
