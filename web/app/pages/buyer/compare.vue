<script setup lang="ts">
definePageMeta({ layout: 'buyer', middleware: 'buyer' })
const route = useRoute()
const { request } = useLumetApi()
const quotes = ref<any[]>([])
onMounted(async () => {
  const ids = String(route.query.ids || '')
  const res = await request<{ comparison: any[] }>('/buyer/compare', { query: { ids } })
  quotes.value = res.comparison ?? []
})
</script>

<template>
  <section class="space-y-4">
    <h1 class="text-2xl font-semibold">Compare Quotes</h1>
    <CompareTable :quotes="quotes" />
  </section>
</template>
