export default defineNuxtRouteMiddleware(() => {
  const config = useRuntimeConfig()
  if (!config.public.devtools) {
    throw createError({ statusCode: 404, statusMessage: 'Not Found' })
  }
})
