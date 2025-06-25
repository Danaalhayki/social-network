<script setup>
import MenuComponent from '@/components/MenuComponent.vue';
</script>

<template>
  <MenuComponent />
  <div class="page-content">
    <div class="about">
      <h1>This is an contact page</h1>
    </div>
  </div>
</template>

<style scoped>
@media (min-width: 1024px) {
  .about {
    min-height: 100vh;
    display: flex;
    align-items: center;
  }
}
</style>
