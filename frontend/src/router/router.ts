import { createRouter, createWebHistory } from "vue-router";

const routes = [
	{
		path: '/',
		name: 'home',
		component: () => import('@/views/MainPageView.vue'),
		meta: { title: 'Главная' }
	},
	{
		path: '/converter',
		name: 'converter',
		component: () => import('@/views/HabrToMdView.vue'),
		meta: { title: 'Конвертация статей в markdown' }
	}
]

const router = createRouter({
	history: createWebHistory(),
	routes
});

export default router;
