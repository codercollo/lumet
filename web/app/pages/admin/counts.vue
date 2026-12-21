<script setup lang="ts">
definePageMeta({ middleware: 'admin' })
interface FlaggedUpload {
  id: number
  filename: string
  status: string
  row_count: number
  review_note?: string
}
const { request } = useLumetApi()
const uploads = ref<FlaggedUpload[]>([])
const notes = reactive<Record<number, string>>({})

async function load() {
  const res = await request<{ uploads: FlaggedUpload[] }>('/admin/count-uploads', { query: { status: 'flagged' } })
  uploads.value = res.uploads ?? []
}

async function review(id: number, decision: 'approve' | 'reject') {
  await request(`/admin/count-uploads/${id}/review`, {
    method: 'PUT',
    body: JSON.stringify({ decision, note: notes[id] || '' }),
  })
  await load()
}

onMounted(load)
</script>

<template>
  <section class="max-w-5xl mx-auto p-6 space-y-4">
    <h1 class="text-2xl font-semibold">Admin — Flagged Count Uploads</h1>
    <div v-if="uploads.length === 0" class="rounded border bg-white p-6 text-sm text-gray-500">
      No flagged uploads waiting for review.
    </div>
    <div v-for="u in uploads" :key="u.id" class="rounded border bg-white p-4 space-y-3">
      <div class="flex items-center justify-between">
        <span class="font-medium">{{ u.filename }} ({{ u.row_count }} rows)</span>
        <span class="text-xs rounded bg-amber-100 text-amber-800 px-2 py-0.5">{{ u.status }}</span>
      </div>
      <input v-model="notes[u.id]" placeholder="Review note" class="w-full border rounded px-3 py-1.5 text-sm" />
      <div class="flex gap-2">
        <button class="rounded bg-black text-white px-3 py-1.5 text-xs" @click="review(u.id, 'approve')">Approve</button>
        <button class="rounded border px-3 py-1.5 text-xs" @click="review(u.id, 'reject')">Reject</button>
      </div>
    </div>
  </section>
</template>
