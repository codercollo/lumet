<script setup lang="ts">
interface CorridorProgress {
  id: number
  name: string
  calibrated: boolean
  hours_covered: number
  days_covered: number
}
interface CountUpload {
  id: number
  filename: string
  row_count: number
  status: 'flagged' | 'approved' | 'rejected'
  created_at: string
}

const { request } = useLumetApi()
const corridors = ref<CorridorProgress[]>([])
const uploads = ref<CountUpload[]>([])
const selectedCorridorId = ref<number | ''>('')
const fileInput = ref<HTMLInputElement | null>(null)
const statusMsg = ref('')
const errorMsg = ref('')
const uploading = ref(false)

async function load() {
  errorMsg.value = ''
  try {
    const [cRes, uRes] = await Promise.all([
      request<{ corridors: CorridorProgress[] }>('/corridors'),
      request<{ uploads: CountUpload[] }>('/counts/uploads'),
    ])
    corridors.value = cRes.corridors ?? []
    uploads.value = uRes.uploads ?? []
    if (!selectedCorridorId.value && corridors.value.length) {
      selectedCorridorId.value = corridors.value[0]?.id ?? ''
    }
  } catch (e: any) {
    errorMsg.value = e?.message || 'Failed to load count data'
  }
}

async function uploadCsv() {
  const file = fileInput.value?.files?.[0]
  if (!file || !selectedCorridorId.value) return
  uploading.value = true
  statusMsg.value = ''
  errorMsg.value = ''
  try {
    const fd = new FormData()
    fd.append('corridor_id', String(selectedCorridorId.value))
    fd.append('file', file)
    const res = await request<{ upload: CountUpload }>('/counts/uploads', { method: 'POST', body: fd })
    statusMsg.value = `Upload staged with status: ${res.upload?.status ?? 'processed'}`
    await load()
  } catch (e: any) {
    errorMsg.value = e?.message || 'Upload failed'
  } finally {
    uploading.value = false
  }
}

onMounted(load)
</script>

<template>
  <section class="max-w-5xl mx-auto p-6 space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-semibold">Traffic Counts &amp; Calibration</h1>
        <p class="text-sm text-gray-600">Target: at least 12 distinct hours over 2 days per corridor.</p>
      </div>
      <a href="/counts-template.csv" download class="rounded border px-3 py-2 text-sm hover:bg-gray-50">
        Download CSV template
      </a>
    </div>

    <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
      <div v-for="c in corridors" :key="c.id" class="rounded border bg-white p-4 space-y-1">
        <div class="flex items-center justify-between">
          <span class="font-medium">{{ c.name }}</span>
          <span class="text-xs rounded px-2 py-0.5" :class="c.calibrated ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-600'">
            {{ c.calibrated ? 'Calibrated' : 'Pending' }}
          </span>
        </div>
        <p class="text-xs text-gray-600">{{ c.hours_covered }} of 12 hours, {{ c.days_covered }} of 2 days</p>
      </div>
    </div>

    <form class="rounded border bg-white p-4 flex flex-wrap items-end gap-4" @submit.prevent="uploadCsv">
      <label class="space-y-1 text-sm">
        <span class="block text-gray-700">Corridor</span>
        <select v-model="selectedCorridorId" class="border rounded px-3 py-2">
          <option v-for="c in corridors" :key="c.id" :value="c.id">{{ c.name }}</option>
        </select>
      </label>
      <label class="space-y-1 text-sm">
        <span class="block text-gray-700">CSV file</span>
        <input ref="fileInput" type="file" accept=".csv,text/csv" required class="text-sm" />
      </label>
      <button type="submit" :disabled="uploading" class="rounded bg-black text-white px-4 py-2 text-sm disabled:opacity-50">
        {{ uploading ? 'Uploading…' : 'Upload counts' }}
      </button>
    </form>

    <p v-if="statusMsg" class="text-sm text-green-700">{{ statusMsg }}</p>
    <p v-if="errorMsg" class="text-sm text-red-600">{{ errorMsg }}</p>

    <div class="rounded border bg-white overflow-x-auto">
      <table class="w-full text-sm text-left">
        <thead class="border-b bg-gray-50 text-xs uppercase text-gray-500">
          <tr>
            <th class="px-4 py-2">File</th>
            <th class="px-4 py-2">Rows</th>
            <th class="px-4 py-2">Status</th>
            <th class="px-4 py-2">Uploaded</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="u in uploads" :key="u.id" class="border-b last:border-0">
            <td class="px-4 py-2">{{ u.filename }}</td>
            <td class="px-4 py-2">{{ u.row_count }}</td>
            <td class="px-4 py-2">{{ u.status }}</td>
            <td class="px-4 py-2 text-gray-500">{{ u.created_at }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>
