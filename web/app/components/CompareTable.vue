<script setup lang="ts">
defineProps<{
  quotes: Array<{
    id: number
    title: string
    total_kes: number
    blended_cpm_low?: number
    blended_cpm_high?: number
    calibrated: boolean
  }>
}>()
</script>

<template>
  <div class="rounded border bg-white overflow-x-auto">
    <table class="w-full text-sm text-left">
      <thead class="border-b bg-gray-50 text-xs uppercase text-gray-500">
        <tr>
          <th class="px-4 py-2">Quote</th>
          <th class="px-4 py-2">Total (KES)</th>
          <th class="px-4 py-2">Blended CPM</th>
          <th class="px-4 py-2">Calibration</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="q in quotes" :key="q.id" class="border-b last:border-0">
          <td class="px-4 py-2 font-medium">{{ q.title }}</td>
          <td class="px-4 py-2">{{ q.total_kes.toLocaleString() }}</td>
          <td class="px-4 py-2">
            {{ q.blended_cpm_low != null && q.blended_cpm_high != null ? `${q.blended_cpm_low.toFixed(0)} – ${q.blended_cpm_high.toFixed(0)}` : '—' }}
          </td>
          <td class="px-4 py-2">{{ q.calibrated ? 'Calibrated' : 'Not calibrated' }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
