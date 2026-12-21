<script setup lang="ts">
const { request } = useLumetApi()
const payload = ref<any>(null)
const errorMsg = ref('')
const plan = ref('starter')
const phone = ref('')

async function load() {
  try {
    payload.value = await request<any>('/operator')
  } catch (e: any) {
    errorMsg.value = e?.message || 'Failed to load Operator Settings'
  }
}

async function checkout() {
  await request('/billing/checkout', {
    method: 'POST',
    body: JSON.stringify({ plan: plan.value, phone: phone.value }),
  })
  await load()
}

onMounted(load)
</script>

<template>
  <section class="max-w-6xl mx-auto p-6 space-y-5">
    <h1 class="text-2xl font-semibold">Operator Settings</h1>

    <p v-if="errorMsg" class="text-sm text-red-600">{ errorMsg }</p>
    <pre v-if="payload" class="rounded border bg-white p-4 text-xs overflow-x-auto">{ JSON.stringify(payload, null, 2) }</pre>
  </section>
</template>
