<script setup>
// import LoginUser from '@/components/LoginUser.vue';
import MenuComponent from '@/components/MenuComponent.vue';
import CreateGroupComponent from '@/components/CreateGroupComponent.vue';

</script>

<template>
   <MenuComponent />
   <CreateGroupComponent />
</template>

<style scoped>
  .p-menubar{
    margin-top: 0px !important; 
  }

  .groups-container{
    padding-top: 60px !important;
  }
</style>