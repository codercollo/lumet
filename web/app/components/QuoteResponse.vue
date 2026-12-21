<script setup lang="ts">
const emit = defineEmits<{
  submit: [payload: { kind: 'accept' | 'changes'; name: string; note: string }]
}>()
const kind = ref<'accept' | 'changes'>('accept')
const name = ref('')
const note = ref('')
</script>

<template>
  <form class="space-y-3 rounded border bg-white p-4" @submit.prevent="emit('submit', { kind, name, note })">
    <h3 class="font-semibold">Respond to Quote</h3>
    <select v-model="kind" class="border rounded px-2 py-1 text-sm">
      <option value="accept">Accept quote</option>
      <option value="changes">Request changes</option>
    </select>
    <input v-model="name" required placeholder="Your name" class="w-full border rounded px-3 py-2 text-sm" />
    <textarea v-model="note" rows="3" placeholder="Optional note" class="w-full border rounded px-3 py-2 text-sm" />
    <button type="submit" class="rounded bg-black text-white px-4 py-2 text-sm">Send response</button>
  </form>
</template>
