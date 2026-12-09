<script setup>
import { ref } from 'vue'
import { Reading } from '@element-plus/icons-vue'

const props = defineProps({
  src: String,
  priority: Boolean,
})

const failedSource = ref(null)
</script>

<template>
  <span class="book-cover-art" aria-hidden="true">
    <img
      v-if="props.src && failedSource !== props.src"
      :src="props.src"
      alt=""
      :loading="props.priority ? 'eager' : 'lazy'"
      :fetchpriority="props.priority ? 'high' : undefined"
      @error="failedSource = props.src"
    >
    <Reading v-else class="fallback-icon" />
  </span>
</template>

<style scoped>
.book-cover-art {
  position: relative;
  display: grid;
  place-items: center;
  overflow: hidden;
  background: var(--accent-soft);
  color: var(--accent);
}

.book-cover-art img {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  object-position: var(--cover-position, center);
}

.fallback-icon {
  width: 28%;
  max-width: 48px;
}
</style>
