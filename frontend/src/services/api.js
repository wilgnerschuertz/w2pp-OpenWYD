const baseURL = import.meta.env.VITE_API_BASE_URL || '/api'

async function request(path, options = {}) {
  const response = await fetch(`${baseURL}${path}`, {
    credentials: 'include',
    headers: { 'content-type': 'application/json', ...options.headers },
    ...options,
  })
  if (response.status === 204) return null
  const body = await response.json()
  if (!response.ok) throw new Error(body.error || 'A operação não pôde ser concluída.')
  return body
}

export const api = {
  session: () => request('/auth/session'),
  login: (name, password) => request('/auth/login', { method: 'POST', body: JSON.stringify({ name, password }) }),
  register: (name, password, email) => request('/auth/register', { method: 'POST', body: JSON.stringify({ name, password, email }) }),
  logout: () => request('/auth/logout', { method: 'POST' }),
  characters: () => request('/characters'),
  ranking: () => request('/ranking'),
  status: () => request('/status'),
  adminMobs: () => request('/admin/mobs'),
  adminMob: (template) => request(`/admin/mobs/${encodeURIComponent(template)}`),
  saveAdminMob: (template, stat) => request(`/admin/mobs/${encodeURIComponent(template)}`, { method: 'PUT', body: JSON.stringify(stat) }),
  adminDrops: (query = '') => request(`/admin/drops?q=${encodeURIComponent(query)}`),
  adminNpcs: () => request('/admin/npcs'),
  adminNpc: (npcId) => request(`/admin/npcs/${npcId}`),
  saveAdminNpcShop: (npcId, items) => request(`/admin/npcs/${npcId}/shop`, { method: 'PUT', body: JSON.stringify({ items }) }),
  saveAdminItemPrice: (itemIndex, price) => request(`/admin/item-prices/${itemIndex}`, { method: 'PUT', body: JSON.stringify({ price }) }),
  adminItemPrices: () => request('/admin/item-prices'),
  adminItemCatalog: () => request('/admin/item-catalog'),
  adminAccounts: (query = '') => request(`/admin/accounts?q=${encodeURIComponent(query)}`),
  adminAccountAction: (accountId, action) => request(`/admin/accounts/${accountId}/moderation`, { method: 'POST', body: JSON.stringify({ action }) }),
}
