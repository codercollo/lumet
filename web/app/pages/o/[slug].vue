<script setup lang="ts">
definePageMeta({ layout: 'public' })
const route = useRoute()
const { request } = useLumetApi()
const slug = String(route.params.slug)
const op = ref<any>(null)
const sent = ref(false)

async function load() {
  const res = await request<{ operator: any }>(`/public/operators/${slug}`)
  op.value = res.operator
}

async function submitBrief(payload: any) {
  await request(`/public/operators/${slug}/requests`, { method: 'POST', body: JSON.stringify(payload) })
  sent.value = true
}

onMounted(load)
</script>

<template>
  <section class="space-y-6">
    <h1 class="text-2xl font-semibold">{{ op?.name || slug }} — Available Boards</h1>
    <BriefForm show-budget submit-label="Request quote" @submit="submitBrief" />
    <p v-if="sent" class="text-sm text-green-700">Request sent to the operator.</p>
  </section>
</template>
