<script setup lang="ts">
definePageMeta({ layout: 'buyer', middleware: 'buyer' })
const { request } = useLumetApi()
const availability = ref<{ boards_count: number; operators_count: number } | null>(null)
const briefs = ref<any[]>([])

async function load() {
  const [aRes, bRes] = await Promise.all([
    request<{ availability: { boards_count: number; operators_count: number } }>('/buyer/availability'),
    request<{ briefs: any[] }>('/buyer/briefs'),
  ])
  availability.value = aRes.availability
  briefs.value = bRes.briefs ?? []
}

async function createBrief(payload: any) {
  await request('/buyer/briefs', { method: 'POST', body: JSON.stringify(payload) })
  await load()
}

onMounted(load)
</script>

<template>
  <section class="space-y-6">
    <h1 class="text-2xl font-semibold">Network Briefs</h1>
    <div v-if="availability" class="rounded border bg-white p-4 text-sm">
      Anonymous match: <strong>{{ availability.boards_count }}</strong> boards across
      <strong>{{ availability.operators_count }}</strong> opted-in operators.
    </div>
    <BriefForm show-budget submit-label="Send network brief" @submit="createBrief" />
    <div class="space-y-2">
      <div v-for="b in briefs" :key="b.id" class="rounded border bg-white p-4 flex items-center justify-between text-sm">
        <span class="font-medium">{{ b.title }}</span>
        <span class="text-gray-500">{{ b.status }}</span>
      </div>
    </div>
  </section>
</template>
