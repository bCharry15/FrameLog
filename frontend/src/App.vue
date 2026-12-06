<script setup lang="ts">
import { computed, ref } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import AccountPanel from '@/components/AccountPanel.vue'
import PasswordRecovery from '@/components/PasswordRecovery.vue'

interface Account {
  id: number
  username: string
  display_name: string
}

const router = useRouter()
const route = useRoute()

const account = ref<Account | null>(null)
const signingOut = ref(false)
const logoutError = ref('')

const resetToken = computed(() => {
  const fragment = route.hash.replace(/^#/, '')
  return new URLSearchParams(fragment).get('reset_token') || ''
})

const avatarLetter = computed(() =>
  (account.value?.display_name || account.value?.username || 'F')
    .slice(0, 1)
    .toUpperCase(),
)

async function handleAuthenticated(value: Account) {
  await router.replace('/')
  account.value = value
}

async function finishPasswordRecovery() {
  account.value = null
  await router.replace('/')
}

async function signOut() {
  if (signingOut.value) return

  signingOut.value = true
  logoutError.value = ''

  try {
    const response = await fetch('/api/v1/auth/logout', {
      method: 'POST',
      credentials: 'same-origin',
      signal: AbortSignal.timeout(12000),
    })

    if (!response.ok) {
      throw new Error('SIGN_OUT_FAILED')
    }

    account.value = null
    await router.replace('/')
  } catch {
    logoutError.value = 'No pudimos cerrar sesión. Intenta de nuevo.'
  } finally {
    signingOut.value = false
  }
}
</script>

<template>
  <div class="framelog-app">
    <div v-if="!account || resetToken" class="access-page">
      <section class="access-story" aria-label="Bienvenido a FrameLog">
        <div class="access-brand">
          FrameLog<span>.</span>
        </div>

        <div class="story-content">
          <p class="story-kicker">PARA QUIENES VIVEN EL CINE</p>

          <h1>
            Los créditos terminan.<br />
            <em>La historia sigue.</em>
          </h1>

          <p class="story-description">
            Descubre tu próxima película, encuentra una favorita de siempre
            y escribe lo que te hizo sentir.
          </p>

          <div class="story-tags">
            <span>Descubre</span>
            <span>Puntúa</span>
            <span>Comparte</span>
          </div>
        </div>

        <p class="story-footer">
          Tu mirada también es parte de la película.
        </p>

        <span class="film-orbit orbit-one" aria-hidden="true"></span>
        <span class="film-orbit orbit-two" aria-hidden="true"></span>
      </section>

      <div class="access-form-area">
        <div class="access-card">
          <PasswordRecovery
            v-if="resetToken"
            :key="resetToken"
            :token="resetToken"
            @back="finishPasswordRecovery"
          />

          <AccountPanel
            v-else
            @authenticated="handleAuthenticated"
          />
        </div>
      </div>
    </div>

    <template v-else>
      <header class="app-header">
        <div class="app-header-inner">
          <RouterLink class="app-brand" to="/">
            FrameLog<span>.</span>
          </RouterLink>

          <nav class="app-navigation" aria-label="Navegación principal">
            <RouterLink to="/mi-lista">Mi lista</RouterLink>
          </nav>

          <div class="user-controls">
            <span class="user-avatar" aria-hidden="true">
              {{ avatarLetter }}
            </span>

            <span class="user-name">
              {{ account.display_name }}
            </span>

            <button
              class="logout-button"
              type="button"
              :disabled="signingOut"
              @click="signOut"
            >
              {{ signingOut ? 'Saliendo…' : 'Salir' }}
            </button>
          </div>
        </div>

        <p v-if="logoutError" class="logout-error" role="alert">
          {{ logoutError }}
        </p>
      </header>

      <RouterView v-slot="{ Component }">
        <component :is="Component" :key="account.id" />
      </RouterView>
    </template>
  </div>
</template>

<style>
.framelog-app {
  min-height: 100vh;
  background: #0b0d12;
  color: #f2f3f7;
}

.framelog-app button {
  transition:
    background-color 160ms ease,
    transform 160ms ease;
}

.framelog-app a {
  text-underline-offset: 4px;
}

.access-page {
  display: grid;
  grid-template-columns: 1.1fr 1fr;
  min-height: 100vh;
}

.access-story {
  position: relative;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  overflow: hidden;
  isolation: isolate;
  padding: clamp(2rem, 5vw, 5rem);
  background:
    radial-gradient(ellipse at 10% 95%, #a4622638, transparent 55%),
    radial-gradient(ellipse at 90% 20%, #38427c55, transparent 55%),
    linear-gradient(145deg, #171a29, #0c0e15 75%);
}

.access-brand,
.app-brand {
  color: #f8f7f3;
  font-size: 1.8rem;
  font-weight: 900;
  letter-spacing: -0.07em;
  text-decoration: none;
}

.access-brand span,
.app-brand span {
  color: #ffca65;
}

.story-content {
  position: relative;
  z-index: 1;
  padding-block: 5rem;
}

.story-kicker {
  margin-bottom: 1.5rem;
  color: #ffca65;
  font-size: 0.7rem;
  letter-spacing: 0.18em;
}

.story-content h1 {
  max-width: 650px;
  font-size: clamp(2.6rem, 4.5vw, 5rem);
  line-height: 1.08;
  letter-spacing: -0.06em;
}

.story-content em {
  color: #ffca65;
  font-family: Georgia, serif;
  font-weight: 400;
}

.story-description {
  max-width: 380px;
  margin-top: 1.75rem;
  color: #aeb4c6;
  line-height: 1.8;
}

.story-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 0.6rem;
  margin-top: 2rem;
}

.story-tags span {
  padding: 0.45rem 0.85rem;
  border: 1px solid #ffffff21;
  border-radius: 999px;
  color: #d8dce5;
  font-size: 0.75rem;
}

.story-footer {
  color: #858da2;
  font-size: 0.75rem;
}

.film-orbit {
  position: absolute;
  z-index: -1;
  width: 38rem;
  height: 38rem;
  border: 1px solid #ffca6514;
  border-radius: 50%;
  pointer-events: none;
}

.orbit-one {
  right: -22rem;
  bottom: -10rem;
}

.orbit-two {
  right: -17rem;
  bottom: -15rem;
}

.access-form-area {
  display: grid;
  place-items: center;
  padding: 3rem 1.5rem;
}

.access-card {
  width: min(100%, 400px);
  min-width: 0;
}

.app-header {
  position: sticky;
  top: 0;
  z-index: 20;
  border-bottom: 1px solid #ffffff12;
  background: #0b0d12f0;
  backdrop-filter: blur(16px);
}

.app-header-inner {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 1.5rem;
  max-width: 1328px;
  margin-inline: auto;
  padding: 1rem 1.5rem;
}

.app-navigation a {
  color: #c3c8d4;
  font-size: 0.85rem;
  text-decoration: none;
}

.user-controls {
  display: flex;
  align-items: center;
  gap: 0.7rem;
  margin-left: auto;
}

.user-avatar {
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  border: 1px solid #ffca6540;
  border-radius: 50%;
  background: #ffca6512;
  color: #ffca65;
  font-size: 0.8rem;
  font-weight: 700;
}

.user-name {
  max-width: 160px;
  overflow: hidden;
  color: #c3c8d4;
  font-size: 0.8rem;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.logout-button {
  margin: 0;
  padding: 0.45rem 0.8rem;
  border: 1px solid #343846;
  border-radius: 8px;
  background: transparent;
  color: #e4e5eb;
  font-size: 0.8rem;
}

.logout-button:disabled {
  opacity: 0.55;
  cursor: default;
}

.logout-error {
  padding: 0 1.5rem 0.75rem;
  color: #ffaaaa;
  text-align: center;
}

@media (max-width: 850px) {
  .access-page {
    grid-template-columns: 1fr;
  }

  .access-story {
    padding: 2rem;
  }

  .story-content {
    padding-block: 2.5rem;
  }

  .story-content h1 {
    font-size: clamp(2.4rem, 8vw, 4rem);
  }

  .story-footer {
    display: none;
  }
}

@media (max-width: 540px) {
  .user-name {
    display: none;
  }

  .app-header-inner {
    gap: 1rem;
    padding-inline: 1rem;
  }

  .app-brand {
    font-size: 1.5rem;
  }
}

@media (prefers-reduced-motion: reduce) {
  .framelog-app *,
  .framelog-app *::before,
  .framelog-app *::after {
    animation: none !important;
    transition: none !important;
    scroll-behavior: auto !important;
  }
}
</style>