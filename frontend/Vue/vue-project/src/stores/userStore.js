import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useUserStore = defineStore('user', () => {
  const userComments = ref([])
  const likedPosts = ref([])
  const userProfile = ref(null)

  function addComment(comment) {
    userComments.value.unshift(comment) // Add to beginning of array
  }

  function removeComment(commentId) {
    const index = userComments.value.findIndex(c => c.id === commentId)
    if (index !== -1) {
      userComments.value.splice(index, 1)
    }
  }

  function toggleLikedPost(post) {
    const index = likedPosts.value.findIndex(p => p.id === post.id)
    if (index !== -1) {
      // Remove if already liked
      likedPosts.value.splice(index, 1)
    } else {
      // Add if not liked
      likedPosts.value.unshift(post)
    }
  }

  function setUserComments(comments) {
    userComments.value = comments
  }

  function setLikedPosts(posts) {
    likedPosts.value = posts
  }

  function setUserProfile(profile) {
    userProfile.value = profile
  }

  return {
    userComments,
    likedPosts,
    userProfile,
    addComment,
    removeComment,
    toggleLikedPost,
    setUserComments,
    setLikedPosts,
    setUserProfile
  }
}) 