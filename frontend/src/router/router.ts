import { createRouter, createWebHistory } from 'vue-router'

const routes = [
	{
		path: '/',
		name: 'home',
		component: () => import('@/views/HomeView.vue'),
		meta: { title: 'DenLab — Denis, Go developer & self-hosted enthusiast' },
	},
	{
		path: '/projects',
		name: 'projects',
		component: () => import('@/views/ProjectsView.vue'),
		meta: { title: 'Projects — DenLab' },
	},
	{
		path: '/blog',
		name: 'blog',
		component: () => import('@/views/BlogListView.vue'),
		meta: { title: 'Writing — DenLab' },
	},
	{
		path: '/blog/:slug',
		name: 'blog-post',
		component: () => import('@/views/BlogPostView.vue'),
		meta: { title: 'Writing — DenLab' },
	},
	{
		path: '/:pathMatch(.*)*',
		name: 'not-found',
		component: () => import('@/views/NotFoundView.vue'),
		meta: { title: 'Page not found — DenLab' },
	},
]

const router = createRouter({
	history: createWebHistory(),
	routes,
	scrollBehavior(to, _from, savedPosition) {
		if (savedPosition) return savedPosition
		if (to.hash) return { el: to.hash, top: 80, behavior: 'smooth' }
		return { top: 0 }
	},
})

router.afterEach((to) => {
	if (typeof to.meta.title === 'string') {
		document.title = to.meta.title
	}
})

export default router
