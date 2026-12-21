<script setup lang="ts">
defineProps<{
  flightDays: number
  totalPriceKes: number
  weeklyP10: number
  weeklyP50: number
  weeklyP90: number
}>()
</script>

<template>
  <div class="rounded border bg-white p-4 space-y-2">
    <h2 class="font-semibold">Proposal Basket</h2>
    <p class="text-sm">Flight: {{ flightDays }} days · Total: KES {{ totalPriceKes.toLocaleString() }}</p>
    <p class="text-xs text-gray-600">
      Weekly audience range: {{ weeklyP10.toLocaleString() }} – {{ weeklyP90.toLocaleString() }} (p50 {{ weeklyP50.toLocaleString() }})
    </p>
  </div>
</template>
