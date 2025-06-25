<script setup>
// import LoginUser from '@/components/LoginUser.vue';
import MenuComponent from '@/components/MenuComponent.vue';
import MyGroupComponent from '@/components/MyGroupComponent.vue';

</script>

<template>
   <MenuComponent />
   <div class="empty-space">
      My Groups
   </div>
   <MyGroupComponent />
</template>

<style scoped>
  .empty-space{
    width: 100vw;
    height: 50px;
    color: white;
  }
  /* .p-menubar{
    margin-top: -32px !important;
  } */

  .groups-container{
    padding-top: 60px !important;
  }
</style>