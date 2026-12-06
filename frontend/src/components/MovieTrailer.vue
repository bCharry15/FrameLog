<script setup lang="ts">
import { computed, ref, watch } from 'vue'

interface Trailer {
  name: string
  key: string
  official: boolean
  iso_639_1: string
}

const props = defineProps<{
  movieId: number
}>()

const trailer = ref<Trailer | null>(null)
const loading = ref(true)
const errorMessage = ref('')
const playing = ref(false)
const retryVersion = ref(0)

const embedUrl = computed(() =>
  trailer.value
    ? `https://www.youtube.com/embed/${trailer.value.key}?playsinline=1`
    : '',
)

const youtubeUrl = computed(() =>
  trailer.value
    ? `https://www.youtube.com/watch?v=${trailer.value.key}`
    : '',
)

watch(
  () => [props.movieId, retryVersion.value] as const,
  async ([movieId], _previous, onCleanup) => {
    const controller = new AbortController()
    const timeout = window.setTimeout(() => controller.abort(), 14000)
    let active = true

    onCleanup(() => {
      active = false
      window.clearTimeout(timeout)
      controller.abort()
    })

    loading.value = true
    errorMessage.value = ''
    playing.value = false
    trailer.value = null

    try {
      const response = await fetch(
        `/api/v1/movies/${movieId}/trailer`,
        { signal: controller.signal },
      )

      if (!response.ok) throw new Error('TRAILER_REQUEST_FAILED')

      const data: { trailer: Trailer | null } = await response.json()

      if (!active) return

      if (
        data.trailer &&
        !/^[a-zA-Z0-9_-]{11}$/.test(data.trailer.key)
      ) {
        throw new Error('INVALID_TRAILER')
      }

      trailer.value = data.trailer
    } catch {
      if (active) {
        errorMessage.value = 'No pudimos consultar el tráiler.'
      }
    } finally {
      window.clearTimeout(timeout)
      if (active) loading.value = false
    }
  },
  { immediate: true },
)
</script>

<template>
  <section class="trailer-section">
    <div class="trailer-heading">
      <h2>Un vistazo a la película</h2>
      <span v-if="trailer">
        {{ trailer.iso_639_1 === 'es' ? 'En español' : 'En inglés' }}
      </span>
    </div>

    <p v-if="loading" class="trailer-message" role="status">
      Buscando el tráiler…
    </p>

    <div v-else-if="errorMessage" class="trailer-message">
      <p role="alert">{{ errorMessage }}</p>
      <button type="button" @click="retryVersion++">Reintentar</button>
    </div>

    <template v-else-if="trailer">
      <div class="video-container">
        <iframe
          v-if="playing"
          :src="embedUrl"
          :title="trailer.name"
          allow="encrypted-media; picture-in-picture; fullscreen"
          allowfullscreen
          referrerpolicy="strict-origin-when-cross-origin"
        ></iframe>

        <button
          v-else
          class="video-cover"
          type="button"
          @click="playing = true"
        >
          <span class="play-icon" aria-hidden="true">▶</span>
          <strong>Ver tráiler</strong>
          <span>{{ trailer.name }}</span>
        </button>
      </div>

      <a
        class="youtube-link"
        :href="youtubeUrl"
        target="_blank"
        rel="noopener noreferrer"
      >
        Abrir en YouTube ↗
      </a>
    </template>

    <p v-else class="trailer-message">
      No encontramos un tráiler disponible para esta película.
    </p>
  </section>
</template>

<style scoped>
.trailer-section {
  margin-block: 2rem;
}

.trailer-heading {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 0.5rem;
  margin-bottom: 1rem;
}

.trailer-heading h2 {
  font-size: 1.4rem;
}

.trailer-heading > span {
  color: #aeb6c8;
  font-size: 0.8rem;
}

.video-container {
  overflow: hidden;
  width: 100%;
  min-height: 200px;
  aspect-ratio: 16 / 9;
  border: 1px solid #ffffff1a;
  border-radius: 16px;
  background: #11151e;
}

iframe {
  display: block;
  width: 100%;
  height: 100%;
  border: 0;
}

.video-cover {
  display: grid;
  align-content: center;
  justify-items: center;
  gap: 0.85rem;
  width: 100%;
  height: 100%;
  margin: 0;
  padding: 1.5rem;
  border: 0;
  border-radius: 0;
  background:
    radial-gradient(ellipse at center, #ffca651a, transparent 65%),
    linear-gradient(135deg, #1c2436, #10131c);
  color: #f2f3f7;
  cursor: pointer;
}

.play-icon {
  display: grid;
  place-items: center;
  width: 64px;
  height: 64px;
  padding-left: 4px;
  border: 1px solid #ffca6550;
  border-radius: 50%;
  background: #ffca6515;
  color: #ffca65;
  font-size: 1.4rem;
}

.video-cover > span:last-child {
  max-width: 100%;
  color: #aeb6c8;
  font-size: 0.8rem;
  overflow-wrap: anywhere;
}

.youtube-link {
  display: inline-block;
  margin-top: 0.75rem;
  color: #ffca65;
  font-size: 0.8rem;
}

.trailer-message {
  padding: 1rem;
  border: 1px solid #ffffff15;
  border-radius: 12px;
  color: #aeb6c8;
}
</style>