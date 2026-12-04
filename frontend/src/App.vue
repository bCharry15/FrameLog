<script setup lang="ts">
import { ref } from 'vue'
import { RouterView } from 'vue-router'
import AccountPanel from '@/components/AccountPanel.vue'

const sessionVersion = ref(0)

function handleSessionChanged() {
  sessionVersion.value += 1
}
</script>

<template>
  <AccountPanel @session-changed="handleSessionChanged" />

  <RouterView v-slot="{ Component }">
    <component :is="Component" :key="sessionVersion" />
  </RouterView>
</template>