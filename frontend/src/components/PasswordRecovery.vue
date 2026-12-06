<script setup lang="ts">
import { ref } from 'vue'

const props = defineProps<{
  token?: string
}>()

const emit = defineEmits<{
  back: []
}>()

const email = ref('')
const password = ref('')
const confirmation = ref('')
const busy = ref(false)
const completed = ref(false)
const errorMessage = ref('')
const successMessage = ref('')

async function submit() {
  if (busy.value || completed.value) return

  errorMessage.value = ''
  successMessage.value = ''

  if (props.token) {
    const length = Array.from(password.value).length

    if (length < 15 || length > 128) {
      errorMessage.value = 'Usa una contraseña de 15 a 128 caracteres.'
      return
    }

    if (password.value !== confirmation.value) {
      errorMessage.value = 'Las contraseñas no coinciden.'
      return
    }
  }

  busy.value = true

  try {
    const path = props.token ? 'reset-password' : 'forgot-password'

    const payload = props.token
      ? { token: props.token, password: password.value }
      : { email: email.value.trim() }

    const response = await fetch(`/api/v1/auth/${path}`, {
      method: 'POST',
      credentials: 'same-origin',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(payload),
      signal: AbortSignal.timeout(15000),
    })

    if (!response.ok) {
      const data = await response.json().catch(() => null)
      const code = data?.error?.code

      if (code === 'INVALID_RESET_TOKEN') {
        errorMessage.value =
          'Este enlace ya se usó o venció. Solicita uno nuevo desde el inicio de sesión.'
      } else if (response.status === 429) {
        errorMessage.value =
          'Has realizado varios intentos. Espera unos minutos.'
      } else if (code === 'INVALID_PASSWORD') {
        errorMessage.value =
          'Usa una contraseña de 15 a 128 caracteres.'
      } else {
        errorMessage.value =
          'No pudimos completar la solicitud. Intenta de nuevo.'
      }
      return
    }

    if (props.token) {
      completed.value = true
      password.value = ''
      confirmation.value = ''
      successMessage.value =
        'Tu contraseña se actualizó. Inicia sesión con la nueva contraseña.'
    } else {
      successMessage.value =
        'Si ese correo tiene una cuenta en FrameLog, recibirás un enlace de recuperación. Revisa también spam.'
    }
  } catch {
    errorMessage.value =
      'No pudimos conectar con el servidor. Intenta de nuevo.'
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <section class="recovery-panel" :aria-busy="busy">
    <p class="eyebrow">FRAMELOG · RECUPERA TU ACCESO</p>

    <h2>
      {{ token ? 'Una nueva contraseña.' : 'Volvamos a tu butaca.' }}
    </h2>

    <p class="description">
      {{
        token
          ? 'Elige una contraseña nueva para volver a entrar a tu cuenta.'
          : 'Escribe el correo con el que creaste tu cuenta y solicita tu enlace de recuperación.'
      }}
    </p>

    <form v-if="!completed" @submit.prevent="submit">
      <template v-if="token">
        <label>
          Nueva contraseña
          <input
            v-model="password"
            type="password"
            autocomplete="new-password"
            minlength="15"
            maxlength="128"
            :disabled="busy"
            required
          />
        </label>

        <label>
          Confirma la contraseña
          <input
            v-model="confirmation"
            type="password"
            autocomplete="new-password"
            minlength="15"
            maxlength="128"
            :disabled="busy"
            required
          />
        </label>

        <p class="hint">Entre 15 y 128 caracteres.</p>
      </template>

      <label v-else>
        Correo electrónico
        <input
          v-model="email"
          type="email"
          autocomplete="email"
          placeholder="tu@correo.com"
          maxlength="254"
          :disabled="busy"
          required
        />
      </label>

      <button class="primary-button" type="submit" :disabled="busy">
        {{
          busy
            ? 'Un momento…'
            : token
              ? 'Guardar nueva contraseña'
              : 'Enviar enlace de recuperación'
        }}
      </button>
    </form>

    <p v-if="errorMessage" class="error-message" role="alert">
      {{ errorMessage }}
    </p>

    <p v-if="successMessage" class="success-message" role="status">
      {{ successMessage }}
    </p>

    <button
      class="back-button"
      type="button"
      :disabled="busy"
      @click="emit('back')"
    >
      ← Volver al inicio de sesión
    </button>
  </section>
</template>

<style scoped>
.recovery-panel {
  width: 100%;
}

.eyebrow {
  margin-bottom: 1rem;
  color: #ffca65;
  font-size: 0.65rem;
  font-weight: 700;
  letter-spacing: 0.15em;
}

h2 {
  color: #faf8f4;
  font-size: clamp(1.8rem, 4vw, 2.5rem);
  line-height: 1.15;
  letter-spacing: -0.04em;
}

.description {
  margin-top: 1rem;
  color: #a8adbc;
  font-size: 0.95rem;
  line-height: 1.7;
}

form {
  display: grid;
  gap: 1rem;
  margin-top: 1.75rem;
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

.primary-button {
  width: 100%;
  margin: 0;
  padding: 1rem;
  border: 0;
  border-radius: 10px;
  background: #ffca65;
  color: #17130d;
  font: inherit;
  font-weight: 800;
}

.back-button {
  margin-top: 1.5rem;
  padding: 0;
  border: 0;
  background: transparent;
  color: #ffca65;
  font: inherit;
  font-size: 0.85rem;
}

.hint {
  color: #a8adbc;
  font-size: 0.8rem;
}

.error-message,
.success-message {
  margin-top: 1rem;
  font-size: 0.85rem;
  line-height: 1.7;
}

.error-message {
  color: #ffaaaa;
}

.success-message {
  color: #9ee6bc;
}

button:disabled {
  opacity: 0.55;
  cursor: default;
}
</style>