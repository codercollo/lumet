export default defineNuxtRouteMiddleware(() => {
  const token = useCookie('lumet_token')
  if (!token.value) {
    return navigateTo('/login')
  }
})
