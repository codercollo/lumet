<script setup lang="ts">
interface ProposalSummary {
  id: number
  title: string
  client_name: string
  status: string
  flight_start: string
  flight_end: string
}
const { request } = useLumetApi()
const proposals = ref<ProposalSummary[]>([])
const statusFilter = ref('')
const q = ref('')

async function load() {
  const res = await request<{ proposals: ProposalSummary[] }>('/proposals', {
    query: { status: statusFilter.value || undefined, q: q.value || undefined },
  })
  proposals.value = res.proposals ?? []
}

onMounted(load)
</script>

<template>
  <section class="max-w-6xl mx-auto p-6 space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <h1 class="text-2xl font-semibold">Proposals</h1>
      <NuxtLink to="/proposals/new" class="rounded bg-black text-white px-4 py-2 text-sm">New proposal</NuxtLink>
    </div>
    <div class="flex flex-wrap gap-3">
      <input v-model="q" placeholder="Search client or title" class="border rounded px-3 py-2 text-sm" @input="load" />
      <select v-model="statusFilter" class="border rounded px-3 py-2 text-sm" @change="load">
        <option value="">All statuses</option>
        <option value="draft">Draft</option>
        <option value="sent">Sent</option>
        <option value="won">Won</option>
        <option value="lost">Lost</option>
        <option value="cancelled">Cancelled</option>
      </select>
    </div>
    <div class="rounded border bg-white overflow-x-auto">
      <table class="w-full text-sm text-left">
        <thead class="border-b bg-gray-50 text-xs uppercase text-gray-500">
          <tr>
            <th class="px-4 py-2">Title</th>
            <th class="px-4 py-2">Client</th>
            <th class="px-4 py-2">Flight</th>
            <th class="px-4 py-2">Status</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="p in proposals" :key="p.id" class="border-b last:border-0">
            <td class="px-4 py-2 font-medium">
              <NuxtLink :to="`/proposals/${p.id}`" class="underline">{{ p.title }}</NuxtLink>
            </td>
            <td class="px-4 py-2">{{ p.client_name }}</td>
            <td class="px-4 py-2">{{ p.flight_start }} – {{ p.flight_end }}</td>
            <td class="px-4 py-2">{{ p.status }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>
