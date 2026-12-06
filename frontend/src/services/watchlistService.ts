export interface WatchlistItem {
  movie_id: number
  created_at: string
}

export interface WatchlistPage {
  page: number
  items: WatchlistItem[]
  has_more: boolean
}

interface WatchlistStatus {
  saved: boolean
}

async function request(
  path: string,
  method: 'GET' | 'PUT' | 'DELETE' = 'GET',
): Promise<Response> {
  const response = await fetch(`/api/v1${path}`, {
    method,
    credentials: 'same-origin',
    cache: 'no-store',
    signal: AbortSignal.timeout(15000),
  })

  if (response.status === 401) {
    throw new Error('SESSION_REQUIRED')
  }

  if (!response.ok) {
    throw new Error('WATCHLIST_UNAVAILABLE')
  }

  return response
}

export async function getWatchlist(
  page = 1,
): Promise<WatchlistPage> {
  const response = await request(`/watchlist?page=${page}`)
  return response.json()
}

export async function getWatchlistStatus(
  movieId: number,
): Promise<boolean> {
  const response = await request(`/movies/${movieId}/watchlist/me`)
  const result: WatchlistStatus = await response.json()

  return result.saved
}

export async function saveToWatchlist(movieId: number): Promise<void> {
  await request(`/movies/${movieId}/watchlist/me`, 'PUT')
}

export async function removeFromWatchlist(movieId: number): Promise<void> {
  await request(`/movies/${movieId}/watchlist/me`, 'DELETE')
}

export function watchlistErrorMessage(error: unknown): string {
  if (
    error instanceof Error &&
    error.message === 'SESSION_REQUIRED'
  ) {
    return 'Tu sesión terminó. Sal y vuelve a iniciar sesión.'
  }

  return 'No pudimos actualizar tu lista. Intenta de nuevo.'
}