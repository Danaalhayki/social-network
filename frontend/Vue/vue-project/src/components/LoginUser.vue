<script setup>
    import InputGroup from 'primevue/inputgroup';
    import InputGroupAddon from 'primevue/inputgroupaddon';
    import InputText from 'primevue/inputtext';
    import FloatLabel from 'primevue/floatlabel';
    import Button from 'primevue/button';
    import axios from 'axios';
    import { useRouter } from 'vue-router';
    import { computed, ref } from 'vue';
    import { useToast } from 'primevue/usetoast';
    import { useNotifications } from '@/composables/useNotifications'
    import { notificationService } from '@/services/notificationService'
    
    const toast = useToast();
    const nickname = ref('');
    const password = ref('');
    const isLoginDisabled = computed(() => !nickname.value || !password.value);
    const router = useRouter(); // Get the router instance for navigation

    const { fetchInitialNotifications, initializeRealTimeNotifications } = useNotifications()

    const handleLogin = async () => {
        console.log("Attempting to log in...");
        try {
            const response = await axios.post('http://localhost:8080/api/login', {
                username: nickname.value,
                password: password.value
            });
            console.log(response.data);
            
            if (response.data.session_token) {
                localStorage.setItem('session_token', response.data.session_token);
                const userId = response.data.userId;
                
                // Initialize notifications after successful login
                console.log("🔔 Initializing notifications after login...");
                
                // First, fetch initial notifications
                await fetchInitialNotifications();
                
                // Then initialize real-time notifications and connect WebSocket
                const cleanup = initializeRealTimeNotifications();
                
                // Wait a moment for the WebSocket to connect
                await new Promise(resolve => setTimeout(resolve, 500));
                
                // Navigate to profile
                await router.push({ path: '/profile', query: { userId } });
                
                console.log("✅ Login successful, notifications initialized");
            } else {
                throw new Error('No session token received');
            }
        } catch (error) {
            const errorMessage = error.response ? error.response.data : error.message;
            console.error('Login error:', errorMessage);
            toast.add({
                severity: 'error',
                summary: 'Login Failed',
                detail: errorMessage,
                life: 3000,
                position: 'bottom-right'
            });
        }
    };
</script>

<template>
    <div class="sign-up-in">
        <Toast position="bottom-right" />
        <div class="headings">
            <h2>Login into your account</h2>
            <p>Enter your email to sign in for this app</p>
        </div>
        <div class="flex flex-column row-gap-4">
            <InputGroup>
                <InputGroupAddon>
                    <i class="pi pi-user"></i>
                </InputGroupAddon>
                <FloatLabel>
                    <InputText id="nickname" v-model="nickname"/>
                    <label for="username">Username</label>
                </FloatLabel>
            </InputGroup>
            <InputGroup>
                <InputGroupAddon>
                    <i class="pi pi-lock"></i>
                </InputGroupAddon>
                <FloatLabel>
                    <InputText type="password" id="password" v-model="password" />
                    <label for="password">Password</label>
                </FloatLabel>
            </InputGroup>
            <!-- if there is no username or password value, return true, then make it disabled -->
            <Button class="black-btn" label="Sign in with Email" :disabled="isLoginDisabled" @click="handleLogin" />
            <div class="or">
                <div class="line"></div>
                <div class="or-p"><p>or continue with</p></div>
                <div class="line"></div>
            </div>
            <Button label="Register" severity="secondary" variant="outlined" @click="$router.push('/register')" />
        </div>
    </div>
</template>

<style scoped>
    body{
        overflow: none;
        background-color: white !important;
    }
    .sign-up-in .headings h2{
        margin-top: 30vh;
    }
    .sign-up-in .headings{
        /* margin-top: -100px; */
        margin-bottom: 30px;
    }
    .p-button-outlined{
        background-color: white;
    }
</style>