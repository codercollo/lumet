        <script setup lang="ts">
        const { request } = useLumetApi()
        const payload = ref<any>(null)
        const errorMsg = ref('')
        const plan = ref('starter')
        const phone = ref('')

        async function load() {
          try {
            payload.value = await request<any>('/reports')
          } catch (e: any) {
            errorMsg.value = e?.message || 'Failed to load Reports & Exports'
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
            <h1 class="text-2xl font-semibold">Reports & Exports</h1>
            <div class="flex flex-wrap gap-2 text-sm">
  <a href="/v1/export/structures" class="rounded border px-3 py-1.5">Export structures CSV</a>
  <a href="/v1/export/proposals" class="rounded border px-3 py-1.5">Export proposals CSV</a>
  <a href="/v1/export/reservations" class="rounded border px-3 py-1.5">Export reservations CSV</a>
  <a href="/v1/export/report" class="rounded border px-3 py-1.5">Export report CSV</a>
</div>

            <p v-if="errorMsg" class="text-sm text-red-600">{ errorMsg }</p>
            <pre v-if="payload" class="rounded border bg-white p-4 text-xs overflow-x-auto">{ JSON.stringify(payload, null, 2) }</pre>
          </section>
        </template>
