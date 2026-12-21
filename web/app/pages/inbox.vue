<script setup lang="ts">
const { request } = useLumetApi()
const briefs = ref<any[]>([])

async function load() {
  const res = await request<{ briefs: any[] }>('/briefs')
  briefs.value = res.briefs ?? []
}

async function createDraft(id: number) {
  await request(`/briefs/${id}/proposal`, { method: 'POST' })
  await load()
}

async function decline(id: number) {
  await request(`/briefs/${id}/decline`, { method: 'PUT' })
  await load()
}

onMounted(load)
</script>

<template>
  <section class="max-w-5xl mx-auto p-6 space-y-4">
    <h1 class="text-2xl font-semibold">Operator Briefs &amp; Requests Inbox</h1>
    <div v-for="b in briefs" :key="b.id" class="rounded border bg-white p-4 flex flex-wrap items-center justify-between gap-3">
      <div>
        <p class="font-medium">{{ b.title }} <span class="text-xs text-gray-500">({{ b.source }})</span></p>
        <p class="text-xs text-gray-600">{{ b.flight_start }} – {{ b.flight_end }}</p>
      </div>
      <div class="flex gap-2">
        <button class="rounded bg-black text-white px-3 py-1.5 text-xs" @click="createDraft(b.id)">Prefill draft</button>
        <button class="rounded border px-3 py-1.5 text-xs" @click="decline(b.id)">Decline</button>
      </div>
    </div>
  </section>
</template>
