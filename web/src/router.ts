import { createRouter, createWebHistory } from 'vue-router'

import ChatView from './views/ChatView.vue'
import ReadView from './views/ReadView.vue'
import SearchView from './views/SearchView.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', component: ChatView },
    { path: '/search', component: SearchView },
    { path: '/read/:id', component: ReadView },
  ],
})
