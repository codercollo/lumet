<script setup lang="ts">
definePageMeta({ layout: 'buyer', middleware: 'buyer' })
const { request } = useLumetApi()
const campaigns = ref<any[]>([])
const name = ref('')

async function load() {
  const res = await request<{ campaigns: any[] }>('/buyer/campaigns')
  campaigns.value = res.campaigns ?? []
}

async function createCampaign() {
  if (!name.value.trim()) return
  await request('/buyer/campaigns', { method: 'POST', body: JSON.stringify({ name: name.value.trim(), quote_ids: [] }) })
  name.value = ''
  await load()
}

onMounted(load)
</script>

<template>
  <section class="space-y-6">
    <h1 class="text-2xl font-semibold">Campaigns &amp; Exposure Reports</h1>
    <form class="rounded border bg-white p-4 flex gap-3" @submit.prevent="createCampaign">
      <input v-model="name" required placeholder="Campaign name" class="flex-1 border rounded px-3 py-2 text-sm" />
      <button type="submit" class="rounded bg-black text-white px-4 py-2 text-sm">Create campaign</button>
    </form>
    <div class="space-y-2">
      <div v-for="c in campaigns" :key="c.id" class="rounded border bg-white p-4 text-sm font-medium">
        {{ c.name }}
      </div>
    </div>
  </section>
</template>
