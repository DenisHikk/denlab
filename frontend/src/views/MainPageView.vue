<script setup lang="ts">
import { NCard, NButton, NA } from 'naive-ui';
</script>

<template>
	<div class="home">
		<div class="hero">
			<h1>DenLab</h1>
			<p>Чуть разработчик, чуть вайб-кодер, чуть девопс — но ничего из этого, или всё сразу.</p>
		</div>

		<div class="cards">
			<NCard title="Конвертер Habr в Markdown" class="card">
				<p>Превращает статьи с Habr.com в чистый Markdown.</p>
				<template #footer>
					<NButton type="primary" @click="$router.push('/converter')">
						Запустить
					</NButton>
				</template>
			</NCard>

			<NCard title="Другие инструменты" class="card">
				<p>Скоро будет.</p>
			</NCard>

			<NCard title="О проекте" class="card">
				<p>
				Личная песочница.
				</p>
			</NCard>
		</div>
	</div>
</template>

<style scoped>
.home {
	max-width: 1000px;
	margin: 0 auto;
	padding: 2rem 1rem;
}

.hero {
	text-align: center;
	margin-bottom: 3rem;
}

.hero h1 {
	font-size: 2.8rem;
	margin-bottom: 0.5rem;
	background: linear-gradient(135deg, #42b883, #35495e);
	-webkit-background-clip: text;
	background-clip: text;
	color: transparent;
}

.hero p {
	color: var(--n-text-color-3);
	font-size: 1.1rem;
}

.cards {
	display: grid;
	grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
	gap: 1.5rem;
	margin-top: 1rem;
}

.card {
	transition: transform 0.2s, box-shadow 0.2s;
}

.card:hover {
	transform: translateY(-4px);
}
</style>
