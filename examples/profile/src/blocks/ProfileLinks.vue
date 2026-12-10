<script setup>
defineProps({ items: Array })
</script>

<template>
  <ul class="links">
    <li v-for="item in items" :key="item.href">
      <a :href="item.href" rel="ugc nofollow noopener">{{ item.label }}</a>
    </li>
  </ul>
</template>
