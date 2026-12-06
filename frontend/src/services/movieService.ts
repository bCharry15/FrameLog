export interface Movie {
  id: number
  title: string
  overview: string
  poster_path: string | null
  release_date: string
  vote_average: number
  vote_count: number
  backdrop_path?: string | null
}

export interface MoviePage {
  page: number
  results: Movie[]
  total_pages: number
  total_results: number
}

export interface Genre {
  id: number
  name: string
}

export interface MovieDetails extends Movie {
  original_title: string
  tagline: string
  runtime: number | null
  genres: Genre[]
  backdrop_path: string | null
}

export type MovieSort = 'popular' | 'rating' | 'recent'

export interface MovieFilters {
  genre?: number
  sort?: MovieSort
}

function validatePage(page: number) {
  if (!Number.isInteger(page) || page < 1 || page > 500) {
    throw new Error('INVALID_PAGE')
  }
}

export async function getMovies(
  page = 1,
  filters: MovieFilters = {},
): Promise<MoviePage> {
  validatePage(page)

  const params = new URLSearchParams({
    page: String(page),
    sort: filters.sort ?? 'popular',
  })

  if (filters.genre !== undefined && filters.genre !== 0) {
    if (
      !Number.isInteger(filters.genre) ||
      filters.genre < 1 ||
      filters.genre > 2147483647
    ) {
      throw new Error('INVALID_GENRE')
    }

    params.set('genre', String(filters.genre))
  }

  const response = await fetch(`/api/v1/movies?${params}`, {
    signal: AbortSignal.timeout(10000),
  })

  if (!response.ok) {
    throw new Error('MOVIES_REQUEST_FAILED')
  }

  return response.json()
}

export async function getGenres(): Promise<Genre[]> {
  const response = await fetch('/api/v1/genres', {
    signal: AbortSignal.timeout(10000),
  })

  if (!response.ok) {
    throw new Error('GENRES_REQUEST_FAILED')
  }

  return response.json()
}

export async function searchMovies(
  query: string,
  page = 1,
): Promise<MoviePage> {
  validatePage(page)

  const trimmedQuery = query.trim()
  const queryLength = Array.from(trimmedQuery).length

  if (queryLength < 2 || queryLength > 120) {
    throw new Error('INVALID_SEARCH_QUERY')
  }

  const params = new URLSearchParams({
    q: trimmedQuery,
    page: String(page),
  })

  const response = await fetch(`/api/v1/movies/search?${params}`, {
    signal: AbortSignal.timeout(10000),
  })

  if (!response.ok) {
    throw new Error('MOVIE_SEARCH_FAILED')
  }

  return response.json()
}

export async function getMovieDetails(id: string): Promise<MovieDetails> {
  const numericId = Number(id)

  if (
    !/^\d+$/.test(id) ||
    !Number.isSafeInteger(numericId) ||
    numericId <= 0
  ) {
    throw new Error('INVALID_MOVIE_ID')
  }

  const response = await fetch(`/api/v1/movies/${id}`, {
    signal: AbortSignal.timeout(10000),
  })

  if (response.status === 404) {
    throw new Error('MOVIE_NOT_FOUND')
  }

  if (!response.ok) {
    throw new Error('MOVIE_REQUEST_FAILED')
  }

  return response.json()
}