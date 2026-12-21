import { createRouter, createWebHistory } from 'vue-router'

import ChatView from './views/ChatView.vue'
import ReadView from './views/ReadView.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', component: ChatView },
    { path: '/admin', redirect: { path: '/', query: { admin: '1' } } },
    { path: '/read/:id', component: ReadView },
  ],
})
