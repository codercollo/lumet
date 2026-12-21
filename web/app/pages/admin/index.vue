<script setup lang="ts">
definePageMeta({ middleware: 'admin' })
interface OperatorRow {
  id: number
  name: string
  slug: string
  plan: string
  structure_limit: number
  active: boolean
}
const { request } = useLumetApi()
const operators = ref<OperatorRow[]>([])
const errorMsg = ref('')

async function load() {
  try {
    const res = await request<{ operators: OperatorRow[] }>('/admin/operators')
    operators.value = res.operators ?? []
  } catch (e: any) {
    errorMsg.value = e?.message || 'Failed to load operators'
  }
}

async function patchOperator(op: OperatorRow, patch: Partial<OperatorRow>) {
  await request(`/admin/operators/${op.id}`, { method: 'PATCH', body: JSON.stringify(patch) })
  await load()
}

onMounted(load)
</script>

<template>
  <section class="max-w-6xl mx-auto p-6 space-y-4">
    <h1 class="text-2xl font-semibold">Admin — Operators</h1>
    <p v-if="errorMsg" class="text-sm text-red-600">{{ errorMsg }}</p>
    <div class="rounded border bg-white overflow-x-auto">
      <table class="w-full text-sm text-left">
        <thead class="border-b bg-gray-50 text-xs uppercase text-gray-500">
          <tr>
            <th class="px-4 py-2">Operator</th>
            <th class="px-4 py-2">Plan</th>
            <th class="px-4 py-2">Limit</th>
            <th class="px-4 py-2">Active</th>
            <th class="px-4 py-2">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="op in operators" :key="op.id" class="border-b last:border-0">
            <td class="px-4 py-2 font-medium">{{ op.name }} <span class="text-gray-400">/{{ op.slug }}</span></td>
            <td class="px-4 py-2">{{ op.plan }}</td>
            <td class="px-4 py-2">{{ op.structure_limit }}</td>
            <td class="px-4 py-2">{{ op.active ? 'Yes' : 'No' }}</td>
            <td class="px-4 py-2">
              <button class="rounded border px-2 py-1 text-xs" @click="patchOperator(op, { active: !op.active })">
                {{ op.active ? 'Suspend' : 'Activate' }}
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>
