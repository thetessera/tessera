<script setup>
defineProps({ ratio: { type: String, default: '1:1' } })
</script>

<template>
  <div class="columns" :style="{ gridTemplateColumns: ratio.split(':').map((part) => `${part}fr`).join(' ') }">
    <div><slot name="left" /></div>
    <div><slot name="right" /></div>
  </div>
</template>
