<script setup lang="ts">
const route = useRoute()
const { request } = useLumetApi()
const id = String(route.params.id)
const proposal = ref<any>(null)
const shareMsg = ref('')
const errorMsg = ref('')

async function load() {
  try {
    const res = await request<{ proposal: any }>(`/proposals/${id}`)
    proposal.value = res.proposal
  } catch (e: any) {
    errorMsg.value = e?.message || 'Failed to load proposal'
  }
}

async function sendProposal() {
  const res = await request<{ slug?: string }>(`/proposals/${id}/send`, { method: 'POST' })
  if (res.slug) {
    shareMsg.value = `${window.location.origin}/p/${res.slug}`
  }
  await load()
}

async function setStatus(status: 'won' | 'lost' | 'cancelled') {
  await request(`/proposals/${id}/status`, { method: 'PUT', body: JSON.stringify({ status }) })
  await load()
}

const whatsappHref = computed(() => {
  if (!shareMsg.value) return '#'
  return `https://wa.me/?text=${encodeURIComponent(`Quote: ${shareMsg.value}`)}`
})

function copyLink() {
  if (!shareMsg.value) return
  navigator.clipboard?.writeText(shareMsg.value)
}

onMounted(load)
</script>

<template>
  <section class="max-w-4xl mx-auto p-6 space-y-5">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <h1 class="text-2xl font-semibold">Proposal #{{ id }}</h1>
      <div class="flex flex-wrap gap-2">
        <button class="rounded bg-black text-white px-3 py-1.5 text-sm" @click="sendProposal">Send &amp; hold</button>
        <button class="rounded border px-3 py-1.5 text-sm" @click="setStatus('won')">Mark won</button>
        <button class="rounded border px-3 py-1.5 text-sm" @click="setStatus('lost')">Mark lost</button>
        <button class="rounded border px-3 py-1.5 text-sm" @click="setStatus('cancelled')">Cancel</button>
      </div>
    </div>
    <div v-if="shareMsg" class="rounded border bg-white p-4 flex flex-wrap items-center justify-between gap-3 text-sm">
      <span class="font-mono break-all">{{ shareMsg }}</span>
      <div class="flex gap-2">
        <button class="rounded border px-3 py-1" @click="copyLink">Copy link</button>
        <a :href="whatsappHref" target="_blank" rel="noopener" class="rounded border px-3 py-1">WhatsApp</a>
      </div>
    </div>
    <p v-if="errorMsg" class="text-sm text-red-600">{{ errorMsg }}</p>
    <pre v-if="proposal" class="rounded border bg-white p-4 text-xs overflow-x-auto">{{ JSON.stringify(proposal, null, 2) }}</pre>
  </section>
</template>
