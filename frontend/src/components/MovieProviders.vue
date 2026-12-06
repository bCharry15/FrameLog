<script setup lang="ts">
import { computed, ref, watch } from 'vue'

interface Provider {
  provider_id: number
  provider_name: string
  logo_path: string | null
  display_priority?: number
}

interface MovieProvidersResponse {
  country?: string
  link?: string
  flatrate?: Provider[]
  rent?: Provider[]
  buy?: Provider[]
  free?: Provider[]
  ads?: Provider[]
}

interface ProviderGroup {
  key: string
  title: string
  description: string
  providers: Provider[]
}

const props = defineProps<{
  movieId: number
}>()

const availability = ref<MovieProvidersResponse | null>(null)
const loading = ref(true)
const errorMessage = ref('')
const retryVersion = ref(0)
const failedLogos = ref<Record<number, boolean>>({})

function normalizeProviders(items: Provider[] | undefined): Provider[] {
  if (!Array.isArray(items)) return []

  const unique = new Map<number, Provider>()

  for (const provider of items) {
    if (
      Number.isInteger(provider.provider_id) &&
      typeof provider.provider_name === 'string' &&
      provider.provider_name.trim()
    ) {
      unique.set(provider.provider_id, provider)
    }
  }

  return [...unique.values()].sort(
    (a, b) =>
      (a.display_priority ?? 999) - (b.display_priority ?? 999) ||
      a.provider_name.localeCompare(b.provider_name, 'es'),
  )
}

const groups = computed<ProviderGroup[]>(() => {
  const data = availability.value

  if (!data) return []

  const options: ProviderGroup[] = [
    {
      key: 'flatrate',
      title: 'Con suscripción',
      description: 'Disponible mediante una suscripción a la plataforma.',
      providers: normalizeProviders(data.flatrate),
    },
    {
      key: 'rent',
      title: 'Alquilar',
      description: 'Acceso temporal mediante un pago por la película.',
      providers: normalizeProviders(data.rent),
    },
    {
      key: 'buy',
      title: 'Comprar',
      description: 'Opciones de compra digital.',
      providers: normalizeProviders(data.buy),
    },
    {
      key: 'free',
      title: 'Gratis',
      description: 'Opciones indicadas como gratuitas por el proveedor.',
      providers: normalizeProviders(data.free),
    },
    {
      key: 'ads',
      title: 'Gratis con anuncios',
      description: 'Opciones de reproducción con publicidad.',
      providers: normalizeProviders(data.ads),
    },
  ]

  return options.filter((group) => group.providers.length > 0)
})

const availabilityLink = computed(() => {
  const link = availability.value?.link

  if (!link) return ''

  try {
    const url = new URL(link)

    if (
      url.protocol !== 'https:' ||
      !['www.themoviedb.org', 'themoviedb.org'].includes(url.hostname) ||
      url.username ||
      url.password
    ) {
      return ''
    }

    return url.href
  } catch {
    return ''
  }
})

function providerLogo(provider: Provider): string {
  const path = provider.logo_path

  if (
    !path ||
    !/^\/[a-zA-Z0-9._-]+$/.test(path) ||
    failedLogos.value[provider.provider_id]
  ) {
    return ''
  }

  return `https://image.tmdb.org/t/p/w92${path}`
}

function markLogoFailed(providerId: number) {
  failedLogos.value[providerId] = true
}

watch(
  () => [props.movieId, retryVersion.value] as const,
  async ([movieId], _previous, onCleanup) => {
    let active = true
    const controller = new AbortController()

    const timeout = setTimeout(() => {
      controller.abort()
    }, 12000)

    onCleanup(() => {
      active = false
      clearTimeout(timeout)
      controller.abort()
    })

    availability.value = null
    failedLogos.value = {}
    loading.value = true
    errorMessage.value = ''

    try {
      if (!Number.isSafeInteger(movieId) || movieId < 1) {
        throw new Error('INVALID_MOVIE_ID')
      }

      const response = await fetch(
        `/api/v1/movies/${movieId}/providers`,
        {
          credentials: 'same-origin',
          signal: controller.signal,
        },
      )

      if (!response.ok) {
        throw new Error('PROVIDERS_REQUEST_FAILED')
      }

      const data: MovieProvidersResponse = await response.json()

      if (!data || typeof data !== 'object' || Array.isArray(data)) {
        throw new Error('INVALID_PROVIDERS_RESPONSE')
      }

      if (!active) return

      availability.value = data
    } catch {
      if (!active) return

      errorMessage.value =
        'No pudimos consultar dónde verla. Intenta nuevamente.'
    } finally {
      clearTimeout(timeout)

      if (active) {
        loading.value = false
      }
    }
  },
  { immediate: true },
)
</script>

<template>
  <section
    class="providers-section"
    :aria-labelledby="`providers-heading-${movieId}`"
    :aria-busy="loading"
  >
    <header class="providers-header">
      <div>
        <p class="eyebrow">TU PRÓXIMA NOCHE DE CINE</p>

        <h2 :id="`providers-heading-${movieId}`">
          Dónde verla<span>.</span>
        </h2>
      </div>

      <span class="country-badge">
        <span class="country-dot" aria-hidden="true"></span>
        Colombia
      </span>
    </header>

    <div v-if="loading" class="status-panel" role="status">
      <span class="status-symbol" aria-hidden="true">✦</span>
      <p>Buscando opciones para verla en Colombia…</p>
    </div>

    <div v-else-if="errorMessage" class="status-panel">
      <p class="error-message" role="alert">
        {{ errorMessage }}
      </p>

      <button
        class="retry-button"
        type="button"
        @click="retryVersion++"
      >
        Reintentar
      </button>
    </div>

    <template v-else>
      <div v-if="groups.length === 0" class="empty-panel">
        <span class="status-symbol" aria-hidden="true">◇</span>

        <div>
          <h3>Todavía no tenemos opciones registradas</h3>
          <p>
            No encontramos disponibilidad informada para Colombia.
            Puede que la película siga en cines o que los datos aún
            no estén actualizados.
          </p>
        </div>
      </div>

      <div v-else class="provider-groups">
        <section
          v-for="group in groups"
          :key="group.key"
          class="provider-group"
          :aria-labelledby="`provider-${movieId}-${group.key}`"
        >
          <div class="group-heading">
            <h3 :id="`provider-${movieId}-${group.key}`">
              {{ group.title }}
            </h3>

            <p>{{ group.description }}</p>
          </div>

          <ul class="provider-list">
            <li
              v-for="provider in group.providers"
              :key="provider.provider_id"
              class="provider-card"
            >
              <div class="provider-logo">
                <img
                  v-if="providerLogo(provider)"
                  :src="providerLogo(provider)"
                  alt=""
                  loading="lazy"
                  decoding="async"
                  @error="markLogoFailed(provider.provider_id)"
                />

                <span v-else aria-hidden="true">
                  {{ provider.provider_name.charAt(0).toUpperCase() }}
                </span>
              </div>

              <span class="provider-name">
                {{ provider.provider_name }}
              </span>
            </li>
          </ul>
        </section>
      </div>

      <div
        v-if="groups.length > 0 && availabilityLink"
        class="availability-action"
      >
        <a
          class="availability-link"
          :href="availabilityLink"
          target="_blank"
          rel="noopener noreferrer"
        >
          Consultar opciones en TMDB
          <span aria-hidden="true">↗</span>
          <span class="sr-only"> — abre una pestaña nueva</span>
        </a>

        <p>
          Desde allí puedes consultar los enlaces a las plataformas.
        </p>
      </div>

      <p class="availability-note">
        La disponibilidad y las condiciones pueden cambiar.
        Confirma los detalles en la plataforma antes de suscribirte,
        alquilar o comprar.
      </p>
    </template>

    <footer class="providers-attribution">
      <p>
        Disponibilidad proporcionada por
        <a
          href="https://www.justwatch.com/co"
          target="_blank"
          rel="noopener noreferrer"
        >
          JustWatch<span class="sr-only"> — abre una pestaña nueva</span>
        </a>
        a través de
        <a
          href="https://www.themoviedb.org/"
          target="_blank"
          rel="noopener noreferrer"
        >
          TMDB<span class="sr-only"> — abre una pestaña nueva</span>
        </a>.
      </p>
    </footer>
  </section>
</template>

<style scoped>
.providers-section {
  margin-top: 2.5rem;
  padding: clamp(1.25rem, 3vw, 2rem);
  border: 1px solid #ffffff16;
  border-radius: 20px;
  background:
    radial-gradient(ellipse at top right, #80602a20, transparent 65%),
    linear-gradient(145deg, #181e2b, #10151e);
}

.providers-header {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 1rem;
  margin-bottom: 1.75rem;
}

.eyebrow {
  margin: 0 0 0.6rem;
  color: #ffd079;
  font-size: 0.72rem;
  font-weight: 800;
  line-height: 1.6;
  letter-spacing: 0.14em;
}

.providers-header h2 {
  margin: 0;
  color: #faf8f3;
  font-size: clamp(1.8rem, 3vw, 2.5rem);
  line-height: 1.15;
  letter-spacing: -0.045em;
}

.providers-header h2 span {
  color: #ffd079;
}

.country-badge {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.55rem 0.85rem;
  border: 1px solid #ffffff20;
  border-radius: 999px;
  background: #ffffff05;
  color: #e1e6ee;
  font-size: 0.9rem;
}

.country-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #ffd079;
}

.provider-groups {
  display: grid;
  gap: 1.75rem;
}

.provider-group + .provider-group {
  padding-top: 1.5rem;
  border-top: 1px solid #ffffff12;
}

.group-heading h3 {
  margin: 0;
  color: #f2f3f7;
  font-size: 1.15rem;
  font-weight: 750;
}

.group-heading p {
  margin: 0.45rem 0 1rem;
  color: #aeb9cb;
  font-size: 0.9rem;
  line-height: 1.7;
}

.provider-list {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(165px, 100%), 1fr));
  gap: 0.75rem;
  margin: 0;
  padding: 0;
  list-style: none;
}

.provider-card {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  min-width: 0;
  padding: 0.85rem;
  border: 1px solid #ffffff14;
  border-radius: 12px;
  background: #ffffff04;
}

.provider-logo {
  display: grid;
  place-items: center;
  flex: 0 0 46px;
  width: 46px;
  height: 46px;
  overflow: hidden;
  border: 1px solid #ffffff15;
  border-radius: 10px;
  background: #242b3a;
  color: #ffd079;
  font-size: 1.4rem;
  font-weight: 800;
}

.provider-logo img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.provider-name {
  color: #e8ebf1;
  font-size: 0.95rem;
  font-weight: 650;
  line-height: 1.5;
  overflow-wrap: anywhere;
}

.availability-action {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.8rem 1rem;
  margin-top: 1.75rem;
}

.availability-link {
  display: inline-flex;
  justify-content: center;
  align-items: center;
  gap: 0.9rem;
  min-height: 48px;
  padding: 0.8rem 1.1rem;
  border: 1px solid #ffd079;
  border-radius: 10px;
  background: linear-gradient(135deg, #ffdc91, #f6b94e);
  color: #21180a;
  font-size: 0.95rem;
  font-weight: 800;
  text-decoration: none;
}

.availability-link:hover {
  background: #ffe1a6;
}

.availability-action p {
  max-width: 35ch;
  margin: 0;
  color: #aeb9cb;
  font-size: 0.85rem;
  line-height: 1.7;
}

.availability-note {
  margin: 1.25rem 0 0;
  color: #aeb9cb;
  font-size: 0.85rem;
  line-height: 1.8;
}

.status-panel {
  display: grid;
  justify-items: center;
  gap: 1rem;
  padding: 2.5rem 1rem;
  border: 1px solid #ffffff10;
  border-radius: 14px;
  background: #0b101a66;
  color: #c1cad9;
  text-align: center;
}

.status-panel p {
  margin: 0;
  line-height: 1.7;
}

.status-symbol {
  color: #ffd079;
  font-size: 2rem;
}

.retry-button {
  min-height: 44px;
  margin: 0;
  padding: 0.65rem 1rem;
  border: 1px solid #465169;
  border-radius: 9px;
  background: transparent;
  color: #f2f3f7;
  font: inherit;
  cursor: pointer;
}

.retry-button:hover {
  border-color: #ffd079;
  color: #ffd079;
}

.error-message {
  color: #ffb0b0;
}

.empty-panel {
  display: flex;
  align-items: flex-start;
  gap: 1rem;
  padding: 1.25rem;
  border: 1px solid #ffffff12;
  border-radius: 14px;
  background: #ffffff03;
}

.empty-panel h3 {
  margin: 0;
  color: #e6eaf2;
  font-size: 1.05rem;
}

.empty-panel p {
  margin: 0.6rem 0 0;
  color: #aeb9cb;
  font-size: 0.95rem;
  line-height: 1.8;
}

.providers-attribution {
  margin-top: 1.5rem;
  padding-top: 1rem;
  border-top: 1px solid #ffffff12;
}

.providers-attribution p {
  margin: 0;
  color: #9eabc0;
  font-size: 0.8rem;
  line-height: 1.8;
}

.providers-attribution a {
  color: #ffd079;
  text-underline-offset: 3px;
}

.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(50%);
  white-space: nowrap;
}

a:focus-visible,
button:focus-visible {
  outline: 2px solid #ffd079;
  outline-offset: 4px;
}

@media (max-width: 600px) {
  .providers-section {
    padding: 1.15rem;
    border-radius: 16px;
  }

  .provider-list {
    grid-template-columns: minmax(0, 1fr);
  }

  .empty-panel {
    flex-direction: column;
  }

  .availability-link {
    width: 100%;
  }
}
</style>