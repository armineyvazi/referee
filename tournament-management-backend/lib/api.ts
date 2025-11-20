const API_URL = "http://localhost:8080"

export async function apiFetch(input: RequestInfo, init?: RequestInit) {
  // Normalize input to URL string
  const url = typeof input === 'string' ? input : input instanceof Request ? input.url : String(input)

  const token = typeof window !== 'undefined' ? localStorage.getItem('adminToken') : null

  const headers = new Headers(init?.headers || {})
  if (token) headers.set('Authorization', `Bearer ${token}`)
  // Default Accept
  if (!headers.has('Accept')) headers.set('Accept', '*/*')

  const finalInit: RequestInit = {
    ...init,
    headers,
  }

  return fetch(url, finalInit)
}
