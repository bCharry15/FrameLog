<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import MovieReviews from '@/components/MovieReviews.vue'
import { getMovieDetails } from '@/services/movieService'

interface MovieDetails {
  id: number
  title: string
  original_title?: string
  originalTitle?: string
  release_date?: string
  releaseDate?: string
  year?: string | number
  runtime?: number
  tagline?: string
  overview?: string
  poster_url?: string | null
  posterUrl?: string | null
  poster_path?: string | null
  posterPath?: string | null
  vote_average?: number | null
  voteAverage?: number | null
  vote_count?: number | null
  voteCount?: number | null
  genres?: Array<string | { id: number; name: string }> | null
}

const route = useRoute()
const movie = ref<MovieDetails | null>(null)
const loading = ref(true)
const errorMessage = ref('')

const ratingFormatter = new Intl.NumberFormat('es-CO', {
  minimumFractionDigits: 1,
  maximumFractionDigits: 1,
})
const countFormatter = new Intl.NumberFormat('es-CO')

const originalTitle = computed(
  () => movie.value?.original_title || movie.value?.originalTitle || '',
)

const movieYear = computed(() => {
  const releaseDate = movie.value?.release_date || movie.value?.releaseDate
  return releaseDate?.slice(0, 4) || movie.value?.year || ''
})

const runtimeLabel = computed(() => {
  const minutes = movie.value?.runtime
  if (!minutes || minutes < 1) return ''

  const hours = Math.floor(minutes / 60)
  const remainder = minutes % 60

  if (hours === 0) return `${remainder} min`
  return remainder === 0 ? `${hours} h` : `${hours} h ${remainder} min`
})

const movieMetadata = computed(
  () => [movieYear.value, runtimeLabel.value].filter(Boolean).join(' · '),
)

const posterUrl = computed(() => {
  const poster =
    movie.value?.poster_url ||
    movie.value?.posterUrl ||
    movie.value?.poster_path ||
    movie.value?.posterPath

  if (!poster) return ''
  if (/^https?:\/\//i.test(poster)) return poster

  return `https://image.tmdb.org/t/p/w500/${poster.replace(/^\/+/, '')}`
})

const genres = computed(() =>
  (movie.value?.genres ?? []).map((genre) =>
    typeof genre === 'string' ? genre : genre.name,
  ),
)

const tmdbVoteCount = computed(
  () => movie.value?.vote_count ?? movie.value?.voteCount ?? null,
)

const tmdbRating = computed(() => {
  const score = movie.value?.vote_average ?? movie.value?.voteAverage

  if (score == null || !Number.isFinite(score) || tmdbVoteCount.value === 0) {
    return null
  }

  return ratingFormatter.format(score / 2)
})

watch(
  () => route.params.id,
  async (routeId, _previousId, onCleanup) => {
    let active = true
    onCleanup(() => {
      active = false
    })

    movie.value = null
    loading.value = true
    errorMessage.value = ''

    try {
      if (typeof routeId !== 'string' || !/^[1-9]\d*$/.test(routeId)) {
        errorMessage.value = 'La película no se encontró.'
        return
      }

      const details = await getMovieDetails(routeId)
      if (active) movie.value = details as MovieDetails
    } catch (error) {
      if (!active) return

      errorMessage.value =
        error instanceof Error && error.message === 'MOVIE_NOT_FOUND'
          ? 'La película no se encontró.'
          : 'No se pudo cargar la película. Intenta de nuevo.'
    } finally {
      if (active) loading.value = false
    }
  },
  { immediate: true },
)
</script>

<template>
  <main class="movie-details">
    <RouterLink class="back-link" to="/">← Volver a la cartelera</RouterLink>

    <p v-if="loading" role="status">Cargando película…</p>
    <p v-else-if="errorMessage" role="alert">{{ errorMessage }}</p>

    <article v-else-if="movie" class="movie-layout">
      <img
        v-if="posterUrl"
        class="movie-poster"
        :src="posterUrl"
        :alt="`Póster de ${movie.title}`"
      />
      <div v-else class="movie-poster poster-placeholder">Sin póster</div>

      <div class="movie-content">
        <p class="eyebrow">FrameLog · Ficha de película</p>
        <h1>{{ movie.title }}</h1>

        <p v-if="originalTitle && originalTitle !== movie.title">
          {{ originalTitle }}
        </p>
        <p v-if="movieMetadata">{{ movieMetadata }}</p>
        <p v-if="movie.tagline" class="tagline">{{ movie.tagline }}</p>

        <ul v-if="genres.length" class="genres" aria-label="Géneros">
          <li v-for="genre in genres" :key="genre">{{ genre }}</li>
        </ul>

        <div class="tmdb-rating">
          <strong v-if="tmdbRating !== null">
            <span aria-hidden="true">★</span> {{ tmdbRating }} / 5
          </strong>
          <p>
            TMDB
            <template v-if="tmdbRating === null"> · Sin puntuación</template>
            <template v-else-if="tmdbVoteCount !== null">
              · {{ countFormatter.format(tmdbVoteCount) }}
              {{ tmdbVoteCount === 1 ? 'voto' : 'votos' }}
            </template>
          </p>
        </div>

        <section class="synopsis">
          <h2>Sinopsis</h2>
          <p>{{ movie.overview || 'No hay una sinopsis disponible.' }}</p>
        </section>

        <MovieReviews :key="movie.id" :movie-id="movie.id" />
      </div>
    </article>
  </main>
</template>

<style scoped>
.movie-details {
  width: min(calc(100% - 2rem), 72rem);
  margin-inline: auto;
  padding-block: 1.5rem 3rem;
}

.back-link {
  display: inline-block;
  margin-bottom: 2rem;
  color: #ffbf47;
}

.movie-layout {
  display: grid;
  grid-template-columns: minmax(0, 20rem) minmax(0, 1fr);
  gap: clamp(1.5rem, 4vw, 3rem);
  align-items: start;
}

.movie-content {
  min-width: 0;
  overflow-wrap: anywhere;
}

.movie-poster {
  display: block;
  width: 100%;
  aspect-ratio: 2 / 3;
  border-radius: 1rem;
  object-fit: cover;
}

.poster-placeholder {
  display: grid;
  place-items: center;
  background: #181b22;
  color: #b4bcc9;
}

.eyebrow {
  margin: 0 0 0.75rem;
  color: #ffbf47;
  font-size: 0.8rem;
  letter-spacing: 0.1em;
  text-transform: uppercase;
}

h1 {
  margin: 0;
  font-size: clamp(2rem, 5vw, 3.5rem);
  line-height: 1.1;
}

.tagline {
  font-style: italic;
}

.genres {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin-block: 1.5rem;
  padding: 0;
  list-style: none;
}

.genres li {
  padding: 0.35rem 0.65rem;
  border: 1px solid #303542;
  border-radius: 999px;
  font-size: 0.8rem;
}

.tmdb-rating {
  margin-block: 1.5rem;
}

.tmdb-rating strong {
  color: #ffbf47;
  font-size: 1.5rem;
}

.tmdb-rating p {
  margin: 0.25rem 0 0;
  color: #b4bcc9;
}

.synopsis {
  line-height: 1.6;
}

.synopsis h2 {
  margin-bottom: 0.5rem;
}

.synopsis p {
  margin-top: 0;
}

@media (max-width: 720px) {
  .movie-layout {
    grid-template-columns: minmax(0, 1fr);
  }

  .movie-poster {
    max-width: 16rem;
  }
}
</style>