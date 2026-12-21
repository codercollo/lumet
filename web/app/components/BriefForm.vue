<script setup lang="ts">
defineProps<{ showBudget?: boolean; submitLabel?: string }>()
const emit = defineEmits<{
  submit: [payload: { title: string; flight_start: string; flight_end: string; budget_kes?: number; notes: string; website?: string }]
}>()
const title = ref('')
const flight_start = ref('')
const flight_end = ref('')
const budget_kes = ref<number | undefined>(undefined)
const notes = ref('')
const website = ref('')
</script>

<template>
  <form class="rounded border bg-white p-4 space-y-3" @submit.prevent="emit('submit', { title, flight_start, flight_end, budget_kes, notes, website })">
    <input v-model="title" required placeholder="Brief / campaign title" class="w-full border rounded px-3 py-2 text-sm" />
    <div class="grid sm:grid-cols-2 gap-3">
      <input v-model="flight_start" type="date" required class="border rounded px-3 py-2 text-sm" />
      <input v-model="flight_end" type="date" required class="border rounded px-3 py-2 text-sm" />
    </div>
    <input v-if="showBudget" v-model.number="budget_kes" type="number" min="0" placeholder="Budget (KES)" class="w-full border rounded px-3 py-2 text-sm" />
    <textarea v-model="notes" rows="3" placeholder="Requirements or notes" class="w-full border rounded px-3 py-2 text-sm" />
    <input v-model="website" type="text" tabindex="-1" autocomplete="off" class="hidden" aria-hidden="true" />
    <button type="submit" class="rounded bg-black text-white px-4 py-2 text-sm">{{ submitLabel || 'Submit brief' }}</button>
  </form>
</template>
