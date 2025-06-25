<script setup>
    import { defineEmits, defineProps } from 'vue';
    import { useRoute, useRouter } from 'vue-router';

    const router = useRouter();
    const route = useRoute();

    const emit = defineEmits(['show-post-form', 'show-event-form', 'show-inviteusers-form']);

    const props = defineProps({
        isGroupMember: { type: Boolean, default: false }
    });

    const showPostForm = () => {
        emit('show-post-form');
    };

    const showEventForm = () => {
        emit('show-event-form');
    };

    const showInviteUsersForm = () => {
        emit('show-inviteusers-form');
    };

    const navigateToGroupChat = () => {
        // Get group ID from the current route if available
        const groupId = route.params.id;
        if (groupId) {
            router.push({ name: 'GroupChat', params: { id: groupId } });
        } else {
            // Fallback to showing all groups if no specific group ID
            router.push({ name: 'GroupChat' });
        }
    };
</script>
<template>
    <div class="group-mobile-menu">
    <a href="#"  @click.prevent="showPostForm">
        <div class="menu-item">
            Posts
        </div>
    </a>
    <a href="#" @click.prevent="showEventForm">
        <div class="menu-item">
            Events
        </div>
    </a>
    <a v-if="isGroupMember" href="#" @click.prevent="showInviteUsersForm">
        <div class="menu-item">
            Invite Users
        </div>
    </a>
    <a href="#" @click.prevent="navigateToGroupChat">
        <div class="menu-item">
            Chat
        </div>
    </a>
</div>
</template>
<style>
.group-mobile-menu{
    display: none;
}

@media screen and (max-width: 1000px){
    .group-mobile-menu{
        display: flex !important;
        background-color: #fff;
        padding: 10px;
        border-radius: 10px;
        justify-content: space-around;
        width: 80vw;
        margin-bottom: 10px;
    }
    .group-mobile-menu a{
        text-decoration: none;
        color: black;
    }

}
</style>