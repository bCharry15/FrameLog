import { createRouter, createWebHistory } from 'vue-router'
import HomeView from '../views/HomeView.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'home',
      component: HomeView,
    },
    {
      path: '/about',
      name: 'about',
      component: () => import('../views/AboutView.vue'),
    },
    {
      path: '/movies/:id',
      name: 'movie-details',
      component: () => import('../views/MovieDetailsView.vue'),
    },
    {
      path: '/mi-lista',
      name: 'watchlist',
      component: () => import('../views/WatchlistView.vue'),
    },
  ],
})

export default router