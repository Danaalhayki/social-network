import './assets/main.css';

import { createApp } from 'vue';
import { createPinia } from 'pinia';
import PrimeVue from 'primevue/config';
import InputText from 'primevue/inputtext';
import Password from 'primevue/password';
import Button from 'primevue/button';
import Badge from 'primevue/badge';
import Avatar from 'primevue/avatar';
import 'primeicons/primeicons.css';
import Aura from '@primeuix/themes/aura';
import { definePreset } from '@primeuix/themes';
import Toast from 'primevue/toast';
import ToastService from 'primevue/toastservice';

import App from './App.vue';
import router from './router';
import { notificationService } from './services/notificationService';
import { useNotifications } from './composables/useNotifications';

// Define your custom color preset
// const MyPreset = definePreset(Aura, {
//     semantic: {
//         primary: {
//             50: '{neutral.50}',
//             100: '{neutral.100}',
//             200: '{neutral.200}',
//             300: '{neutral.300}',
//             400: '{neutral.400}',
//             500: '{neutral.500}',
//             600: '{neutral.600}',
//             700: '{neutral.700}',
//             800: '{neutral.800}',
//             900: '{neutral.900}',
//             950: '{neutral.950}'
//         }
//     }
// });

const MyPreset = definePreset(Aura, {
    semantic: {
        primary: {
            50: '#f9fafb',
            100: '#f3f4f6',
            200: '#e5e7eb',
            300: '#d1d5db',
            400: '#9ca3af',
            500: '#6b7280',
            600: '#4b5563',
            700: '#374151',
            800: '#1f2937',
            900: '#111827',
            950: '#030712'
        }
    },
    darkMode: false // ← explicitly say it's not dark
});

const app = createApp(App);
const pinia = createPinia();

app.use(pinia);
app.use(router);
app.use(PrimeVue, {
    theme: {
        preset: MyPreset,
        darkModeSelector: false,
    }
});
app.use(ToastService);

// Register PrimeVue components
app.component('InputText', InputText);
app.component('Password', Password);
app.component('Button', Button);
app.component('Badge', Badge);
app.component('Avatar', Avatar);
app.component('Toast', Toast);

app.mount('#app');

// Initialize notification service after app is mounted
console.log('🚀 App mounted, checking for existing session...');

// Check if user is already logged in and initialize notifications
const token = localStorage.getItem('session_token');
if (token) {
    console.log('🔔 Found existing session, initializing notifications...');
    const { fetchInitialNotifications, initializeRealTimeNotifications } = useNotifications();
    
    // Initialize notifications for existing session
    fetchInitialNotifications().then(() => {
        initializeRealTimeNotifications();
        console.log('✅ Notifications initialized for existing session');
    }).catch(error => {
        console.error('❌ Failed to initialize notifications for existing session:', error);
    });
} else {
    console.log('👤 No existing session found, notifications will be initialized on login');
}