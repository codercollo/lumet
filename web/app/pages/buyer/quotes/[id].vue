<script setup lang="ts">
definePageMeta({ layout: 'buyer', middleware: 'buyer' })
const route = useRoute()
const { request } = useLumetApi()
const id = String(route.params.id)
const quote = ref<any>(null)
const sent = ref(false)

onMounted(async () => {
  const res = await request<{ quote: any }>(`/buyer/quotes/${id}`)
  quote.value = res.quote
})

async function respond(payload: { kind: 'accept' | 'changes'; name: string; note: string }) {
  await request(`/buyer/quotes/${id}/response`, { method: 'POST', body: JSON.stringify(payload) })
  sent.value = true
}
</script>

<template>
  <section class="space-y-4">
    <h1 class="text-2xl font-semibold">Quote #{{ id }}</h1>
    <pre v-if="quote" class="rounded border bg-white p-4 text-xs overflow-x-auto">{{ JSON.stringify(quote, null, 2) }}</pre>
    <QuoteResponse v-if="!sent" @submit="respond" />
    <p v-else class="text-sm text-green-700">Response sent.</p>
  </section>
</template>
