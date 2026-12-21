<script setup lang="ts">
definePageMeta({ layout: 'public' })
const route = useRoute()
const { request } = useLumetApi()
const slug = String(route.params.slug)
const data = ref<any>(null)
const errorStatus = ref<number | null>(null)
const claimSent = ref(false)
const responseSent = ref(false)

async function load() {
  try {
    data.value = await request<any>(`/public/proposals/${slug}`)
  } catch (e: any) {
    errorStatus.value = e?.status ?? 404
  }
}

async function submitResponse(payload: { kind: 'accept' | 'changes'; name: string; note: string }) {
  await request(`/public/proposals/${slug}/response`, { method: 'POST', body: JSON.stringify(payload) })
  responseSent.value = true
}

async function claimWorkspace() {
  await request(`/public/proposals/${slug}/claim`, { method: 'POST' })
  claimSent.value = true
}

function printQuote() {
  window.print()
}

onMounted(load)
</script>

<template>
  <section class="space-y-6">
    <div v-if="errorStatus === 410" class="rounded border bg-white p-6 text-sm text-gray-700">
      This quote link has expired or been closed.
    </div>
    <div v-else-if="errorStatus" class="rounded border bg-white p-6 text-sm text-gray-700">
      Quote not found.
    </div>
    <template v-else-if="data">
      <div class="flex flex-wrap items-center justify-between gap-3 print:hidden">
        <span class="text-xs uppercase tracking-wide text-gray-500">Phase: {{ data.phase || 'quote' }}</span>
        <div class="flex gap-2">
          <button class="rounded border px-3 py-1.5 text-sm" @click="printQuote">Print / Save PDF</button>
          <button class="rounded border px-3 py-1.5 text-sm" @click="claimWorkspace">Save to free workspace</button>
        </div>
      </div>
      <p v-if="claimSent" class="text-sm text-green-700 print:hidden">
        If an account flow applies, an activation link was sent to the quote's client email.
      </p>
      <QuoteResponse v-if="!responseSent" class="print:hidden" @submit="submitResponse" />
      <p v-else class="text-sm text-green-700 print:hidden">Response recorded and emailed to the rep.</p>
    </template>
  </section>
</template>
