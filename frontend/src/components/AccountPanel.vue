<script setup lang="ts">
import { onMounted, ref } from 'vue'
import PasswordRecovery from '@/components/PasswordRecovery.vue'

interface Account {
  id: number
  username: string
  display_name: string
}

const emit = defineEmits<{
  authenticated: [account: Account]
}>()

const mode = ref<'login' | 'register'>('login')
const username = ref('')
const displayName = ref('')
const email = ref('')
const password = ref('')

const checkingSession = ref(true)
const busy = ref(false)
const showPassword = ref(false)
const recoveryNotice = ref(false)

const errorMessage = ref('')
const successMessage = ref('')

const registrationErrors: Record<string, string> = {
  ACCOUNT_EXISTS: 'Ese correo o nombre de usuario ya está en uso.',
  INVALID_USERNAME: 'Usa entre 3 y 30 letras, números o guiones bajos.',
  INVALID_DISPLAY_NAME: 'Escribe un nombre visible de 1 a 80 caracteres.',
  INVALID_EMAIL: 'Escribe un correo válido.',
  INVALID_PASSWORD: 'Usa una contraseña de 15 a 128 caracteres.',
}

async function authRequest(path: string, options: RequestInit = {}) {
  return fetch(`/api/v1/auth${path}`, {
    ...options,
    credentials: 'same-origin',
    cache: 'no-store',
    signal: AbortSignal.timeout(12000),
  })
}

function switchMode() {
  if (busy.value) return

  mode.value = mode.value === 'login' ? 'register' : 'login'
  password.value = ''
  showPassword.value = false
  errorMessage.value = ''
  successMessage.value = ''
  recoveryNotice.value = false
}

function openRecovery() {
  if (busy.value) return

  password.value = ''
  showPassword.value = false
  errorMessage.value = ''
  successMessage.value = ''
  recoveryNotice.value = true
}

function closeRecovery() {
  recoveryNotice.value = false
  mode.value = 'login'
  errorMessage.value = ''
  successMessage.value = ''
}

async function checkSession() {
  checkingSession.value = true
  errorMessage.value = ''

  try {
    const response = await authRequest('/me')

    if (response.status === 401) return

    if (!response.ok) {
      throw new Error('SESSION_CHECK_FAILED')
    }

    const account: Account = await response.json()
    emit('authenticated', account)
  } catch {
    errorMessage.value =
      'No pudimos comprobar tu sesión. Puedes intentar iniciar sesión.'
  } finally {
    checkingSession.value = false
  }
}

async function submit() {
  if (busy.value || checkingSession.value) return

  busy.value = true
  errorMessage.value = ''
  successMessage.value = ''

  const registering = mode.value === 'register'

  const credentials = {
    email: email.value.trim(),
    password: password.value,
  }

  const payload = registering
    ? {
        ...credentials,
        username: username.value.trim(),
        display_name: displayName.value.trim(),
      }
    : credentials

  try {
    const response = await authRequest(
      registering ? '/register' : '/login',
      {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(payload),
      },
    )

    if (!response.ok) {
      if (registering) {
        const data = await response.json().catch(() => null)

        errorMessage.value =
          registrationErrors[data?.error?.code] ??
          'No pudimos crear tu cuenta. Intenta de nuevo.'
      } else {
        errorMessage.value =
          response.status === 401
            ? 'El correo o la contraseña no son correctos.'
            : 'No pudimos iniciar sesión. Intenta de nuevo.'
      }

      return
    }

    if (registering) {
      mode.value = 'login'
      username.value = ''
      displayName.value = ''
      successMessage.value = 'Cuenta creada. Ya puedes iniciar sesión.'
    } else {
      const account: Account = await response.json()
      emit('authenticated', account)
    }

    password.value = ''
    showPassword.value = false
  } catch {
    errorMessage.value =
      'No pudimos conectar con FrameLog. Comprueba que el backend esté ejecutándose.'
  } finally {
    busy.value = false
  }
}

onMounted(checkSession)
</script>

<template>
  <section class="access-panel" :aria-busy="checkingSession || busy">
    <template v-if="checkingSession">
      <p class="access-eyebrow">FRAMELOG</p>
      <h2>Preparando tu entrada…</h2>
      <p class="access-description" role="status">
        Comprobando tu sesión.
      </p>
    </template>

    <PasswordRecovery
      v-else-if="recoveryNotice"
      @back="closeRecovery"
    />

    <template v-else>
      <p class="access-eyebrow">
        {{
          mode === 'login'
            ? 'TU PRÓXIMA HISTORIA EMPIEZA AQUÍ'
            : 'HAZ ESPACIO PARA EL CINE'
        }}
      </p>

      <h2>
        {{ mode === 'login' ? 'Vuelve a tu butaca.' : 'Crea tu cuenta.' }}
      </h2>

      <p class="access-description">
        {{
          mode === 'login'
            ? 'Entra, descubre una película y deja tu propia reseña.'
            : 'Un lugar para las películas que viste y las historias que te dejaron.'
        }}
      </p>

      <form class="access-form" @submit.prevent="submit">
        <template v-if="mode === 'register'">
          <label>
            Nombre de usuario
            <input
              v-model="username"
              autocomplete="username"
              placeholder="Tu nombre en FrameLog"
              pattern="[a-zA-Z0-9_]{3,30}"
              title="Entre 3 y 30 letras, números o guiones bajos"
              maxlength="30"
              :disabled="busy"
              required
            />
          </label>

          <label>
            Nombre visible
            <input
              v-model="displayName"
              autocomplete="nickname"
              placeholder="¿Cómo quieres aparecer?"
              maxlength="80"
              :disabled="busy"
              required
            />
          </label>
        </template>

        <label>
          Correo electrónico
          <input
            v-model="email"
            type="email"
            :autocomplete="mode === 'register' ? 'email' : 'username'"
            placeholder="tu@correo.com"
            maxlength="254"
            :disabled="busy"
            required
          />
        </label>

        <label>
          Contraseña
          <span class="password-field">
            <input
              :key="mode"
              v-model="password"
              :type="showPassword ? 'text' : 'password'"
              :autocomplete="
                mode === 'register' ? 'new-password' : 'current-password'
              "
              :minlength="mode === 'register' ? 15 : undefined"
              :maxlength="mode === 'register' ? 128 : undefined"
              :disabled="busy"
              placeholder="Tu contraseña"
              required
            />

            <button
              class="password-toggle"
              type="button"
              :disabled="busy"
              :aria-pressed="showPassword"
              @click="showPassword = !showPassword"
            >
              {{ showPassword ? 'Ocultar' : 'Mostrar' }}
            </button>
          </span>
        </label>

        <p v-if="mode === 'register'" class="field-hint">
          Usa una contraseña de 15 a 128 caracteres.
        </p>

        <button
          v-if="mode === 'login'"
          class="text-button recovery-button"
          type="button"
          :disabled="busy"
          @click="openRecovery"
        >
          ¿Olvidaste tu contraseña?
        </button>

        <p v-if="errorMessage" class="error-message" role="alert">
          {{ errorMessage }}
        </p>

        <p v-if="successMessage" class="success-message" role="status">
          {{ successMessage }}
        </p>

        <button class="access-submit" type="submit" :disabled="busy">
          {{
            busy
              ? 'Un momento…'
              : mode === 'login'
                ? 'Entrar a FrameLog →'
                : 'Crear mi cuenta →'
          }}
        </button>
      </form>

      <div class="access-switch">
        <span>
          {{ mode === 'login' ? '¿Primera vez por aquí?' : '¿Ya tienes cuenta?' }}
        </span>

        <button
          class="text-button"
          type="button"
          :disabled="busy"
          @click="switchMode"
        >
          {{ mode === 'login' ? 'Crear una cuenta' : 'Iniciar sesión' }}
        </button>
      </div>
    </template>
  </section>
</template>

<style scoped>
.access-panel {
  width: 100%;
}

.access-eyebrow {
  margin-bottom: 1rem;
  color: #ffca65;
  font-size: 0.68rem;
  font-weight: 700;
  letter-spacing: 0.15em;
}

h2 {
  margin: 0;
  color: #faf8f4;
  font-size: clamp(1.8rem, 4vw, 2.5rem);
  line-height: 1.15;
  letter-spacing: -0.04em;
}

.access-description {
  margin-top: 1rem;
  color: #a8adbc;
  font-size: 0.95rem;
  line-height: 1.7;
}

.access-form {
  display: grid;
  gap: 1.1rem;
  margin-top: 2rem;
}

label {
  display: grid;
  gap: 0.5rem;
  color: #e4e5eb;
  font-size: 0.85rem;
}

input {
  box-sizing: border-box;
  width: 100%;
  min-width: 0;
  padding: 0.9rem 1rem;
  border: 1px solid #343846;
  border-radius: 10px;
  background: #10131b;
  color: #fff;
  font: inherit;
}

.password-field {
  display: flex;
  align-items: center;
  overflow: hidden;
  border: 1px solid #343846;
  border-radius: 10px;
  background: #10131b;
}

.password-field input {
  border: 0;
  border-radius: 0;
}

.password-toggle {
  flex-shrink: 0;
  margin: 0;
  padding: 0.8rem;
  border: 0;
  background: transparent;
  color: #c3c8d3;
  font-size: 0.75rem;
}

.text-button {
  margin: 0;
  padding: 0;
  border: 0;
  background: transparent;
  color: #ffca65;
  font: inherit;
  cursor: pointer;
}

.recovery-button {
  justify-self: end;
  font-size: 0.8rem;
}

.access-submit {
  width: 100%;
  margin: 0.25rem 0 0;
  padding: 1rem;
  border: 0;
  border-radius: 10px;
  background: #ffca65;
  color: #17130d;
  font: inherit;
  font-weight: 800;
  cursor: pointer;
}

.access-switch {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 0.5rem;
  margin-top: 1.75rem;
  color: #a8adbc;
  font-size: 0.85rem;
}

.field-hint {
  color: #a8adbc;
  font-size: 0.8rem;
  line-height: 1.6;
}

.error-message {
  color: #ffaaaa;
  font-size: 0.85rem;
}

.success-message {
  color: #9ee6bc;
  font-size: 0.85rem;
}

button:disabled {
  opacity: 0.55;
  cursor: default;
}
</style>