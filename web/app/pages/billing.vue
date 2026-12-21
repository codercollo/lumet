<script setup lang="ts">
const { request } = useLumetApi();
const payload = ref<any>(null);
const errorMsg = ref("");
const plan = ref("starter");
const phone = ref("");

async function load() {
  try {
    payload.value = await request<any>("/billing");
  } catch (e: any) {
    errorMsg.value = e?.message || "Failed to load Subscription Billing";
  }
}

async function checkout() {
  await request("/billing/checkout", {
    method: "POST",
    body: JSON.stringify({ plan: plan.value, phone: phone.value }),
  });
  await load();
}

onMounted(load);
</script>

<template>
  <section class="max-w-6xl mx-auto p-6 space-y-5">
    <h1 class="text-2xl font-semibold">Subscription Billing</h1>
    <form
      class="rounded border bg-white p-4 flex flex-wrap gap-3"
      @submit.prevent="checkout"
    >
      <select v-model="plan" class="border rounded px-3 py-2 text-sm">
        <option value="starter">Starter (KES 3,500)</option>
        <option value="growth">Growth (KES 7,500)</option>
        <option value="network">Network (KES 15,000)</option>
      </select>
      <input
        v-model="phone"
        required
        placeholder="2547XXXXXXXX"
        class="border rounded px-3 py-2 text-sm"
      />
      <button
        type="submit"
        class="rounded bg-black text-white px-4 py-2 text-sm"
      >
        Pay by M-Pesa
      </button>
    </form>

    <p v-if="errorMsg" class="text-sm text-red-600">{ errorMsg }</p>
    <pre
      v-if="payload"
      class="rounded border bg-white p-4 text-xs overflow-x-auto"
    >
{ JSON.stringify(payload, null, 2) }</pre
    >
  </section>
</template>
