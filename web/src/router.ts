import { createRouter, createWebHistory } from 'vue-router'

import ChatView from './views/ChatView.vue'
import ReadView from './views/ReadView.vue'
import Shell from './views/Shell.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', component: ChatView },
    { path: '/search', component: Shell },
    { path: '/read/:id', component: ReadView },
  ],
})
