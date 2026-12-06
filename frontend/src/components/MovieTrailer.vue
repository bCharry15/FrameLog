<script setup lang="ts">
import { computed, ref, watch } from 'vue'

interface Trailer {
  name: string
  key: string
  official: boolean
  iso_639_1: string
  iso_3166_1: string
}

const props = defineProps<{
  movieId: number
}>()

const subtitleOptions = [
  { value: 'es', label: 'Español' },
  { value: 'es-419', label: 'Español Latinoamérica' },
  { value: 'es-ES', label: 'Español España' },
  { value: 'en', label: 'Inglés' },
  { value: 'pt', label: 'Portugués' },
  { value: 'fr', label: 'Francés' },
  { value: 'de', label: 'Alemán' },
  { value: 'it', label: 'Italiano' },
  { value: 'ja', label: 'Japonés' },
  { value: 'ko', label: 'Coreano' },
  { value: 'off', label: 'Sin subtítulos al iniciar' },
]

const subtitleLanguage = ref('es')
const trailer = ref<Trailer | null>(null)
const loading = ref(true)
const errorMessage = ref('')
const playing = ref(false)
const retryVersion = ref(0)

const languageNames = new Intl.DisplayNames(['es'], {
  type: 'language',
})

const trailerLabel = computed(() => {
  const code = trailer.value?.iso_639_1
  if (!code) return 'Audio original'

  try {
    const name = languageNames.of(code)
    return name ? `Audio original · ${name}` : 'Audio original'
  } catch {
    return 'Audio original'
  }
})

const embedUrl = computed(() => {
  if (!trailer.value) return ''

  const params = new URLSearchParams({
    playsinline: '1',
    hl: 'es',
  })

  if (subtitleLanguage.value !== 'off') {
    params.set('cc_load_policy', '1')
    params.set('cc_lang_pref', subtitleLanguage.value)
  }

  return `https://www.youtube.com/embed/${trailer.value.key}?${params}`
})

const youtubeUrl = computed(() =>
  trailer.value
    ? `https://www.youtube.com/watch?v=${trailer.value.key}`
    : '',
)

// Reloading the embedded player applies the caption preference.
// It does not request a different trailer or change its audio.
watch(subtitleLanguage, () => {
  playing.value = false
})

watch(
  () => [props.movieId, retryVersion.value] as const,
  async ([movieId], _previous, onCleanup) => {
    const controller = new AbortController()
    const timeout = window.setTimeout(
      () => controller.abort(),
      14000,
    )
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
        `/api/v1/movies/${movieId}/trailer?language=original`,
        { signal: controller.signal },
      )

      if (!response.ok) {
        throw new Error('TRAILER_REQUEST_FAILED')
      }

      const data: { trailer: Trailer | null } =
        await response.json()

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
        errorMessage.value =
          'No pudimos consultar el tráiler. Intenta de nuevo.'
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

      <label class="language-picker">
        <span>Preferencia de subtítulos</span>

        <select v-model="subtitleLanguage">
          <option
            v-for="option in subtitleOptions"
            :key="option.value"
            :value="option.value"
          >
            {{ option.label }}
          </option>
        </select>
      </label>
    </div>

    <p v-if="loading" class="trailer-message" role="status">
      Buscando el tráiler en su idioma original…
    </p>

    <div v-else-if="errorMessage" class="trailer-message">
      <p role="alert">{{ errorMessage }}</p>

      <button type="button" @click="retryVersion++">
        Reintentar
      </button>
    </div>

    <template v-else-if="trailer">
      <p class="trailer-language">{{ trailerLabel }}</p>

      <div class="video-container">
        <iframe
          v-if="playing"
          :key="`${trailer.key}-${subtitleLanguage}`"
          :src="embedUrl"
          :title="`${trailer.name} · ${trailerLabel}`"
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
          <strong>Ver tráiler en idioma original</strong>
          <span>{{ trailer.name }}</span>
        </button>
      </div>

      <p class="trailer-message">
        Los subtítulos dependen de las pistas disponibles en YouTube.
        Si no aparece el idioma elegido, revisa
        ⚙ → Subtítulos dentro del reproductor.
        Al cambiar esta preferencia, el vídeo vuelve al inicio.
      </p>

      <a
        class="youtube-link"
        :href="youtubeUrl"
        target="_blank"
        rel="noopener noreferrer"
      >
        Abrir en YouTube ↗
      </a>
    </template>

    <p v-else class="trailer-message" role="status">
      No encontramos un tráiler en el idioma original de esta película.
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
  gap: 1rem;
  margin-bottom: 1rem;
}

.trailer-heading h2 {
  margin: 0;
  font-size: 1.4rem;
}

.language-picker {
  display: grid;
  gap: 0.4rem;
  color: #bdc5d5;
  font-size: 0.9rem;
}

.language-picker select {
  width: 100%;
  min-height: 44px;
  padding: 0.65rem 2rem 0.65rem 0.85rem;
  border: 1px solid #ffffff30;
  border-radius: 10px;
  background: #141a20;
  color: #f2f3f7;
  font: inherit;
  cursor: pointer;
  color-scheme: dark;
}

.language-picker select:focus-visible,
.video-cover:focus-visible {
  outline: 2px solid #29d99b;
  outline-offset: 4px;
}

.trailer-language {
  margin-bottom: 0.8rem;
  color: #29d99b;
  font-size: 0.95rem;
}

.video-container {
  overflow: hidden;
  width: 100%;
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
  padding: 1rem;
  border: 0;
  border-radius: 0;
  background:
    radial-gradient(ellipse at center, #29d99b1a, transparent 65%),
    linear-gradient(135deg, #1c2830, #10131c);
  color: #f2f3f7;
  cursor: pointer;
}

.play-icon {
  display: grid;
  place-items: center;
  width: 56px;
  height: 56px;
  padding-left: 4px;
  border: 1px solid #29d99b60;
  border-radius: 50%;
  background: #29d99b15;
  color: #29d99b;
  font-size: 1.4rem;
}

.video-cover > span:last-child {
  display: -webkit-box;
  max-width: 100%;
  overflow: hidden;
  color: #bdc5d5;
  font-size: 0.9rem;
  overflow-wrap: anywhere;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

.youtube-link {
  display: inline-block;
  margin-top: 0.85rem;
  color: #29d99b;
  font-size: 0.95rem;
}

.trailer-message {
  padding: 1.25rem;
  border: 1px solid #ffffff20;
  border-radius: 12px;
  color: #bdc5d5;
  line-height: 1.6;
}

.trailer-message p {
  margin: 0;
}

.trailer-message button {
  margin-top: 1rem;
}

@media (max-width: 600px) {
  .language-picker {
    width: 100%;
  }
}
</style>