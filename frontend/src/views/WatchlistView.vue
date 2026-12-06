<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import {
  getMovieDetails,
  type MovieDetails,
} from '@/services/movieService'
import {
  getWatchlist,
  removeFromWatchlist,
  watchlistErrorMessage,
  type WatchlistItem,
} from '@/services/watchlistService'

interface WatchlistEntry extends WatchlistItem {
  movie: MovieDetails | null
}

const entries = ref<WatchlistEntry[]>([])
const page = ref(1)
const hasMore = ref(false)
const loading = ref(true)
const errorMessage = ref('')
const actionError = ref('')
const statusMessage = ref('')
const removingId = ref<number | null>(null)

const ratingFormatter = new Intl.NumberFormat('es-CO', {
  minimumFractionDigits: 1,
  maximumFractionDigits: 1,
})

let requestVersion = 0

onBeforeUnmount(() => {
  requestVersion++
})

function posterUrl(movie: MovieDetails | null): string {
  return movie?.poster_path
    ? `https://image.tmdb.org/t/p/w500${movie.poster_path}`
    : ''
}

function ratingLabel(movie: MovieDetails | null): string {
  if (
    !movie ||
    movie.vote_count < 1 ||
    !Number.isFinite(movie.vote_average)
  ) {
    return 'Sin puntuación'
  }

  return `★ ${ratingFormatter.format(movie.vote_average / 2)} / 5`
}

async function loadPage(targetPage = page.value) {
  const currentVersion = ++requestVersion

  loading.value = true
  errorMessage.value = ''

  try {
    const result = await getWatchlist(targetPage)

    if (currentVersion !== requestVersion) return

    const loadedEntries: WatchlistEntry[] = result.items.map((item) => ({
      ...item,
      movie: null,
    }))

    // Load at most four movie details simultaneously.
    for (let start = 0; start < loadedEntries.length; start += 4) {
      if (currentVersion !== requestVersion) return

      const batch = loadedEntries.slice(start, start + 4)

      await Promise.all(
        batch.map(async (entry) => {
          try {
            entry.movie = await getMovieDetails(String(entry.movie_id))
          } catch {
            // Keep saved items visible even if TMDB is unavailable.
            entry.movie = null
          }
        }),
      )
    }

    if (currentVersion !== requestVersion) return

    entries.value = loadedEntries
    page.value = result.page
    hasMore.value = result.has_more
  } catch (error) {
    if (currentVersion !== requestVersion) return

    errorMessage.value =
      error instanceof Error && error.message === 'SESSION_REQUIRED'
        ? watchlistErrorMessage(error)
        : 'No pudimos cargar tu lista. Intenta de nuevo.'
  } finally {
    if (currentVersion === requestVersion) {
      loading.value = false
    }
  }
}

async function removeMovie(entry: WatchlistEntry) {
  if (removingId.value !== null || loading.value) return

  const currentVersion = requestVersion

  removingId.value = entry.movie_id
  actionError.value = ''
  statusMessage.value = ''

  try {
    await removeFromWatchlist(entry.movie_id)

    if (currentVersion !== requestVersion) return

    const title = entry.movie?.title || 'La película'

    statusMessage.value = `${title} se retiró de tu lista.`

    const targetPage =
      entries.value.length === 1 && page.value > 1
        ? page.value - 1
        : page.value

    await loadPage(targetPage)
  } catch (error) {
    if (currentVersion !== requestVersion) return

    actionError.value = watchlistErrorMessage(error)
  } finally {
    removingId.value = null
  }
}

function changePage(targetPage: number) {
  if (
    loading.value ||
    removingId.value !== null ||
    targetPage < 1
  ) {
    return
  }

  actionError.value = ''
  statusMessage.value = ''
  void loadPage(targetPage)
}

onMounted(() => {
  void loadPage()
})
</script>

<template>
  <main class="watchlist-page">
    <nav class="page-navigation" aria-label="Navegación de películas">
      <RouterLink to="/">← Volver a explorar</RouterLink>
    </nav>

    <header class="page-header">
      <div>
        <p class="eyebrow">TU PRÓXIMA FUNCIÓN</p>
        <h1>Mi lista<span>.</span></h1>
        <p class="page-description">
          Historias que quieres descubrir. Guárdalas hoy y vuelve
          cuando sea el momento de darles play.
        </p>
      </div>

      <RouterLink class="explore-button" to="/">
        Explorar películas →
      </RouterLink>
    </header>

    <p v-if="statusMessage" class="success-message" role="status">
      {{ statusMessage }}
    </p>

    <p v-if="actionError" class="error-message" role="alert">
      {{ actionError }}
    </p>

    <section
      v-if="loading"
      class="status-panel"
      role="status"
      aria-live="polite"
    >
      <span class="loading-symbol" aria-hidden="true">✦</span>
      <p>Preparando tus próximas películas…</p>
    </section>

    <section v-else-if="errorMessage" class="status-panel">
      <p class="error-message" role="alert">{{ errorMessage }}</p>
      <button type="button" @click="loadPage()">
        Reintentar
      </button>
    </section>

    <template v-else>
      <section v-if="entries.length === 0" class="status-panel">
        <span class="empty-symbol" aria-hidden="true">＋</span>

        <h2>
          {{ page === 1 ? 'Tu próxima historia te espera' : 'Esta página está vacía' }}
        </h2>

        <p>
          Abre la ficha de una película y pulsa «Quiero verla»
          para guardarla aquí.
        </p>

        <RouterLink class="explore-button" to="/">
          Encontrar una película
        </RouterLink>
      </section>

      <section v-else class="movie-grid" aria-label="Películas guardadas">
        <article
          v-for="entry in entries"
          :key="entry.movie_id"
          class="movie-card"
        >
          <RouterLink
            class="movie-link"
            :to="`/movies/${entry.movie_id}`"
          >
            <div class="poster-container">
              <img
                v-if="posterUrl(entry.movie)"
                :src="posterUrl(entry.movie)"
                :alt="`Póster de ${entry.movie?.title}`"
                loading="lazy"
              />

              <div v-else class="poster-placeholder">
                <span aria-hidden="true">◇</span>
                <span>Póster no disponible</span>
              </div>

              <span class="poster-overlay">Ver película →</span>
            </div>

            <div class="movie-info">
              <p class="movie-year">
                {{ entry.movie?.release_date?.slice(0, 4) || 'Por descubrir' }}
              </p>

              <h2>
                {{ entry.movie?.title || `Película #${entry.movie_id}` }}
              </h2>

              <p class="movie-rating">
                {{ ratingLabel(entry.movie) }}
              </p>
            </div>
          </RouterLink>

          <p v-if="!entry.movie" class="unavailable-message">
            No pudimos cargar la ficha. La película sigue guardada.
          </p>

          <button
            class="remove-button"
            type="button"
            :disabled="removingId !== null"
            :aria-label="`Quitar ${entry.movie?.title || 'película'} de mi lista`"
            @click="removeMovie(entry)"
          >
            {{
              removingId === entry.movie_id
                ? 'Quitando…'
                : 'Quitar de mi lista'
            }}
          </button>
        </article>
      </section>

      <nav
        v-if="page > 1 || hasMore"
        class="pagination"
        aria-label="Páginas de mi lista"
      >
        <button
          type="button"
          :disabled="page === 1 || removingId !== null"
          @click="changePage(page - 1)"
        >
          ← Anterior
        </button>

        <span>Página {{ page }}</span>

        <button
          type="button"
          :disabled="!hasMore || removingId !== null"
          @click="changePage(page + 1)"
        >
          Siguiente →
        </button>
      </nav>
    </template>
  </main>
</template>

<style scoped>
.watchlist-page {
  width: min(calc(100% - 3rem), 1500px);
  margin-inline: auto;
  padding-block: 2rem 4rem;
}

.page-navigation a {
  color: #aeb6c8;
  font-size: 0.85rem;
  text-decoration: none;
}

.page-navigation a:hover {
  color: #ffca65;
}

.page-header {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: flex-end;
  gap: 1.5rem;
  margin-block: 3rem 2.5rem;
}

.eyebrow {
  margin: 0 0 0.8rem;
  color: #ffca65;
  font-size: 0.7rem;
  font-weight: 700;
  letter-spacing: 0.18em;
}

h1 {
  margin: 0;
  color: #faf8f4;
  font-size: clamp(3rem, 6vw, 5rem);
  line-height: 1.05;
  letter-spacing: -0.06em;
}

h1 span {
  color: #ffca65;
}

.page-description {
  max-width: 58ch;
  margin: 1rem 0 0;
  color: #aeb6c8;
  line-height: 1.8;
}

.explore-button {
  display: inline-block;
  padding: 0.85rem 1.1rem;
  border: 1px solid #ffca6544;
  border-radius: 10px;
  background: #ffca6510;
  color: #ffca65;
  font-size: 0.85rem;
  font-weight: 700;
  text-decoration: none;
}

.explore-button:hover {
  background: #ffca6522;
}

.movie-grid {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 1.5rem;
}

.movie-card {
  display: flex;
  flex-direction: column;
  min-width: 0;
  overflow: hidden;
  border: 1px solid #ffffff12;
  border-radius: 16px;
  background: #121620;
}

.movie-link {
  display: block;
  color: inherit;
  text-decoration: none;
}

.poster-container {
  position: relative;
  overflow: hidden;
  aspect-ratio: 2 / 3;
  background: #1a2030;
}

.poster-container img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 180ms ease;
}

.movie-link:hover img {
  transform: scale(1.04);
}

.poster-placeholder {
  display: grid;
  align-content: center;
  justify-items: center;
  gap: 1rem;
  height: 100%;
  padding: 1rem;
  color: #8f9ab0;
  font-size: 0.8rem;
  text-align: center;
}

.poster-placeholder > span:first-child {
  color: #ffca65;
  font-size: 3rem;
}

.poster-overlay {
  position: absolute;
  right: 0;
  bottom: 0;
  left: 0;
  padding: 2.5rem 1rem 1rem;
  background: linear-gradient(transparent, #080b13ed);
  color: #ffca65;
  font-size: 0.85rem;
  font-weight: 700;
}

.movie-info {
  padding: 1rem;
}

.movie-year {
  margin: 0 0 0.4rem;
  color: #8f9ab0;
  font-size: 0.75rem;
}

.movie-info h2 {
  margin: 0;
  color: #f2f3f7;
  font-size: 1rem;
  line-height: 1.5;
  overflow-wrap: anywhere;
}

.movie-rating {
  margin: 0.7rem 0 0;
  color: #ffca65;
  font-size: 0.8rem;
}

.remove-button {
  margin: auto 1rem 1rem;
  padding: 0.65rem;
  border: 1px solid #414b60;
  border-radius: 8px;
  background: transparent;
  color: #b8c1d3;
  font: inherit;
  font-size: 0.75rem;
  cursor: pointer;
}

.remove-button:hover:not(:disabled) {
  border-color: #f2a4a4;
  color: #ffb2b2;
}

button:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.status-panel {
  display: grid;
  justify-items: center;
  gap: 1rem;
  padding: 4rem 1.5rem;
  border: 1px solid #ffffff12;
  border-radius: 18px;
  background: radial-gradient(ellipse at top, #202537, #10131c);
  color: #aeb6c8;
  text-align: center;
}

.status-panel h2,
.status-panel p {
  margin: 0;
}

.status-panel h2 {
  color: #f2f3f7;
}

.empty-symbol,
.loading-symbol {
  color: #ffca65;
  font-size: 3rem;
}

.unavailable-message {
  margin: 0 1rem 1rem;
  color: #aeb6c8;
  font-size: 0.75rem;
  line-height: 1.6;
}

.success-message,
.error-message {
  margin-bottom: 1.5rem;
  line-height: 1.6;
}

.success-message {
  color: #9ee6b8;
}

.error-message {
  color: #ffaaaa;
}

.pagination {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  align-items: center;
  gap: 1rem;
  margin-top: 2.5rem;
  color: #aeb6c8;
  font-size: 0.85rem;
}

.pagination button,
.status-panel button {
  margin: 0;
  padding: 0.7rem 1rem;
  border: 1px solid #414b60;
  border-radius: 8px;
  background: #181e2b;
  color: #f2f3f7;
  font: inherit;
  cursor: pointer;
}

@media (max-width: 1200px) {
  .movie-grid {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
}

@media (max-width: 950px) {
  .movie-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (max-width: 650px) {
  .watchlist-page {
    width: calc(100% - 2rem);
  }

  .page-header {
    margin-top: 2rem;
  }

  .movie-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0.85rem;
  }

  .movie-info {
    padding: 0.8rem;
  }

  .movie-info h2 {
    font-size: 0.9rem;
  }

  .remove-button {
    margin-inline: 0.8rem;
  }
}

@media (prefers-reduced-motion: reduce) {
  .poster-container img {
    transition: none;
  }
}
</style>