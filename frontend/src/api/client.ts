async function request<T>(url: string, options: RequestInit = {}, token?: string): Promise<T> {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(options.headers as Record<string, string> || {}),
  };
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }
  const res = await fetch(url, { ...options, headers });
  const json = await res.json();
  if (!res.ok || !json.success) {
    throw new Error(json.error || `Request failed with status ${res.status}`);
  }
  return json.data as T;
}

export const customerApi = {
  register: (body: { fullName: string; email: string; password: string; phone: string }) =>
    request<{ customer: any; token: string }>('/api/customer/auth/register', { method: 'POST', body: JSON.stringify(body) }),
  login: (body: { email: string; password: string }) =>
    request<{ customer: any; token: string }>('/api/customer/auth/login', { method: 'POST', body: JSON.stringify(body) }),
  getLands: () => request<{ lands: any[]; source: string }>('/api/customer/lands'),
  getCustomers: () => request<any[]>('/api/customer/customers'),
  getMyTokens: (token: string) => request<{ tokens: any[]; source: string }>('/api/customer/tokens/my', {}, token),
  getMyTransfers: (token: string) => request<any[]>('/api/customer/transfers/my', {}, token),
  initiateTransfer: (token: string, body: { landId: string; fromOwnerId?: string; toOwnerId?: string; tokenAmount: number; requestType: 'BUY' | 'SELL' }) =>
    request<any>('/api/customer/transfers/initiate', { method: 'POST', body: JSON.stringify(body) }, token),
  listForSale: (token: string, landId: string, body: { tokenAmount: number; pricePerToken: number }) =>
    request<any>(`/api/customer/lands/${landId}/sell`, { method: 'POST', body: JSON.stringify(body) }, token),
  getWallet: (token: string) => request<any>('/api/customer/wallet', {}, token),
  getWalletTransactions: (token: string) => request<any[]>('/api/customer/wallet/transactions', {}, token),
  depositWallet: (token: string, body: { amount: number; remarks?: string }) =>
    request<any>('/api/customer/wallet/deposit', { method: 'POST', body: JSON.stringify(body) }, token),
  withdrawWallet: (token: string, body: { amount: number; remarks?: string }) =>
    request<any>('/api/customer/wallet/withdraw', { method: 'POST', body: JSON.stringify(body) }, token),
};

export const stateApi = {
  login: (body: { email: string; password: string }) =>
    request<{ admin: any; token: string }>('/api/state/auth/login', { method: 'POST', body: JSON.stringify(body) }),
  createLand: (token: string, body: any) =>
    request<any>('/api/state/lands', { method: 'POST', body: JSON.stringify(body) }, token),
  getLands: (token: string) => request<any[]>('/api/state/lands', {}, token),
  getTransfers: (token: string) => request<any[]>('/api/state/transfers', {}, token),
  approveTransfer: (token: string, id: string, remarks: string) =>
    request<any>(`/api/state/transfers/${id}/approve`, { method: 'POST', body: JSON.stringify({ remarks }) }, token),
  rejectTransfer: (token: string, id: string, remarks: string) =>
    request<any>(`/api/state/transfers/${id}/reject`, { method: 'POST', body: JSON.stringify({ remarks }) }, token),
};

export const operatorApi = {
  login: (body: { email: string; password: string }) =>
    request<{ admin: any; token: string }>('/api/operator/auth/login', { method: 'POST', body: JSON.stringify(body) }),
  getLands: (token: string) => request<any[]>('/api/operator/lands', {}, token),
  getTransfers: (token: string) => request<any[]>('/api/operator/transfers', {}, token),
  executeTransfer: (token: string, id: string, remarks: string) =>
    request<any>(`/api/operator/transfers/${id}/execute`, { method: 'POST', body: JSON.stringify({ remarks }) }, token),
  rejectTransfer: (token: string, id: string, remarks: string) =>
    request<any>(`/api/operator/transfers/${id}/reject`, { method: 'POST', body: JSON.stringify({ remarks }) }, token),
  verifyLand: (token: string, landId: string, remarks: string) =>
    request<any>(`/api/operator/lands/${landId}/verify`, { method: 'POST', body: JSON.stringify({ remarks }) }, token),
  attemptCreateLand: (token: string) =>
    request<any>('/api/operator/lands/create-attempt', { method: 'POST' }, token),
  getEvents: (token: string) => request<any[]>('/api/operator/events', {}, token),
};
