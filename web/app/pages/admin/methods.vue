<script setup lang="ts">
definePageMeta({ middleware: 'admin' })
interface MethodVersion {
  id: number
  label: string
  status: 'draft' | 'active' | 'retired'
  notes?: string
}
const { request } = useLumetApi()
const methods = ref<MethodVersion[]>([])
const label = ref('')
const notes = ref('')

async function load() {
  const res = await request<{ methods: MethodVersion[] }>('/admin/method-versions')
  methods.value = res.methods ?? []
}

async function createDraft() {
  if (!label.value.trim()) return
  await request('/admin/method-versions', {
    method: 'POST',
    body: JSON.stringify({ label: label.value.trim(), notes: notes.value, params: { mc_draws: 1000 } }),
  })
  label.value = ''
  notes.value = ''
  await load()
}

async function validateMethod(id: number) {
  await request(`/admin/method-versions/${id}/validate`, { method: 'POST' })
  await load()
}

async function activateMethod(id: number) {
  await request(`/admin/method-versions/${id}/activate`, { method: 'POST' })
  await load()
}

onMounted(load)
</script>

<template>
  <section class="max-w-5xl mx-auto p-6 space-y-6">
    <h1 class="text-2xl font-semibold">Admin — Calibration Methods</h1>
    <form class="rounded border bg-white p-4 flex flex-wrap gap-3" @submit.prevent="createDraft">
      <input v-model="label" required placeholder="Version label (e.g. v2.1)" class="border rounded px-3 py-2 text-sm" />
      <input v-model="notes" placeholder="Notes" class="flex-1 min-w-48 border rounded px-3 py-2 text-sm" />
      <button type="submit" class="rounded bg-black text-white px-4 py-2 text-sm">Create draft</button>
    </form>
    <div class="space-y-3">
      <div v-for="m in methods" :key="m.id" class="rounded border bg-white p-4 flex flex-wrap items-center justify-between gap-3">
        <div>
          <p class="font-medium">{{ m.label }} <span class="text-xs text-gray-500">({{ m.status }})</span></p>
          <p v-if="m.notes" class="text-xs text-gray-600">{{ m.notes }}</p>
        </div>
        <div class="flex gap-2">
          <button class="rounded border px-3 py-1.5 text-xs" @click="validateMethod(m.id)">Validate</button>
          <button class="rounded bg-black text-white px-3 py-1.5 text-xs" :disabled="m.status === 'active'" @click="activateMethod(m.id)">
            Activate
          </button>
        </div>
      </div>
    </div>
  </section>
</template>
