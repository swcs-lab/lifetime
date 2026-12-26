<script setup lang="ts">
import { RouterView } from 'vue-router'
import { useHotReload } from '@/composables/useHotReload'

useHotReload()
</script>

<template>
  <RouterView />
</template>
