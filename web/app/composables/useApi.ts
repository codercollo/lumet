export function useApi() {
  const config = useRuntimeConfig()
  const token = useCookie('lumet_token')
  return $fetch.create({
    baseURL: config.public.apiBase,
    headers: token.value ? { Authorization: `Bearer ${token.value}` } : {},
  })
}
