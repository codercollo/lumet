<script setup lang="ts">
definePageMeta({ layout: 'buyer', middleware: 'buyer' })
const { request } = useLumetApi()
const quotes = ref<any[]>([])
onMounted(async () => {
  const res = await request<{ quotes: any[] }>('/buyer/quotes')
  quotes.value = res.quotes ?? []
})
</script>

<template>
  <section class="space-y-4">
    <h1 class="text-2xl font-semibold">Buyer Quote Inbox</h1>
    <div class="space-y-2">
      <div v-for="q in quotes" :key="q.id" class="rounded border bg-white p-4 flex items-center justify-between">
        <NuxtLink :to="`/buyer/quotes/${q.id}`" class="font-medium underline">{{ q.title }}</NuxtLink>
        <span class="text-xs text-gray-500">{{ q.status }}</span>
      </div>
    </div>
  </section>
</template>
