// the local stack (dev server or containers) talks to the local api
const API_URL = /(^|\.)localhost$/.test(window.location.hostname)
   ? 'http://api.localhost/api'
   : 'https://api.motivacredito.com/api';

export const send = (route: string, method: 'QUERY' | 'POST', body: object) =>
   fetch(`${API_URL}${route}`, {
      method,
      headers: { 'Content-Type': 'application/json', 'Accept-Language': 'es' },
      body: JSON.stringify(body),
      signal: AbortSignal.timeout(15_000),
   });
