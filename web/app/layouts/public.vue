<template>
  <div class="min-h-screen bg-gray-50 text-gray-900">
    <header class="border-b bg-white px-6 py-4 flex items-center justify-between">
      <slot name="brand">
        <span class="font-semibold">Lumet</span>
      </slot>
      <span class="text-xs text-gray-500">Powered by Lumet</span>
    </header>
    <main class="max-w-5xl mx-auto p-6">
      <slot />
    </main>
    <footer class="border-t bg-white px-6 py-4 text-center text-xs text-gray-500 print:hidden">
      Estimated audience ranges only — Powered by Lumet
    </footer>
  </div>
</template>
