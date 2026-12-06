<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import MovieReviews from '@/components/MovieReviews.vue'
import MovieTrailer from '@/components/MovieTrailer.vue'
import WatchlistButton from '@/components/WatchlistButton.vue'
import MovieProviders from '@/components/MovieProviders.vue'
import {
  getMovieDetails,
  type MovieDetails,
} from '@/services/movieService'

const route = useRoute()

const movie = ref<MovieDetails | null>(null)
const loading = ref(true)
const errorMessage = ref('')
const retryVersion = ref(0)

const ratingFormatter = new Intl.NumberFormat('es-CO', {
  minimumFractionDigits: 1,
  maximumFractionDigits: 1,
})

const countFormatter = new Intl.NumberFormat('es-CO')

const movieYear = computed(
  () => movie.value?.release_date?.slice(0, 4) || '',
)

const runtimeLabel = computed(() => {
  const minutes = movie.value?.runtime

  if (!minutes || minutes < 1) return ''

  const hours = Math.floor(minutes / 60)
  const remainder = minutes % 60

  if (hours === 0) return `${remainder} min`

  return remainder === 0
    ? `${hours} h`
    : `${hours} h ${remainder} min`
})

const movieMetadata = computed(() =>
  [movieYear.value, runtimeLabel.value].filter(Boolean).join(' · '),
)

const posterUrl = computed(() => {
  const path = movie.value?.poster_path

  return path
    ? `https://image.tmdb.org/t/p/w500${path}`
    : ''
})

const tmdbRating = computed(() => {
  const currentMovie = movie.value

  if (
    !currentMovie ||
    currentMovie.vote_count <= 0 ||
    !Number.isFinite(currentMovie.vote_average)
  ) {
    return null
  }

  return ratingFormatter.format(currentMovie.vote_average / 2)
})

watch(
  () => [route.params.id, retryVersion.value] as const,
  async ([routeId], _previous, onCleanup) => {
    let active = true

    onCleanup(() => {
      active = false
    })

    movie.value = null
    loading.value = true
    errorMessage.value = ''

    try {
      if (
        typeof routeId !== 'string' ||
        !/^[1-9]\d*$/.test(routeId)
      ) {
        errorMessage.value = 'La película no se encontró.'
        return
      }

      const details = await getMovieDetails(routeId)

      if (active) {
        movie.value = details
      }
    } catch (error) {
      if (!active) return

      errorMessage.value =
        error instanceof Error &&
        error.message === 'MOVIE_NOT_FOUND'
          ? 'La película no se encontró.'
          : 'No se pudo cargar la película. Intenta de nuevo.'
    } finally {
      if (active) {
        loading.value = false
      }
    }
  },
  { immediate: true },
)
</script>

<template>
  <main class="movie-details">
    <RouterLink class="back-link" to="/">
      ← Volver a explorar
    </RouterLink>

    <div v-if="loading" class="status-panel" role="status">
      Preparando la ficha de la película…
    </div>

    <div v-else-if="errorMessage" class="status-panel">
      <p class="error-message" role="alert">
        {{ errorMessage }}
      </p>

      <button type="button" @click="retryVersion++">
        Reintentar
      </button>
    </div>

    <article v-else-if="movie" class="movie-layout">
      <aside class="poster-column" aria-label="Póster de la película">
        <img
          v-if="posterUrl"
          class="movie-poster"
          :src="posterUrl"
          :alt="`Póster de ${movie.title}`"
          fetchpriority="high"
        />

        <div v-else class="movie-poster poster-placeholder">
          <span aria-hidden="true">◇</span>
          <span>Sin póster disponible</span>
        </div>

        <p class="poster-caption">Cada película deja una historia.</p>
      </aside>

      <div class="movie-content">
        <header class="movie-header">
          <p class="eyebrow">FRAMELOG · FICHA DE PELÍCULA</p>

          <h1>{{ movie.title }}</h1>

          <p
            v-if="
              movie.original_title &&
              movie.original_title !== movie.title
            "
            class="original-title"
          >
            {{ movie.original_title }}
          </p>

          <p v-if="movieMetadata" class="movie-metadata">
            {{ movieMetadata }}
          </p>

          <p v-if="movie.tagline" class="tagline">
            {{ movie.tagline }}
          </p>

          <ul
            v-if="movie.genres?.length"
            class="genres"
            aria-label="Géneros"
          >
            <li v-for="genre in movie.genres" :key="genre.id">
              {{ genre.name }}
            </li>
          </ul>

          <div class="tmdb-rating">
            <template v-if="tmdbRating !== null">
              <strong>
                <span aria-hidden="true">★</span>
                {{ tmdbRating }}
                <span class="rating-scale">/ 5</span>
              </strong>

              <p>
                TMDB · {{ countFormatter.format(movie.vote_count) }}
                {{ movie.vote_count === 1 ? 'voto' : 'votos' }}
              </p>
            </template>

            <p v-else>TMDB · Sin puntuación disponible</p>
          </div>
                </header>

        <WatchlistButton
          :key="`watchlist-${movie.id}`"
          :movie-id="movie.id"
        />

        <section class="synopsis">
          <p class="section-eyebrow">LA HISTORIA</p>
          <h2>Sinopsis</h2>
          <p class="synopsis-text">
            {{ movie.overview || 'No hay una sinopsis disponible.' }}
          </p>
        </section>

        <MovieTrailer
          :key="`trailer-${movie.id}`"
          :movie-id="movie.id"
        />

        <MovieProviders
  :key="`providers-${movie.id}`"
  :movie-id="movie.id"
/>

        <MovieReviews
          :key="`reviews-${movie.id}`"
          :movie-id="movie.id"
        />
      </div>
    </article>

    <footer class="details-footer">
      <span>FrameLog.</span>
      <p>
        Datos e imágenes de
        <a href="https://www.themoviedb.org/">TMDB</a>.
      </p>
    </footer>
  </main>
</template>

<style scoped>
.movie-details {
  width: min(calc(100% - 3rem), 1500px);
  margin-inline: auto;
  padding-block: 1.75rem 2rem;
}

.back-link {
  display: inline-block;
  margin-bottom: 2rem;
  color: #aeb6c8;
  font-size: 0.85rem;
  text-decoration: none;
}

.back-link:hover {
  color: #ffca65;
}

.movie-layout {
  display: grid;
  grid-template-columns: minmax(0, 360px) minmax(0, 1fr);
  gap: clamp(1.5rem, 4vw, 4rem);
  align-items: start;
}

.poster-column,
.movie-content {
  min-width: 0;
}

.movie-poster {
  display: block;
  width: 100%;
  aspect-ratio: 2 / 3;
  border: 1px solid #ffffff1a;
  border-radius: 18px;
  object-fit: cover;
  background: #181c28;
  box-shadow: 0 20px 50px #00000040;
}

.poster-placeholder {
  display: grid;
  align-content: center;
  justify-items: center;
  gap: 1rem;
  padding: 1rem;
  color: #aeb6c8;
  text-align: center;
}

.poster-placeholder > span:first-child {
  color: #ffca65;
  font-size: 4rem;
}

.poster-caption {
  margin-top: 1rem;
  color: #79849b;
  font-size: 0.75rem;
  text-align: center;
}

.movie-header {
  padding-bottom: 1.75rem;
  border-bottom: 1px solid #ffffff12;
}

.eyebrow,
.section-eyebrow {
  margin-bottom: 0.9rem;
  color: #ffca65;
  font-size: 0.65rem;
  font-weight: 700;
  letter-spacing: 0.16em;
}

h1 {
  margin: 0;
  color: #faf8f4;
  font-size: clamp(2.2rem, 4.5vw, 4.5rem);
  line-height: 1.08;
  letter-spacing: -0.055em;
  overflow-wrap: anywhere;
}

.original-title {
  margin-top: 0.8rem;
  color: #8f9ab0;
  font-size: 1rem;
}

.movie-metadata {
  margin-top: 1rem;
  color: #c1c8d6;
  font-size: 0.9rem;
}

.tagline {
  margin-top: 1.1rem;
  color: #aeb6c8;
  font-family: Georgia, serif;
  font-size: 1.15rem;
  font-style: italic;
  line-height: 1.6;
}

.genres {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin: 1.5rem 0;
  padding: 0;
  list-style: none;
}

.genres li {
  padding: 0.4rem 0.75rem;
  border: 1px solid #343b4c;
  border-radius: 999px;
  background: #ffffff03;
  color: #d0d6e2;
  font-size: 0.75rem;
}

.tmdb-rating {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.75rem 1rem;
  margin-top: 1.5rem;
}

.tmdb-rating strong {
  color: #ffca65;
  font-size: 1.75rem;
  letter-spacing: -0.03em;
}

.rating-scale {
  color: #aeb6c8;
  font-size: 1rem;
  font-weight: 400;
}

.tmdb-rating p {
  color: #8f9ab0;
  font-size: 0.8rem;
}

.synopsis {
  margin-top: 2rem;
}

.section-eyebrow {
  margin-bottom: 0.5rem;
}

.synopsis h2 {
  margin: 0 0 0.8rem;
  color: #f2f3f7;
  font-size: 1.5rem;
  letter-spacing: -0.03em;
}

.synopsis-text {
  max-width: 85ch;
  color: #bdc5d5;
  font-size: 1rem;
  line-height: 1.85;
  overflow-wrap: anywhere;
}

.status-panel {
  display: grid;
  justify-items: center;
  gap: 1rem;
  padding: 4rem 1rem;
  border: 1px solid #ffffff12;
  border-radius: 16px;
  background: #11151e;
  color: #aeb6c8;
  text-align: center;
}

.status-panel button {
  margin: 0;
}

.error-message {
  color: #ffaaaa;
}

.details-footer {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 1rem;
  margin-top: 3rem;
  padding-top: 1.5rem;
  border-top: 1px solid #ffffff12;
  color: #79849b;
  font-size: 0.75rem;
}

.details-footer > span {
  color: #c1c8d6;
  font-size: 1.1rem;
  font-weight: 800;
}

.details-footer a {
  color: #ffca65;
}

@media (max-width: 1000px) {
  .movie-layout {
    grid-template-columns: minmax(0, 280px) minmax(0, 1fr);
    gap: 2rem;
  }
}

@media (max-width: 720px) {
  .movie-details {
    width: calc(100% - 2rem);
  }

  .movie-layout {
    grid-template-columns: minmax(0, 1fr);
  }

  .poster-column {
    width: min(100%, 280px);
    margin-inline: auto;
  }

  h1 {
    font-size: clamp(2rem, 8vw, 3.5rem);
  }
}
</style>