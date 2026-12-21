export function useAuth() {
  const token = useCookie('lumet_token', { sameSite: 'strict', secure: true })
  const user = useState<any>('auth_user', () => null)
  return { token, user }
}
