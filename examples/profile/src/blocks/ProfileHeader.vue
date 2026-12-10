<script setup>
import { computed, ref } from 'vue'

const props = defineProps({ name: String, tagline: String, avatar: Object })

// The example avatar points to cdn.example.com, which does not exist: show initials instead.
const failed = ref(false)
const initials = computed(() =>
  (props.name ?? '')
    .split(/\s+/)
    .map((word) => word[0])
    .join('')
    .slice(0, 2),
)
</script>

<template>
  <header class="header">
    <img
      v-if="avatar && !failed"
      class="avatar"
      :src="avatar.src"
      :alt="avatar.alt ?? ''"
      width="96"
      height="96"
      @error="failed = true"
    />
    <div v-else-if="avatar" class="avatar initials" role="img" :aria-label="avatar.alt ?? name">{{ initials }}</div>
    <h1>{{ name }}</h1>
    <p v-if="tagline" class="tagline">{{ tagline }}</p>
  </header>
</template>
