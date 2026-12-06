<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import MovieCard from '@/components/MovieCard.vue'
import {
  getGenres,
  getMovies,
  searchMovies,
  type Genre,
  type Movie,
  type MovieSort,
} from '@/services/movieService'

const route = useRoute()
const router = useRouter()

const movies = ref<Movie[]>([])
const genres = ref<Genre[]>([])
const popularMovies = ref<Movie[]>([])
const ratedMovies = ref<Movie[]>([])

const searchInput = ref('')
const totalPages = ref(0)
const totalResults = ref(0)
const isLoading = ref(true)
const genresLoading = ref(true)
const highlightsLoading = ref(true)

const errorMessage = ref('')
const genresError = ref('')
const highlightsError = ref('')
const searchError = ref('')

const retryVersion = ref(0)
const menuOpen = ref(false)
const heroIndex = ref(0)

const numberFormatter = new Intl.NumberFormat('es-CO')
const ratingFormatter = new Intl.NumberFormat('es-CO', {
  minimumFractionDigits: 1,
  maximumFractionDigits: 1,
})

let active = true
let requestVersion = 0

function queryString(value: unknown): string {
  return typeof value === 'string' ? value : ''
}

const activeQuery = computed(() => queryString(route.query.q).trim())

const selectedGenre = computed(() => {
  const raw = queryString(route.query.genre)
  const value = Number(raw)

  return /^[1-9]\d*$/.test(raw) &&
    Number.isInteger(value) &&
    value <= 2147483647
    ? value
    : 0
})

const selectedSort = computed<MovieSort>(() => {
  const value = queryString(route.query.sort)

  return value === 'rating' || value === 'recent'
    ? value
    : 'popular'
})

const currentPage = computed(() => {
  const raw = queryString(route.query.page)
  const value = Number(raw)

  return /^[1-9]\d*$/.test(raw) && value <= 500 ? value : 1
})

const availablePages = computed(() => Math.min(totalPages.value, 500))

const isHomeSelection = computed(
  () =>
    !activeQuery.value &&
    selectedGenre.value === 0 &&
    selectedSort.value === 'popular' &&
    currentPage.value === 1,
)

const genreName = computed(() => {
  if (!selectedGenre.value) return 'Todos los géneros'

  return genres.value.find((genre) => genre.id === selectedGenre.value)?.name
    ?? 'Género seleccionado'
})

const sortLabel = computed(() => {
  switch (selectedSort.value) {
    case 'rating':
      return 'Mejor puntuadas'
    case 'recent':
      return 'Estrenos recientes'
    default:
      return 'Más populares'
  }
})

const heading = computed(() => {
  if (activeQuery.value) return `Resultados para «${activeQuery.value}»`
  if (selectedGenre.value) return `Cine de ${genreName.value.toLowerCase()}`
  if (selectedSort.value === 'rating') return 'Historias que dejan huella'
  if (selectedSort.value === 'recent') return 'Recién llegadas al cine'

  return 'Encuentra tu próxima historia'
})

const heroMovies = computed(() =>
  popularMovies.value.filter((movie) => movie.poster_path).slice(0, 5),
)

const heroMovie = computed(
  () => heroMovies.value[heroIndex.value] ?? heroMovies.value[0] ?? null,
)

const heroImage = computed(() => {
  const movie = heroMovie.value

  if (movie?.backdrop_path) {
    return `https://image.tmdb.org/t/p/w1280${movie.backdrop_path}`
  }

  return movie?.poster_path
    ? `https://image.tmdb.org/t/p/w780${movie.poster_path}`
    : ''
})

const heroRating = computed(() => {
  const movie = heroMovie.value

  if (!movie || movie.vote_count < 1) return ''

  return ratingFormatter.format(movie.vote_average / 2)
})

watch(
  () => route.query.q,
  () => {
    searchInput.value = activeQuery.value
    searchError.value = ''
  },
  { immediate: true },
)

watch(
  () => [
    activeQuery.value,
    selectedGenre.value,
    selectedSort.value,
    currentPage.value,
    retryVersion.value,
  ] as const,
  async ([query, genre, sort, page], _previous, onCleanup) => {
    const version = ++requestVersion

    onCleanup(() => {
      requestVersion++
    })

    isLoading.value = true
    errorMessage.value = ''
    movies.value = []
    totalResults.value = 0
    totalPages.value = 0

    try {
      const data = query
        ? await searchMovies(query, page)
        : await getMovies(page, { genre, sort })

      if (!active || version !== requestVersion) return

      movies.value = data.results
      totalPages.value = data.total_pages
      totalResults.value = data.total_results
    } catch (error) {
      if (!active || version !== requestVersion) return

      errorMessage.value =
        error instanceof Error && error.message === 'INVALID_SEARCH_QUERY'
          ? 'Escribe entre 2 y 120 caracteres para buscar.'
          : 'No pudimos cargar las películas. Intenta nuevamente.'
    } finally {
      if (active && version === requestVersion) {
        isLoading.value = false
      }
    }
  },
  { immediate: true },
)

async function loadGenres() {
  genresLoading.value = true
  genresError.value = ''

  try {
    const result = await getGenres()

    if (!active) return

    genres.value = [...result].sort((a, b) =>
      a.name.localeCompare(b.name, 'es'),
    )
  } catch {
    if (active) {
      genresError.value = 'No pudimos cargar los géneros.'
    }
  } finally {
    if (active) genresLoading.value = false
  }
}

async function loadHighlights() {
  if (highlightsLoading.value && popularMovies.value.length) return

  highlightsLoading.value = true
  highlightsError.value = ''

  try {
    const [popular, rated] = await Promise.allSettled([
      getMovies(1),
      getMovies(1, { sort: 'rating' }),
    ])

    if (!active) return

    if (popular.status === 'fulfilled') {
      popularMovies.value = popular.value.results
    }

    if (rated.status === 'fulfilled') {
      ratedMovies.value = rated.value.results
    }

    if (popular.status === 'rejected' || rated.status === 'rejected') {
      highlightsError.value = 'No pudimos cargar todas las selecciones.'
    }
  } finally {
    if (active) highlightsLoading.value = false
  }
}

function browse(
  genre = selectedGenre.value,
  sort = selectedSort.value,
) {
  menuOpen.value = false
  searchInput.value = ''
  searchError.value = ''

  void router.push({
    path: '/',
    query: {
      ...(genre ? { genre: String(genre) } : {}),
      ...(sort !== 'popular' ? { sort } : {}),
    },
  })
}

function submitSearch() {
  const query = searchInput.value.trim()
  const length = Array.from(query).length

  searchError.value = ''

  if (query && (length < 2 || length > 120)) {
    searchError.value = 'Escribe entre 2 y 120 caracteres para buscar.'
    return
  }

  if (!query) {
    browse()
    return
  }

  menuOpen.value = false

  void router.push({
    path: '/',
    query: { q: query },
  })
}

function changeSort(event: Event) {
  const value = (event.target as HTMLSelectElement).value

  if (
    value === 'popular' ||
    value === 'rating' ||
    value === 'recent'
  ) {
    browse(selectedGenre.value, value)
  }
}

function changePage(page: number) {
  if (isLoading.value || page < 1 || page > availablePages.value) return

  void router.push({
    path: '/',
    query: {
      ...route.query,
      page: page === 1 ? undefined : String(page),
    },
  })
}

onMounted(() => {
  void loadGenres()
  void loadHighlights()
})

onBeforeUnmount(() => {
  active = false
  requestVersion++
})
</script>

<template>
  <main class="cinema-page">
    <section
      v-if="isHomeSelection && heroMovie"
      class="cinema-hero"
      aria-label="Películas destacadas"
    >
      <img
        :key="heroMovie.id"
        class="hero-image"
        :src="heroImage"
        alt=""
        fetchpriority="high"
      />

      <div class="hero-shade"></div>

      <div class="hero-content">
        <p class="eyebrow">
          <span class="live-dot" aria-hidden="true"></span>
          EN EL RADAR DE FRAMELOG
        </p>

        <h1>{{ heroMovie.title }}</h1>

        <div class="hero-metadata">
          <span v-if="heroRating" class="hero-rating">
            ★ {{ heroRating }} / 5
          </span>
          <span v-if="heroMovie.release_date">
            {{ heroMovie.release_date.slice(0, 4) }}
          </span>
          <span>Popular en TMDB</span>
        </div>

        <p class="hero-overview">
          {{ heroMovie.overview || 'Hay historias que merecen una noche de cine. Descubre esta película y cuéntanos qué te hizo sentir.' }}
        </p>

        <div class="hero-actions">
          <RouterLink
            class="gold-button"
            :to="`/movies/${heroMovie.id}`"
          >
            Descubrir película <span aria-hidden="true">↗</span>
          </RouterLink>

          <a class="glass-button" href="#catalog">
            Explorar catálogo ↓
          </a>
        </div>
      </div>

      <div class="hero-bottom">
        <span class="hero-caption">TU PRÓXIMA GRAN HISTORIA</span>

        <div class="hero-dots" aria-label="Elegir película destacada">
          <button
            v-for="(movie, index) in heroMovies"
            :key="movie.id"
            class="hero-dot"
            :class="{ active: heroMovie.id === movie.id }"
            type="button"
            :aria-label="`Mostrar ${movie.title}`"
            :aria-pressed="heroMovie.id === movie.id"
            @click="heroIndex = index"
          >
            <span class="sr-only">{{ index + 1 }}</span>
          </button>
        </div>
      </div>
    </section>

    <section
      v-if="isHomeSelection && popularMovies.length"
      class="film-section"
      aria-labelledby="popular-heading"
    >
      <header class="row-heading">
        <div>
          <p class="eyebrow">TODO EL MUNDO HABLA DE ELLAS</p>
          <h2 id="popular-heading">En el radar<span>.</span></h2>
        </div>

        <a class="text-link" href="#catalog">Explorar todas →</a>
      </header>

      <div class="film-rail" tabindex="0" aria-label="Películas populares">
        <MovieCard
          v-for="movie in popularMovies.slice(0, 12)"
          :key="movie.id"
          :movie="movie"
        />
      </div>
    </section>

    <div
      v-if="isHomeSelection && highlightsError"
      class="highlights-notice"
    >
      <p role="status">{{ highlightsError }}</p>
      <button
        class="outline-button"
        type="button"
        :disabled="highlightsLoading"
        @click="loadHighlights"
      >
        Reintentar selecciones
      </button>
    </div>

    <div
      v-if="isHomeSelection && highlightsLoading && !popularMovies.length"
      class="selection-loading"
      role="status"
    >
      Preparando las películas destacadas…
    </div>

    <section id="catalog" class="catalog-layout">
      <aside class="sidebar" aria-label="Explorar por género">
        <div class="sidebar-heading">
          <div>
            <p class="eyebrow">ELIGE EL AMBIENTE</p>
            <h2>Tu tipo de cine</h2>
          </div>

          <button
            class="menu-toggle outline-button"
            type="button"
            aria-controls="genre-menu"
            :aria-expanded="menuOpen"
            @click="menuOpen = !menuOpen"
          >
            {{ menuOpen ? 'Cerrar −' : 'Géneros ＋' }}
          </button>
        </div>

        <div
          id="genre-menu"
          class="genre-menu"
          :class="{ open: menuOpen }"
        >
          <button
            class="genre-button"
            :class="{ selected: !selectedGenre && !activeQuery }"
            :aria-pressed="!selectedGenre && !activeQuery"
            type="button"
            @click="browse(0)"
          >
            <span>Todo el cine</span>
            <span aria-hidden="true">↗</span>
          </button>

          <p v-if="genresLoading" class="muted" role="status">
            Cargando géneros…
          </p>

          <div v-else-if="genresError">
            <p class="error-message" role="alert">{{ genresError }}</p>
            <button
              class="outline-button"
              type="button"
              @click="loadGenres"
            >
              Reintentar
            </button>
          </div>

          <template v-else>
            <button
              v-for="genre in genres"
              :key="genre.id"
              class="genre-button"
              :class="{
                selected: selectedGenre === genre.id && !activeQuery,
              }"
              :aria-pressed="selectedGenre === genre.id && !activeQuery"
              type="button"
              @click="browse(genre.id)"
            >
              <span>{{ genre.name }}</span>
              <span aria-hidden="true">↗</span>
            </button>
          </template>

          <div class="sidebar-footer">
            <p>Una lista. Muchas noches de cine.</p>
            <RouterLink to="/mi-lista">
              Ir a mi lista →
            </RouterLink>
          </div>
        </div>
      </aside>

      <div class="catalog-content">
        <header class="catalog-heading">
          <p class="eyebrow">DESCUBRE · PUNTÚA · COMPARTE</p>
          <h2>{{ heading }}<span>.</span></h2>
          <p class="muted">
            {{
              activeQuery
                ? 'Busca títulos en todo el catálogo.'
                : 'Elige un género, encuentra una historia y hazla parte de la tuya.'
            }}
          </p>
        </header>

        <form
          class="search-form"
          role="search"
          @submit.prevent="submitSearch"
        >
          <label class="sr-only" for="movie-search">
            Buscar películas por título
          </label>

          <div class="search-controls">
            <input
              id="movie-search"
              v-model="searchInput"
              type="search"
              placeholder="¿Qué película tienes en mente?"
              maxlength="120"
              :aria-invalid="!!searchError"
              :aria-describedby="searchError ? 'search-error' : undefined"
            />

            <button class="gold-button" type="submit">
              Buscar →
            </button>

            <button
              v-if="activeQuery"
              class="outline-button"
              type="button"
              @click="browse()"
            >
              Salir de búsqueda
            </button>
          </div>

          <p
            v-if="searchError"
            id="search-error"
            class="error-message"
            role="alert"
          >
            {{ searchError }}
          </p>
        </form>

        <div class="catalog-toolbar">
          <span class="selection-label">
            <span class="live-dot" aria-hidden="true"></span>
            {{ activeQuery ? 'Búsqueda por título' : genreName }}
          </span>

          <label class="sort-control" for="movie-sort">
            Ordenar por

            <select
              id="movie-sort"
              :value="selectedSort"
              :disabled="!!activeQuery"
              @change="changeSort"
            >
              <option value="popular">Más populares</option>
              <option value="rating">Mejor puntuadas</option>
              <option value="recent">Estrenos recientes</option>
            </select>
          </label>
        </div>

        <p v-if="activeQuery" class="filter-note">
          Resultados por relevancia de TMDB. Selecciona un género
          para explorar y ordenar sus películas.
        </p>

        <p v-else-if="selectedSort === 'rating'" class="filter-note">
          Puntuación de TMDB de mayor a menor, con al menos 300 votos.
          Notas sobre 5 estrellas.
        </p>

        <p v-else-if="selectedSort === 'recent'" class="filter-note">
          Estrenos originales hasta hoy. La fecha de estreno en
          Colombia puede ser diferente.
        </p>

        <div :aria-busy="isLoading">
          <div v-if="isLoading" class="status-panel" role="status">
            <span class="loading-symbol" aria-hidden="true">✦</span>
            Preparando tu próxima función…
          </div>

          <div v-else-if="errorMessage" class="status-panel">
            <p class="error-message" role="alert">{{ errorMessage }}</p>
            <button
              class="gold-button"
              type="button"
              @click="retryVersion++"
            >
              Reintentar
            </button>
          </div>

          <template v-else>
            <div class="results-summary" role="status">
              <span>
                {{ numberFormatter.format(totalResults) }} películas
                · {{ activeQuery ? 'Coincidencias' : sortLabel }}
              </span>

              <span v-if="availablePages">
                Página {{ currentPage }} de {{ availablePages }}
              </span>
            </div>

            <div v-if="!movies.length" class="status-panel">
              <h3>La próxima historia todavía te espera.</h3>
              <p>Prueba con otro título, género u orden.</p>
              <button
                class="gold-button"
                type="button"
                @click="browse(0, 'popular')"
              >
                Ver populares
              </button>
            </div>

            <div v-else class="movie-grid">
              <MovieCard
                v-for="movie in movies"
                :key="movie.id"
                :movie="movie"
              />
            </div>

            <nav
              v-if="availablePages > 1"
              class="pagination"
              aria-label="Páginas de películas"
            >
              <button
                class="outline-button"
                type="button"
                :disabled="currentPage <= 1"
                @click="changePage(currentPage - 1)"
              >
                ← Anterior
              </button>

              <span>{{ currentPage }} / {{ availablePages }}</span>

              <button
                class="gold-button"
                type="button"
                :disabled="currentPage >= availablePages"
                @click="changePage(currentPage + 1)"
              >
                Siguiente →
              </button>
            </nav>
          </template>
        </div>
      </div>
    </section>

    <section
      v-if="isHomeSelection && ratedMovies.length"
      class="film-section rated-section"
      aria-labelledby="rated-heading"
    >
      <header class="row-heading">
        <div>
          <p class="eyebrow">PARA QUEDARSE HASTA LOS CRÉDITOS</p>
          <h2 id="rated-heading">Entre las mejor puntuadas<span>.</span></h2>
          <p class="muted">Notas de TMDB · Mínimo 300 votos</p>
        </div>

        <button
          class="outline-button"
          type="button"
          @click="browse(0, 'rating')"
        >
          Ver clasificación →
        </button>
      </header>

      <div
        class="film-rail"
        tabindex="0"
        aria-label="Películas mejor puntuadas"
      >
        <MovieCard
          v-for="movie in ratedMovies.slice(0, 12)"
          :key="movie.id"
          :movie="movie"
        />
      </div>
    </section>

    <footer class="catalog-footer">
      <div>
        <RouterLink class="footer-brand" to="/">FrameLog<span>.</span></RouterLink>
        <p>Cada película deja una historia.</p>
      </div>

      <div class="footer-credit">
        <p>
          Datos e imágenes de
          <a href="https://www.themoviedb.org/">TMDB</a>.
        </p>
        <p>
          This product uses the TMDB API but is not endorsed or certified by TMDB.
        </p>
      </div>
    </footer>
  </main>
</template>

<style scoped>
.cinema-page {
  --gold: #ffd079;
  --text: #f6f4ef;
  --muted: #b5bece;
  width: min(calc(100% - 3rem), 1800px);
  margin-inline: auto;
  padding-top: 1.25rem;
  color: var(--text);
  font-size: 1rem;
}

.cinema-hero {
  position: relative;
  display: flex;
  align-items: center;
  isolation: isolate;
  overflow: hidden;
  min-height: clamp(520px, 70vh, 790px);
  border: 1px solid #ffffff15;
  border-radius: 26px;
  background: #1b202b;
}

.hero-image,
.hero-shade {
  position: absolute;
  z-index: -1;
  inset: 0;
  width: 100%;
  height: 100%;
}

.hero-image {
  object-fit: cover;
  object-position: center 30%;
}

.hero-shade {
  background:
    linear-gradient(0deg, #080b13 0%, transparent 45%),
    linear-gradient(90deg, #080b13f5 0%, #080b13b8 36%, #080b1330 75%);
}

.hero-content {
  width: min(70%, 850px);
  padding: clamp(2rem, 5vw, 6rem);
  padding-bottom: 6rem;
}

.eyebrow {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  margin: 0 0 1rem;
  color: var(--gold);
  font-size: 0.78rem;
  font-weight: 800;
  line-height: 1.6;
  letter-spacing: 0.13em;
}

.live-dot {
  display: inline-block;
  width: 7px;
  height: 7px;
  flex-shrink: 0;
  border-radius: 50%;
  background: var(--gold);
  box-shadow: 0 0 14px #ffd07955;
}

.hero-content h1 {
  margin: 0;
  color: #fffdf7;
  font-size: clamp(2.8rem, 5.5vw, 6.2rem);
  font-weight: 850;
  line-height: 1.03;
  letter-spacing: -0.06em;
  text-wrap: balance;
  overflow-wrap: anywhere;
}

.hero-metadata {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.75rem 1.25rem;
  margin-top: 1.5rem;
  color: #e0e4ec;
  font-size: 1rem;
}

.hero-rating {
  color: var(--gold);
  font-weight: 800;
}

.hero-overview {
  display: -webkit-box;
  overflow: hidden;
  max-width: 58ch;
  margin: 1.3rem 0 1.8rem;
  color: #d1d7e2;
  font-size: clamp(1rem, 1.2vw, 1.15rem);
  line-height: 1.8;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
}

.hero-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.85rem;
}

button,
.gold-button,
.glass-button {
  font: inherit;
}

.gold-button,
.glass-button,
.outline-button {
  display: inline-flex;
  justify-content: center;
  align-items: center;
  gap: 0.75rem;
  min-height: 48px;
  margin: 0;
  padding: 0.8rem 1.2rem;
  border: 1px solid transparent;
  border-radius: 10px;
  font-size: 0.95rem;
  font-weight: 750;
  line-height: 1.3;
  text-decoration: none;
  cursor: pointer;
}

.gold-button {
  background: linear-gradient(135deg, #ffdc91, #f6b94e);
  color: #201709;
  box-shadow: 0 5px 20px #ffbb4920;
}

.gold-button:hover {
  background: #ffe0a3;
}

.glass-button {
  border-color: #ffffff40;
  background: #ffffff12;
  color: #fff;
  backdrop-filter: blur(12px);
}

.outline-button {
  border-color: #414b60;
  background: #ffffff03;
  color: #e3e7ef;
}

.outline-button:hover:not(:disabled) {
  border-color: #ffd07988;
  color: var(--gold);
}

button:disabled,
select:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.hero-bottom {
  position: absolute;
  right: clamp(1.5rem, 4vw, 4rem);
  bottom: 1.8rem;
  left: clamp(1.5rem, 4vw, 4rem);
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 1rem;
}

.hero-caption {
  color: #c3cbd8;
  font-size: 0.75rem;
  letter-spacing: 0.16em;
}

.hero-dots {
  display: flex;
  align-items: center;
}

.hero-dot {
  position: relative;
  display: grid;
  place-items: center;
  width: 40px;
  height: 40px;
  margin: 0;
  padding: 0;
  border: 0;
  border-radius: 50%;
  background: transparent;
  cursor: pointer;
}

.hero-dot::after {
  width: 8px;
  height: 8px;
  border-radius: 8px;
  background: #ffffff65;
  content: '';
}

.hero-dot.active::after {
  width: 26px;
  background: var(--gold);
}

.film-section {
  margin-top: 3rem;
}

.row-heading {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: flex-end;
  gap: 1rem;
  margin-bottom: 1.4rem;
}

.row-heading .eyebrow {
  margin-bottom: 0.4rem;
}

.row-heading h2,
.catalog-heading h2 {
  margin: 0;
  color: var(--text);
  font-size: clamp(1.8rem, 2.7vw, 3rem);
  line-height: 1.15;
  letter-spacing: -0.045em;
  overflow-wrap: anywhere;
}

.row-heading h2 span,
.catalog-heading h2 span,
.footer-brand span {
  color: var(--gold);
}

.text-link {
  padding-bottom: 0.3rem;
  color: var(--gold);
  font-size: 0.95rem;
  font-weight: 700;
  text-decoration: none;
}

.film-rail {
  display: grid;
  grid-auto-flow: column;
  grid-auto-columns: clamp(190px, 15vw, 250px);
  gap: 1.25rem;
  overflow-x: auto;
  padding: 0.5rem 0.2rem 1.4rem;
  scroll-snap-type: x proximity;
  scrollbar-color: #525363 #11151e;
  scrollbar-width: thin;
}

.film-rail > * {
  scroll-snap-align: start;
}

.catalog-layout {
  display: grid;
  grid-template-columns: 245px minmax(0, 1fr);
  align-items: start;
  gap: 2rem;
  margin-top: 3.5rem;
  padding-top: 2.5rem;
  border-top: 1px solid #ffffff15;
  scroll-margin-top: 100px;
}

.sidebar {
  position: sticky;
  top: 100px;
  max-height: calc(100dvh - 120px);
  overflow-y: auto;
  padding: 1.25rem;
  border: 1px solid #ffffff15;
  border-radius: 18px;
  background:
    radial-gradient(ellipse at top left, #57452a22, transparent 70%),
    #121722;
  scrollbar-width: thin;
}

.sidebar-heading {
  margin-bottom: 1.1rem;
}

.sidebar-heading .eyebrow {
  font-size: 0.7rem;
}

.sidebar-heading h2 {
  margin: 0;
  color: #fff8ea;
  font-size: 1.35rem;
  letter-spacing: -0.03em;
}

.genre-menu {
  display: grid;
  gap: 0.25rem;
}

.genre-button {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 0.5rem;
  min-height: 44px;
  margin: 0;
  padding: 0.6rem 0.75rem;
  border: 1px solid transparent;
  border-radius: 9px;
  background: transparent;
  color: #c0c8d7;
  font-size: 0.95rem;
  text-align: left;
  cursor: pointer;
}

.genre-button > span:last-child {
  color: #737f95;
}

.genre-button:hover {
  background: #ffffff07;
  color: #fff;
}

.genre-button.selected {
  border-color: #ffd07940;
  background: #ffd07916;
  color: var(--gold);
}

.sidebar-footer {
  margin-top: 1rem;
  padding-top: 1rem;
  border-top: 1px solid #ffffff14;
}

.sidebar-footer p {
  color: #9da8ba;
  font-size: 0.85rem;
  line-height: 1.6;
}

.sidebar-footer a {
  color: var(--gold);
  font-size: 0.95rem;
  font-weight: 700;
  text-decoration: none;
}

.menu-toggle {
  display: none;
}

.catalog-content {
  min-width: 0;
}

.catalog-heading {
  margin-bottom: 1.5rem;
}

.muted {
  margin: 0.7rem 0 0;
  color: var(--muted);
  font-size: 1rem;
  line-height: 1.7;
}

.search-form {
  margin-bottom: 1.5rem;
}

.search-controls {
  display: flex;
  flex-wrap: wrap;
  gap: 0.75rem;
}

.search-controls input {
  flex: 1 1 250px;
  min-width: 0;
  min-height: 54px;
  padding: 1rem 1.15rem;
  border: 1px solid #394358;
  border-radius: 11px;
  background: #151b28;
  color: #f5f6f8;
  font: inherit;
  font-size: 1rem;
}

.search-controls input::placeholder {
  color: #a1adbf;
}

.catalog-toolbar {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 1rem;
  padding-block: 1rem;
  border-top: 1px solid #ffffff12;
  border-bottom: 1px solid #ffffff12;
}

.selection-label {
  display: flex;
  align-items: center;
  gap: 0.65rem;
  color: #e4e7ed;
  font-size: 1rem;
}

.sort-control {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.8rem;
  color: #b7c0d0;
  font-size: 0.95rem;
}

.sort-control select {
  min-height: 44px;
  padding: 0.65rem 0.9rem;
  border: 1px solid #3b455b;
  border-radius: 9px;
  background: #171d2a;
  color: #f2f3f7;
  font: inherit;
}

.filter-note {
  margin: 1rem 0;
  color: #aeb9cb;
  font-size: 0.9rem;
  line-height: 1.7;
}

.results-summary {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 0.75rem;
  margin-block: 1.5rem;
  color: #aeb9cb;
  font-size: 0.9rem;
}

.movie-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 2rem 1.25rem;
}

.status-panel {
  display: grid;
  justify-items: center;
  gap: 1rem;
  margin-top: 1.5rem;
  padding: 4rem 1.5rem;
  border: 1px solid #ffffff15;
  border-radius: 18px;
  background: #121722;
  color: #bac4d4;
  text-align: center;
}

.status-panel p,
.status-panel h3 {
  margin: 0;
}

.loading-symbol {
  color: var(--gold);
  font-size: 2.5rem;
}

.error-message {
  color: #ffb0b0;
  line-height: 1.6;
}

.highlights-notice {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 1rem;
  margin-top: 1rem;
  color: #c5cddd;
}

.selection-loading {
  padding: 2rem;
  color: var(--muted);
}

.pagination {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  align-items: center;
  gap: 1rem;
  margin-top: 2.5rem;
}

.pagination > span {
  color: #bdc5d3;
  font-size: 1rem;
}

.rated-section {
  margin-top: 4rem;
}

.catalog-footer {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 1.5rem;
  margin-top: 4rem;
  padding-block: 2rem;
  border-top: 1px solid #ffffff15;
  color: #a4afc1;
  font-size: 0.85rem;
  line-height: 1.7;
}

.footer-brand {
  color: #f2f3f7;
  font-size: 1.8rem;
  font-weight: 850;
  letter-spacing: -0.06em;
  text-decoration: none;
}

.footer-credit {
  max-width: 55ch;
}

.footer-credit a {
  color: var(--gold);
}

.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(50%);
  white-space: nowrap;
}

button:focus-visible,
a:focus-visible,
input:focus-visible,
select:focus-visible,
.film-rail:focus-visible {
  outline: 2px solid var(--gold);
  outline-offset: 4px;
}

@media (max-width: 1250px) {
  .catalog-layout {
    grid-template-columns: 220px minmax(0, 1fr);
    gap: 1.5rem;
  }

  .movie-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }

  .hero-content {
    width: 80%;
  }
}

@media (max-width: 900px) {
  .catalog-layout {
    grid-template-columns: minmax(0, 1fr);
  }

  .sidebar {
    position: static;
    max-height: none;
    overflow: visible;
  }

  .sidebar-heading {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    align-items: center;
    gap: 1rem;
    margin-bottom: 0;
  }

  .menu-toggle {
    display: inline-flex;
  }

  .genre-menu {
    display: none;
  }

  .genre-menu.open {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    margin-top: 1rem;
  }

  .genre-menu > p,
  .genre-menu > div {
    grid-column: 1 / -1;
  }

  .hero-content {
    width: 90%;
  }

  .hero-shade {
    background:
      linear-gradient(0deg, #080b13 0%, #080b1390 55%, #080b1340),
      linear-gradient(90deg, #080b13c0, transparent);
  }
}

@media (max-width: 600px) {
  .cinema-page {
    width: calc(100% - 1.5rem);
    padding-top: 0.75rem;
  }

  .cinema-hero {
    min-height: 590px;
    align-items: flex-end;
    border-radius: 18px;
  }

  .hero-image {
    object-position: 65% top;
  }

  .hero-shade {
    background: linear-gradient(
      0deg,
      #080b13 0%,
      #080b13ed 30%,
      #080b1370 70%,
      #080b1320
    );
  }

  .hero-content {
    width: 100%;
    padding: 2rem 1.25rem 5rem;
  }

  .hero-content h1 {
    font-size: clamp(2.4rem, 10vw, 3.6rem);
  }

  .hero-overview {
    -webkit-line-clamp: 2;
  }

  .hero-caption {
    display: none;
  }

  .hero-bottom {
    justify-content: center;
    bottom: 1rem;
  }

  .hero-metadata {
    font-size: 0.9rem;
  }

  .hero-actions {
    gap: 0.65rem;
  }

  .hero-actions a {
    font-size: 0.9rem;
  }

  .film-rail {
    grid-auto-columns: 185px;
    gap: 1rem;
  }

  .movie-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 1.5rem 0.8rem;
  }

  .catalog-layout {
    margin-top: 2rem;
    padding-top: 1.5rem;
  }

  .sort-control {
    width: 100%;
    justify-content: space-between;
  }

  .row-heading h2,
  .catalog-heading h2 {
    font-size: 2rem;
  }
}
</style>