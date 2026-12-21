import { createRouter, createWebHistory } from 'vue-router'

import AdminPage from './views/AdminPage.vue'
import ChatView from './views/ChatView.vue'
import ReadView from './views/ReadView.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', component: ChatView },
    { path: '/admin', component: AdminPage },
    { path: '/read/:id', component: ReadView },
  ],
})
