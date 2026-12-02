import { createRouter, createWebHistory } from 'vue-router'

import Shell from './views/Shell.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', component: Shell },
    { path: '/search', component: Shell },
    { path: '/read/:id', component: Shell },
  ],
})
