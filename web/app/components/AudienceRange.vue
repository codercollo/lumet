<script setup lang="ts">
const props = defineProps<{
  calibrated: boolean
  weeklyP10?: number | null
  weeklyP50?: number | null
  weeklyP90?: number | null
  cpmLow?: number | null
  cpmHigh?: number | null
  plainWords?: boolean
}>()

const fmt = (n?: number | null) => (typeof n === 'number' ? n.toLocaleString() : '—')
</script>

<template>
  <div class="space-y-1 text-sm">
    <template v-if="!calibrated">
      <span class="inline-flex items-center rounded bg-gray-100 px-2 py-0.5 text-xs text-gray-600">
        Not calibrated
      </span>
    </template>
    <template v-else>
      <p v-if="plainWords" class="text-gray-800">
        About {{ fmt(weeklyP10) }} to {{ fmt(weeklyP90) }} people pass each week, estimated.
      </p>
      <p v-else class="font-medium text-gray-900">
        {{ fmt(weeklyP10) }} – {{ fmt(weeklyP90) }} <span class="text-xs text-gray-500">(p50 {{ fmt(weeklyP50) }})</span>
      </p>
      <p v-if="cpmLow != null && cpmHigh != null" class="text-xs text-gray-500">
        CPM: KES {{ cpmLow.toFixed(0) }} – {{ cpmHigh.toFixed(0) }}
      </p>
    </template>
  </div>
</template>
