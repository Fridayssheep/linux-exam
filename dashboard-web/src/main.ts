import { createApp } from 'vue';
import { createRouter, createWebHistory } from 'vue-router';
import './style.css';
import App from './App.vue';
import Dashboard from './components/dashboard.vue';
import Admin from './components/admin.vue';

const router = createRouter({
  history: createWebHistory(),
  routes: [{ path: '/', component: Dashboard }, { path: '/admin', component: Admin }],
});
createApp(App).use(router).mount('#app');