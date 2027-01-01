<script setup>
import { computed } from 'vue'
import { formatRupiah, shortDayLabel } from '../lib/format.js'
import { categoryName, transactionTitle } from '../lib/transaction.js'
import AppIcon from './AppIcon.vue'

const props = defineProps({
  transaction: { type: Object, required: true },
  names: { type: Map, required: true },
  // Elemen pembungkus: 'button' bila bisa diklik untuk diubah.
  as: { type: String, default: 'div' },
})

const income = computed(() => props.transaction.type === 'INCOME')
</script>

<template>
  <component :is="as" class="list-item" :type="as === 'button' ? 'button' : undefined">
    <span class="badge-icon" :class="income ? 'is-income' : 'is-expense'">
      <AppIcon :name="income ? 'up' : 'down'" />
    </span>
    <span class="item-details">
      <span class="item-title">{{ transactionTitle(transaction) }}</span>
      <span class="item-sub">
        {{ categoryName(transaction, names) }} • {{ shortDayLabel(transaction.transaction_date) }}
      </span>
    </span>
    <span class="item-amount" :class="income ? 'amount-income' : 'amount-expense'">
      <span class="visually-hidden">{{ income ? 'Pemasukan' : 'Pengeluaran' }}</span>
      {{ income ? '+' : '-' }}{{ formatRupiah(transaction.amount) }}
    </span>
  </component>
</template>
