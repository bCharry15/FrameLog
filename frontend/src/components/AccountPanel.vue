<script setup lang="ts">
import { onMounted, ref } from 'vue'

interface Account {
  id: number
  username: string
  display_name: string
}

type Mode = 'login' | 'register'

const emit = defineEmits<{
  'session-changed': []
}>()

const authPath = '/api/v1/auth'
const mode = ref<Mode>('login')
const account = ref<Account | null>(null)
const username = ref('')
const displayName = ref('')
const email = ref('')
const password = ref('')
const isBusy = ref(true)
const errorMessage = ref('')
const successMessage = ref('')

const registrationErrors: Record<string, string> = {
  ACCOUNT_EXISTS: 'Ese correo o nombre de usuario ya está en uso.',
  INVALID_USERNAME: 'Usa entre 3 y 30 letras, números o guiones bajos.',
  INVALID_DISPLAY_NAME: 'Escribe un nombre visible de 1 a 80 caracteres.',
  INVALID_EMAIL: 'Escribe un correo válido.',
  INVALID_PASSWORD: 'Usa una contraseña de 15 a 128 caracteres.',
}

function switchMode() {
  if (isBusy.value) return

  mode.value = mode.value === 'login' ? 'register' : 'login'
  password.value = ''
  errorMessage.value = ''
  successMessage.value = ''
}

async function authRequest(path: string, options: RequestInit = {}) {
  return fetch(`${authPath}${path}`, {
    ...options,
    credentials: 'same-origin',
    cache: 'no-store',
    signal: AbortSignal.timeout(12000),
  })
}

async function loadAccount() {
  try {
    const response = await authRequest('/me')

    if (response.status === 401) {
      account.value = null
      emit('session-changed')
      return
    }

    if (!response.ok) {
      throw new Error('SESSION_CHECK_FAILED')
    }

    account.value = await response.json()
    emit('session-changed')
  } catch {
    errorMessage.value = 'No pudimos comprobar tu sesión. Recarga la página.'
  } finally {
    isBusy.value = false
  }
}

async function submitAccount() {
  if (isBusy.value) return

  isBusy.value = true
  errorMessage.value = ''
  successMessage.value = ''

  const isRegistering = mode.value === 'register'

  const credentials = {
    email: email.value.trim(),
    password: password.value,
  }

  const payload = isRegistering
    ? {
        ...credentials,
        username: username.value.trim(),
        display_name: displayName.value.trim(),
      }
    : credentials

  try {
    const response = await authRequest(
      isRegistering ? '/register' : '/login',
      {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(payload),
      },
    )

    if (!response.ok) {
      if (isRegistering) {
        const data = await response.json().catch(() => null)
        const code = data?.error?.code

        errorMessage.value =
          registrationErrors[code] ??
          'No pudimos crear la cuenta. Intenta de nuevo.'
      } else {
        errorMessage.value =
          response.status === 401
            ? 'El correo o la contraseña no son correctos.'
            : 'No pudimos iniciar sesión. Intenta de nuevo.'
      }

      return
    }

    if (isRegistering) {
      mode.value = 'login'
      username.value = ''
      displayName.value = ''
      successMessage.value = 'Cuenta creada. Ya puedes iniciar sesión.'
    } else {
      account.value = await response.json()
      emit('session-changed')
    }

    password.value = ''
  } catch {
    errorMessage.value = 'No pudimos completar la solicitud. Intenta de nuevo.'
  } finally {
    isBusy.value = false
  }
}

async function signOut() {
  if (isBusy.value) return

  isBusy.value = true
  errorMessage.value = ''
  successMessage.value = ''

  try {
    const response = await authRequest('/logout', {
      method: 'POST',
    })

    if (!response.ok) {
      throw new Error('SIGN_OUT_FAILED')
    }

    account.value = null
    email.value = ''
    password.value = ''

    emit('session-changed')
  } catch {
    errorMessage.value = 'No pudimos cerrar sesión. Intenta de nuevo.'
  } finally {
    isBusy.value = false
  }
}

onMounted(loadAccount)
</script>

<template>
  <section
    class="account-panel"
    aria-label="Cuenta de FrameLog"
    :aria-busy="isBusy"
  >
    <div v-if="account" class="account-controls">
      <p>
        Hola, <strong>{{ account.display_name }}</strong>
      </p>

      <button type="button" :disabled="isBusy" @click="signOut">
        Cerrar sesión
      </button>
    </div>

    <form v-else class="account-controls" @submit.prevent="submitAccount">
      <template v-if="mode === 'register'">
        <label>
          Usuario
          <input
            v-model="username"
            autocomplete="username"
            pattern="[a-zA-Z0-9_]{3,30}"
            title="Entre 3 y 30 letras, números o guiones bajos"
            :disabled="isBusy"
            required
          />
        </label>

        <label>
          Nombre visible
          <input
            v-model="displayName"
            autocomplete="nickname"
            maxlength="80"
            :disabled="isBusy"
            required
          />
        </label>
      </template>

      <label>
        Correo
        <input
          v-model="email"
          type="email"
          :autocomplete="mode === 'register' ? 'email' : 'username'"
          maxlength="254"
          :disabled="isBusy"
          required
        />
      </label>

      <label>
        Contraseña
        <input
          :key="mode"
          v-model="password"
          type="password"
          :autocomplete="
            mode === 'register' ? 'new-password' : 'current-password'
          "
          :minlength="mode === 'register' ? 15 : undefined"
          :maxlength="mode === 'register' ? 128 : undefined"
          :disabled="isBusy"
          required
        />
      </label>

      <button type="submit" :disabled="isBusy">
        {{ mode === 'register' ? 'Crear cuenta' : 'Iniciar sesión' }}
      </button>

      <button
        class="secondary-button"
        type="button"
        :disabled="isBusy"
        @click="switchMode"
      >
        {{
          mode === 'register'
            ? 'Volver al inicio de sesión'
            : 'Crear una cuenta'
        }}
      </button>
    </form>

    <p v-if="isBusy" role="status">Un momento…</p>

    <p v-if="successMessage" class="success-message" role="status">
      {{ successMessage }}
    </p>

    <p v-if="errorMessage" class="error-message" role="alert">
      {{ errorMessage }}
    </p>
  </section>
</template>

<style scoped>
.account-panel {
  max-width: 1280px;
  margin: 0 auto;
  padding: 1rem 1.5rem;
}

.account-controls {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  gap: 0.75rem;
}

label {
  display: grid;
  gap: 0.25rem;
  min-width: 0;
}

input {
  box-sizing: border-box;
  width: 100%;
  padding: 0.5rem 0.75rem;
  border: 1px solid #3a4050;
  border-radius: 8px;
  background: #191c24;
  color: #f2f3f7;
  font: inherit;
}

button {
  margin: 0;
}

button:disabled {
  opacity: 0.6;
  cursor: wait;
}

.secondary-button {
  border: 1px solid #3a4050;
  background: transparent;
  color: #f2f3f7;
}

.success-message,
.error-message {
  margin-top: 0.5rem;
}

.success-message {
  color: #9ee6b8;
}

.error-message {
  color: #ff9b9b;
}

@media (max-width: 540px) {
  .account-controls > label {
    width: 100%;
  }
}
</style>