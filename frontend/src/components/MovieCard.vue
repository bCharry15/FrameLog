<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import type { Movie } from '@/services/movieService'

const props = defineProps<{ movie: Movie }>()

const imageFailed = ref(false)

const formatter = new Intl.NumberFormat('es-CO', {
  minimumFractionDigits: 1,
  maximumFractionDigits: 1,
})

const year = computed(
  () => props.movie.release_date?.slice(0, 4) || 'Por descubrir',
)

const score = computed(() => {
  if (
    props.movie.vote_count < 1 ||
    !Number.isFinite(props.movie.vote_average)
  ) {
    return null
  }

  return formatter.format(props.movie.vote_average / 2)
})

watch(
  () => props.movie.poster_path,
  () => {
    imageFailed.value = false
  },
)
</script>

<template>
  <article class="film-card">
    <RouterLink
      class="film-link"
      :to="`/movies/${movie.id}`"
      :aria-label="`Ver ficha de ${movie.title}`"
    >
      <div class="poster">
        <img
          v-if="movie.poster_path && !imageFailed"
          :src="`https://image.tmdb.org/t/p/w500${movie.poster_path}`"
          :alt="`Póster de ${movie.title}`"
          loading="lazy"
          decoding="async"
          @error="imageFailed = true"
        />

        <div v-else class="poster-placeholder">
          <span aria-hidden="true">F.</span>
          <span>{{ movie.title }}</span>
        </div>

        <span v-if="score" class="score-badge">
          <span aria-hidden="true">★</span>
          {{ score }} <span class="score-scale">/ 5</span>
        </span>

        <div class="poster-shade"></div>

        <div class="poster-action">
          <span>Descubrir película</span>
          <span class="action-arrow" aria-hidden="true">↗</span>
        </div>
      </div>

      <div class="film-info">
        <p class="film-year">{{ year }} <span>· Película</span></p>
        <h3>{{ movie.title }}</h3>
      </div>
    </RouterLink>
  </article>
</template>

<style scoped>
.film-card {
  min-width: 0;
}

.film-link {
  display: block;
  border-radius: 16px;
  color: inherit;
  text-decoration: none;
}

.poster {
  position: relative;
  overflow: hidden;
  isolation: isolate;
  aspect-ratio: 2 / 3;
  border: 1px solid #ffffff17;
  border-radius: 14px;
  background: #20222c;
  box-shadow: 0 12px 30px #00000035;
  transition:
    transform 220ms ease,
    box-shadow 220ms ease,
    border-color 220ms ease;
}

.poster img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 350ms ease;
}

.poster-placeholder {
  display: grid;
  align-content: center;
  justify-items: center;
  gap: 1rem;
  height: 100%;
  padding: 1.25rem;
  background:
    radial-gradient(ellipse at top, #5d483650, transparent 70%),
    #191b25;
  color: #c4c8d2;
  text-align: center;
}

.poster-placeholder > span:first-child {
  color: #ffd079;
  font-size: 4rem;
  font-weight: 900;
  letter-spacing: -0.08em;
}

.score-badge {
  position: absolute;
  z-index: 2;
  top: 12px;
  right: 12px;
  display: flex;
  align-items: center;
  gap: 0.3rem;
  padding: 0.45rem 0.65rem;
  border: 1px solid #ffffff25;
  border-radius: 9px;
  background: #090b12dc;
  color: #fff4d9;
  font-size: 0.95rem;
  font-weight: 800;
  backdrop-filter: blur(10px);
}

.score-badge > span:first-child {
  color: #ffd079;
}

.score-scale {
  color: #b4bac7;
  font-size: 0.7rem;
  font-weight: 500;
}

.poster-shade {
  position: absolute;
  inset: 40% 0 0;
  background: linear-gradient(transparent, #07090eb8);
  pointer-events: none;
}

.poster-action {
  position: absolute;
  right: 15px;
  bottom: 15px;
  left: 15px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 0.5rem;
  color: #fff;
  font-size: 0.85rem;
  font-weight: 700;
}

.action-arrow {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  flex-shrink: 0;
  border: 1px solid #ffffff50;
  border-radius: 50%;
  background: #ffffff12;
  font-size: 1.15rem;
}

.film-info {
  padding: 0.95rem 0.15rem 0.25rem;
}

.film-year {
  margin: 0 0 0.4rem;
  color: #b6bdcb;
  font-size: 0.85rem;
}

.film-year span {
  color: #858fa3;
}

.film-info h3 {
  margin: 0;
  color: #f4f3ef;
  font-size: clamp(1rem, 1.2vw, 1.15rem);
  font-weight: 750;
  line-height: 1.45;
  overflow-wrap: anywhere;
}

.film-link:hover .poster,
.film-link:focus-visible .poster {
  transform: translateY(-5px);
  border-color: #ffd07988;
  box-shadow: 0 18px 38px #00000065;
}

.film-link:hover img {
  transform: scale(1.04);
}

.film-link:focus-visible {
  outline: 2px solid #ffd079;
  outline-offset: 5px;
}

@media (max-width: 600px) {
  .score-badge {
    top: 8px;
    right: 8px;
    padding: 0.35rem 0.5rem;
    font-size: 0.85rem;
  }

  .poster-action {
    right: 10px;
    bottom: 10px;
    left: 10px;
    font-size: 0.75rem;
  }

  .action-arrow {
    width: 28px;
    height: 28px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .poster,
  .poster img {
    transition: none;
  }

  .film-link:hover .poster,
  .film-link:focus-visible .poster {
    transform: none;
  }
}
</style>