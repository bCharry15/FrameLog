<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import {
  getWatchlistStatus,
  removeFromWatchlist,
  saveToWatchlist,
  watchlistErrorMessage,
} from '@/services/watchlistService'

const props = defineProps<{ movieId: number }>()

const saved = ref(false)
const checking = ref(true)
const busy = ref(false)
const statusKnown = ref(false)
const errorMessage = ref('')
const statusMessage = ref('')
const retryVersion = ref(0)

let version = 0

onBeforeUnmount(() => {
  version++
})

watch(
  () => [props.movieId, retryVersion.value] as const,
  async ([movieId], _previous, onCleanup) => {
    const currentVersion = ++version

    onCleanup(() => {
      version++
    })

    saved.value = false
    checking.value = true
    busy.value = false
    statusKnown.value = false
    errorMessage.value = ''
    statusMessage.value = ''

    try {
      const result = await getWatchlistStatus(movieId)

      if (currentVersion !== version) return

      saved.value = result
      statusKnown.value = true
    } catch (error) {
      if (currentVersion !== version) return

      errorMessage.value = watchlistErrorMessage(error)
    } finally {
      if (currentVersion === version) {
        checking.value = false
      }
    }
  },
  { immediate: true },
)

async function toggleWatchlist() {
  if (checking.value || busy.value || !statusKnown.value) return

  const currentVersion = version
  const movieId = props.movieId
  const shouldSave = !saved.value

  busy.value = true
  errorMessage.value = ''
  statusMessage.value = ''

  try {
    if (shouldSave) {
      await saveToWatchlist(movieId)
    } else {
      await removeFromWatchlist(movieId)
    }

    if (currentVersion !== version) return

    saved.value = shouldSave
    statusMessage.value = shouldSave
      ? 'Película guardada en tu lista.'
      : 'Película retirada de tu lista.'
  } catch (error) {
    if (currentVersion !== version) return

    // Recheck before another mutation in case the response was lost.
    statusKnown.value = false
    errorMessage.value = watchlistErrorMessage(error)
  } finally {
    if (currentVersion === version) {
      busy.value = false
    }
  }
}
</script>

<template>
  <section class="watchlist-control" aria-label="Guardar película">
    <div class="watchlist-actions">
      <button
        class="watchlist-button"
        :class="{ saved }"
        type="button"
        :disabled="checking || busy || !statusKnown"
        :aria-pressed="saved"
        @click="toggleWatchlist"
      >
        <template v-if="checking">Consultando tu lista…</template>
        <template v-else-if="busy">Un momento…</template>
        <template v-else-if="saved">✓ En mi lista · Quitar</template>
        <template v-else>＋ Quiero verla</template>
      </button>

      <RouterLink class="list-link" to="/mi-lista">
        Ver mi lista →
      </RouterLink>
    </div>

    <p v-if="statusMessage" class="success-message" role="status">
      {{ statusMessage }}
    </p>

    <div v-if="errorMessage" class="error-area">
      <p class="error-message" role="alert">{{ errorMessage }}</p>
      <button
        class="retry-button"
        type="button"
        :disabled="checking || busy"
        @click="retryVersion++"
      >
        Reintentar
      </button>
    </div>
  </section>
</template>

<style scoped>
.watchlist-control {
  margin-top: 1.5rem;
}

.watchlist-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 1rem;
}

.watchlist-button {
  margin: 0;
  padding: 0.8rem 1.1rem;
  border: 1px solid #ffca65;
  border-radius: 10px;
  background: #ffca65;
  color: #17130b;
  font: inherit;
  font-weight: 700;
  cursor: pointer;
}

.watchlist-button.saved {
  border-color: #ffca6555;
  background: #ffca6512;
  color: #ffca65;
}

button:disabled {
  opacity: 0.6;
  cursor: wait;
}

.list-link {
  color: #c1c8d6;
  font-size: 0.85rem;
  text-decoration: none;
}

.list-link:hover {
  color: #ffca65;
}

.success-message,
.error-message {
  margin: 0.75rem 0 0;
  font-size: 0.85rem;
}

.success-message {
  color: #9ee6b8;
}

.error-message {
  color: #ffaaaa;
}

.retry-button {
  margin-top: 0.5rem;
  padding: 0.4rem 0.75rem;
  border: 1px solid #414b60;
  border-radius: 8px;
  background: transparent;
  color: #f2f3f7;
  font: inherit;
  cursor: pointer;
}
</style>