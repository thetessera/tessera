<script setup>
import { TesseraRichText } from '@tessera/vue'

defineProps({ heading: String, body: Array })
</script>

<template>
  <section class="text">
    <h2 v-if="heading">{{ heading }}</h2>
    <TesseraRichText :value="body" />
  </section>
</template>
