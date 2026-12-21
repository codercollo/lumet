<script setup lang="ts">
const router = useRouter()
const { request } = useLumetApi()
const form = reactive({
  title: '',
  client_name: '',
  client_email: '',
  flight_start: '',
  flight_end: '',
  hold_hours: 48,
  notes: '',
})
const errorMsg = ref('')
const saving = ref(false)

async function submit() {
  saving.value = true
  errorMsg.value = ''
  try {
    const res = await request<{ proposal?: { id?: number } }>('/proposals', {
      method: 'POST',
      body: JSON.stringify(form),
    })
    await router.push(res.proposal?.id ? `/proposals/${res.proposal.id}` : '/proposals')
  } catch (e: any) {
    errorMsg.value = e?.message || 'Failed to create proposal'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <section class="max-w-3xl mx-auto p-6 space-y-4">
    <h1 class="text-2xl font-semibold">New Proposal Draft</h1>
    <form class="rounded border bg-white p-5 space-y-4" @submit.prevent="submit">
      <input v-model="form.title" required placeholder="Campaign / proposal title" class="w-full border rounded px-3 py-2 text-sm" />
      <div class="grid sm:grid-cols-2 gap-3">
        <input v-model="form.client_name" required placeholder="Client name" class="border rounded px-3 py-2 text-sm" />
        <input v-model="form.client_email" type="email" placeholder="Client email (required to send)" class="border rounded px-3 py-2 text-sm" />
      </div>
      <div class="grid sm:grid-cols-3 gap-3">
        <input v-model="form.flight_start" type="date" required class="border rounded px-3 py-2 text-sm" />
        <input v-model="form.flight_end" type="date" required class="border rounded px-3 py-2 text-sm" />
        <select v-model.number="form.hold_hours" class="border rounded px-3 py-2 text-sm">
          <option :value="48">48h hold</option>
          <option :value="72">72h hold</option>
        </select>
      </div>
      <textarea v-model="form.notes" rows="3" placeholder="Internal notes (never shown on public link)" class="w-full border rounded px-3 py-2 text-sm" />
      <p v-if="errorMsg" class="text-sm text-red-600">{{ errorMsg }}</p>
      <button type="submit" :disabled="saving" class="rounded bg-black text-white px-4 py-2 text-sm">
        {{ saving ? 'Saving…' : 'Create draft' }}
      </button>
    </form>
  </section>
</template>
