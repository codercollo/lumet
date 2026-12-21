<template>
  <div class="min-h-screen bg-gray-50 text-gray-900">
    <header class="border-b bg-white px-6 py-4 flex items-center justify-between">
      <span class="font-semibold">Lumet Buyer Workspace</span>
      <nav class="flex gap-4 text-sm">
        <NuxtLink to="/buyer">Quotes</NuxtLink>
        <NuxtLink to="/buyer/compare">Compare</NuxtLink>
        <NuxtLink to="/buyer/briefs">Briefs</NuxtLink>
        <NuxtLink to="/buyer/campaigns">Campaigns</NuxtLink>
      </nav>
    </header>
    <main class="max-w-6xl mx-auto p-6">
      <slot />
    </main>
  </div>
</template>
