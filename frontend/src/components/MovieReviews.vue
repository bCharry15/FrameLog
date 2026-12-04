<script setup lang="ts">
import { onMounted, ref } from 'vue'

interface Review {
  id: number
  username: string
  display_name: string
  rating: number
  body: string
}

const props = defineProps<{ movieId: number }>()

const reviewsUrl = `/api/v1/movies/${props.movieId}/reviews`

const reviews = ref<Review[]>([])
const rating = ref<number | null>(null)
const hoveredRating = ref<number | null>(null)
const body = ref('')

const editing = ref(false)
const loading = ref(true)
const loadingMine = ref(true)
const saving = ref(false)

const loadError = ref('')
const ownReviewError = ref('')
const saveError = ref('')
const statusMessage = ref('')

const ratingFormatter = new Intl.NumberFormat('es-CO', {
  maximumFractionDigits: 1,
})

function formatRating(score: number): string {
  return ratingFormatter.format(score / 2)
}

function starFill(score: number, star: number): string {
  const fill = (score - (star - 1) * 2) * 50
  return `${Math.max(0, Math.min(100, fill))}%`
}

async function loadReviews() {
  loading.value = true
  loadError.value = ''

  try {
    const response = await fetch(reviewsUrl, {
      cache: 'no-store',
    })

    if (!response.ok) {
      throw new Error('REVIEWS_LOAD_FAILED')
    }

    const data: Review[] | null = await response.json()
    reviews.value = data ?? []
  } catch {
    loadError.value = 'No se pudieron cargar las reseñas.'
  } finally {
    loading.value = false
  }
}

async function loadMyReview() {
  if (saving.value) return

  loadingMine.value = true
  ownReviewError.value = ''

  try {
    const response = await fetch(`${reviewsUrl}/me`, {
      credentials: 'same-origin',
      cache: 'no-store',
    })

    // An anonymous visitor or a user without a review gets an empty form.
    if (response.status === 401 || response.status === 404) {
      editing.value = false
      rating.value = null
      body.value = ''
      return
    }

    if (!response.ok) {
      throw new Error('OWN_REVIEW_LOAD_FAILED')
    }

    const review: Review = await response.json()

    rating.value = review.rating
    body.value = review.body
    editing.value = true
  } catch {
    ownReviewError.value =
      'No se pudo recuperar tu reseña. Reintenta antes de editar.'
  } finally {
    loadingMine.value = false
  }
}

async function saveReview() {
  if (saving.value || loadingMine.value || ownReviewError.value) {
    return
  }

  saveError.value = ''
  statusMessage.value = ''

  const score = rating.value
  const comment = body.value.trim()

  if (score === null || !Number.isInteger(score) || score < 1 || score > 10) {
    saveError.value = 'Elige una puntuación antes de guardar.'
    return
  }

  if (!comment) {
    saveError.value = 'Escribe un comentario antes de guardar.'
    return
  }

  if (Array.from(comment).length > 2000) {
    saveError.value = 'El comentario debe tener como máximo 2000 caracteres.'
    return
  }

  saving.value = true
  hoveredRating.value = null

  try {
    const response = await fetch(`${reviewsUrl}/me`, {
      method: 'PUT',
      credentials: 'same-origin',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        rating: score,
        body: comment,
      }),
    })

    if (response.status === 401) {
      saveError.value = 'Inicia sesión para guardar tu reseña.'
      return
    }

    if (!response.ok) {
      throw new Error('REVIEW_SAVE_FAILED')
    }

    const saved: Review = await response.json()

    rating.value = saved.rating
    body.value = saved.body

    statusMessage.value = editing.value
      ? 'Los cambios se guardaron.'
      : 'Tu reseña se guardó.'

    editing.value = true
    await loadReviews()
  } catch {
    saveError.value = 'No se pudo guardar tu reseña. Intenta de nuevo.'
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  void loadReviews()
  void loadMyReview()
})
</script>

<template>
  <section class="movie-reviews">
    <h2>Reseñas en FrameLog</h2>

    <form @submit.prevent="saveReview">
      <h3>{{ editing ? 'Editar mi reseña' : 'Escribe tu reseña' }}</h3>

      <p v-if="loadingMine" role="status">Buscando tu reseña…</p>

      <div v-if="ownReviewError" class="feedback">
        <p role="alert">{{ ownReviewError }}</p>
        <button
          type="button"
          :disabled="loadingMine || saving"
          @click="loadMyReview"
        >
          Reintentar
        </button>
      </div>

      <p v-if="editing">
        Esta es tu reseña actual. Puedes cambiar las estrellas y el comentario.
      </p>
      <p v-else>
        Si ya reseñaste esta película, al guardar actualizarás tu reseña.
      </p>

      <fieldset :disabled="saving || loadingMine || !!ownReviewError">
        <legend>Puntuación</legend>

        <div class="star-picker" @pointerleave="hoveredRating = null">
          <div v-for="star in 5" :key="star" class="star-option">
            <span class="star-preview" aria-hidden="true">
              <span
                class="rating-star"
                :style="{
                  '--fill': starFill(hoveredRating ?? rating ?? 0, star),
                }"
              >★</span>
            </span>

            <label
              v-for="half in 2"
              :key="half"
              class="star-hit"
              @pointerenter="
                hoveredRating =
                  saving || loadingMine || ownReviewError
                    ? null
                    : (star - 1) * 2 + half
              "
            >
              <input
                v-model="rating"
                type="radio"
                :name="`review-rating-${props.movieId}`"
                :value="(star - 1) * 2 + half"
                :aria-label="`${formatRating((star - 1) * 2 + half)} de 5 estrellas`"
                @change="hoveredRating = null"
                @keydown="hoveredRating = null"
              />
            </label>
          </div>
        </div>

        <p
          v-if="hoveredRating !== null || rating !== null"
          class="rating-value"
        >
          {{ formatRating(hoveredRating ?? rating ?? 0) }} de 5 estrellas
        </p>
        <p v-else class="rating-hint">
          Elige de media estrella a cinco estrellas.
        </p>
      </fieldset>

      <label class="comment-field">
        Comentario
        <textarea
          v-model="body"
          rows="4"
          maxlength="2000"
          placeholder="¿Qué te pareció la película?"
          :disabled="saving || loadingMine || !!ownReviewError"
          required
        ></textarea>
      </label>

      <button
        type="submit"
        :disabled="saving || loadingMine || !!ownReviewError"
      >
        {{
          saving
            ? 'Guardando…'
            : editing
              ? 'Guardar cambios'
              : 'Guardar reseña'
        }}
      </button>

      <p v-if="saveError" class="error-message" role="alert">
        {{ saveError }}
      </p>
      <p v-if="statusMessage" class="success-message" role="status">
        {{ statusMessage }}
      </p>
    </form>

    <p v-if="loading" role="status">Cargando reseñas…</p>

    <div v-else-if="loadError" class="feedback">
      <p class="error-message" role="alert">{{ loadError }}</p>
      <button type="button" @click="loadReviews">Reintentar</button>
    </div>

    <p v-else-if="reviews.length === 0">
      Todavía no hay reseñas para esta película.
    </p>

    <ul v-else class="review-list">
      <li v-for="review in reviews" :key="review.id">
        <div class="review-header">
          <strong>{{ review.display_name || review.username }}</strong>

          <span class="review-rating">
            <span aria-hidden="true">
              <span
                v-for="star in 5"
                :key="star"
                class="rating-star"
                :style="{
                  '--fill': starFill(review.rating, star),
                }"
              >★</span>
            </span>
            {{ formatRating(review.rating) }} de 5 estrellas
          </span>
        </div>

        <p class="review-body">{{ review.body }}</p>
      </li>
    </ul>
  </section>
</template>

<style scoped>
.movie-reviews {
  display: grid;
  gap: 1rem;
  min-width: 0;
  margin-block: 2rem;
}

.movie-reviews :is(h2, h3, p, ul) {
  margin: 0;
}

form,
.review-list li {
  min-width: 0;
  padding: 1rem;
  border: 1px solid #303542;
  border-radius: 12px;
  background: #181b22;
}

form,
.comment-field,
.review-list,
.feedback {
  display: grid;
  gap: 0.75rem;
}

fieldset {
  min-width: 0;
  margin: 0;
  padding: 0;
  border: 0;
}

legend {
  padding: 0;
}

.star-picker {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  width: min(100%, 13.75rem);
  margin-block: 0.25rem;
}

.star-option {
  position: relative;
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  height: 2.75rem;
  font-size: 2rem;
  line-height: 1;
}

.star-preview {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  pointer-events: none;
}

.rating-star {
  display: inline-block;
  background: linear-gradient(
    to right,
    #ffbf47 0 var(--fill),
    #747d8d var(--fill) 100%
  );
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
}

.star-hit {
  position: relative;
  cursor: pointer;
}

.star-hit input {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  margin: 0;
  opacity: 0;
  cursor: inherit;
}

.star-hit:has(input:focus-visible) {
  outline: 2px solid #ffbf47;
  outline-offset: -2px;
  border-radius: 4px;
}

fieldset:disabled .star-hit {
  cursor: default;
}

fieldset:disabled .star-picker {
  opacity: 0.65;
}

.rating-value,
.review-rating {
  color: #ffbf47;
  font-size: 0.9rem;
}

.rating-hint {
  color: #b4bcc9;
  font-size: 0.9rem;
}

textarea {
  box-sizing: border-box;
  width: 100%;
  min-height: 7rem;
  resize: vertical;
  padding: 0.65rem;
  border: 1px solid #555b68;
  border-radius: 8px;
  background: #111318;
  color: inherit;
  font: inherit;
}

textarea:focus-visible {
  outline: 2px solid #ffbf47;
  outline-offset: 2px;
}

button {
  justify-self: start;
  padding: 0.65rem 1rem;
  border: 0;
  border-radius: 8px;
  background: #ffbf47;
  color: #111318;
  font: inherit;
  font-weight: 700;
  cursor: pointer;
}

button:focus-visible {
  outline: 2px solid #ffbf47;
  outline-offset: 3px;
}

button:disabled {
  opacity: 0.65;
  cursor: default;
}

.review-list {
  padding: 0;
  list-style: none;
}

.review-header,
.review-rating {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem;
}

.review-list .review-body {
  margin-top: 0.5rem;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.error-message {
  color: #ffaaaa;
}

.success-message {
  color: #9ee6bc;
}
</style>