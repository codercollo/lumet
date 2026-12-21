<template>
  <div class="min-h-screen bg-neutral-50 text-neutral-900">
    <header class="border-b bg-white px-4 py-3 flex items-center justify-between no-print">
      <NuxtLink to="/" class="font-semibold tracking-tight">Lumet</NuxtLink>
      <nav class="flex gap-4 text-sm">
        <NuxtLink to="/">Map</NuxtLink>
        <NuxtLink to="/structures">Structures</NuxtLink>
      </nav>
    </header>
    <main class="p-4 max-w-7xl mx-auto">
      <slot />
    </main>
  </div>
</template>
