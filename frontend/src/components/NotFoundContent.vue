<script setup lang="ts">
import { ArrowLeft } from 'lucide-vue-next'
</script>

<template>
	<section class="not-found">
		<p class="not-found-code" aria-hidden="true">404</p>
		<h1 class="not-found-title">Страница не найдена</h1>
		<p class="not-found-text">
			Страница, которую вы ищете, не существует или была перемещена.
		</p>
		<RouterLink to="/" class="btn btn-primary not-found-action">
			<ArrowLeft :size="16" :stroke-width="1.75" aria-hidden="true" />
			На главную
		</RouterLink>
	</section>
</template>

<style scoped>
.not-found {
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	text-align: center;
	min-height: calc(100vh - var(--header-height) - 240px);
	padding: var(--space-xl) var(--space-md);
}

.not-found-code {
	font-size: 120px;
	line-height: 1;
	font-weight: 700;
	color: var(--text-tertiary);
	opacity: 0.3;
	letter-spacing: -0.04em;
}

.not-found-title {
	margin-top: var(--space-md);
	font-size: var(--text-h2);
	line-height: var(--leading-h2);
	font-weight: 600;
	color: var(--text-primary);
}

.not-found-text {
	margin-top: var(--space-sm);
	max-width: 420px;
	font-size: var(--text-body);
	line-height: var(--leading-body);
	color: var(--text-secondary);
}

.not-found-action {
	margin-top: var(--space-lg);
}

@media (max-width: 599px) {
	.not-found-code {
		font-size: 88px;
	}
}
</style>
