<script setup lang="ts">
definePageMeta({ middleware: 'devonly' })
const { request } = useLumetApi()
const payments = ref<any[]>([])
const operatorId = ref<number>(1)
const days = ref<number>(35)

async function load() {
  const res = await request<{ payments: any[] }>('/dev/payments')
  payments.value = res.payments ?? []
}

async function simulate(id: number, outcome: 'success' | 'failed' | 'cancelled') {
  await request(`/dev/payments/${id}/simulate`, { method: 'POST', body: JSON.stringify({ outcome }) })
  await load()
}

async function advance() {
  await request(`/dev/subscriptions/${operatorId.value}/advance`, {
    method: 'POST',
    body: JSON.stringify({ days: days.value }),
  })
}

onMounted(load)
</script>

<template>
  <section class="max-w-4xl mx-auto p-6 space-y-6">
    <h1 class="text-2xl font-semibold">Devtools — Billing Simulation</h1>
    <form class="rounded border bg-white p-4 flex flex-wrap gap-3" @submit.prevent="advance">
      <input v-model.number="operatorId" type="number" min="1" class="border rounded px-3 py-2 text-sm w-32" />
      <input v-model.number="days" type="number" class="border rounded px-3 py-2 text-sm w-32" />
      <button type="submit" class="rounded bg-black text-white px-4 py-2 text-sm">Advance subscription</button>
    </form>
    <div class="space-y-2">
      <div v-for="p in payments" :key="p.id" class="rounded border bg-white p-4 flex items-center justify-between text-sm">
        <span>#{{ p.id }} — {{ p.reference }} ({{ p.status }})</span>
        <div class="flex gap-2">
          <button class="rounded border px-2 py-1 text-xs" @click="simulate(p.id, 'success')">Success</button>
          <button class="rounded border px-2 py-1 text-xs" @click="simulate(p.id, 'failed')">Fail</button>
          <button class="rounded border px-2 py-1 text-xs" @click="simulate(p.id, 'cancelled')">Cancel</button>
        </div>
      </div>
    </div>
  </section>
</template>
