import { createRouter, createWebHistory } from 'vue-router'

import AdminPage from './views/AdminPage.vue'
import CallbackView from './views/CallbackView.vue'
import ChatView from './views/ChatView.vue'
import ReadView from './views/ReadView.vue'
import ResearchView from './views/ResearchView.vue'
import SearchView from './views/SearchView.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', component: ChatView },
    { path: '/callback', component: CallbackView },
    { path: '/admin', component: AdminPage },
    { path: '/search', component: SearchView },
    { path: '/research', component: ResearchView },
    { path: '/read/:id', component: ReadView },
  ],
})
