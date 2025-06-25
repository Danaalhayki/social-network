<template>
    <div class="group-card">
      <img :src="group.image || defaultImage" alt="Group Image" class="group-image" />
      <div class="group-info">
        <h3>{{ group.name }}</h3>
        <p>{{ group.description }}</p>
        <button @click="$emit('request', group.id)" class="join-button">Request to Join</button>
      </div>
    </div>
  </template>
  
  <script setup>
  defineProps(['group'])
  const defaultImage = '/default_group.png'
  </script>
  
  <style scoped>
  .group-card {
    background: #f9f9f9;
    border-radius: 12px;
    overflow: hidden;
    box-shadow: 0 2px 8px rgba(0,0,0,0.1);
    display: flex;
    flex-direction: column;
  }
  .group-image {
    width: 100%;
    height: 150px;
    object-fit: cover;
  }
  .group-info {
    padding: 1rem;
    flex: 1;
  }
  .join-button {
    margin-top: 1rem;
    background-color: #007bff;
    color: white;
    border: none;
    padding: 0.5rem 1rem;
    border-radius: 6px;
    cursor: pointer;
  }
  .join-button:hover {
    background-color: #0056b3;
  }
  </style>
  