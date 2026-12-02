<script setup lang="ts">
import { useRoute } from 'vue-router'

const route = useRoute()
</script>

<template>
  <main>
    <h1>Tributary</h1>
    <p>{{ route.path }}</p>
  </main>
</template>
