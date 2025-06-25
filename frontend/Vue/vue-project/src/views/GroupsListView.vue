<script setup>
// import LoginUser from '@/components/LoginUser.vue';
import MenuComponent from '@/components/MenuComponent.vue';
import GroupListComponent from '@/components/GroupListComponent.vue';

</script>

<template>
   <MenuComponent />
   <GroupListComponent />
</template>

<style scoped>
.p-menubar{
  margin-top: -32px !important; 
}

.groups-container{
  padding-top: 60px !important;
}

</style>