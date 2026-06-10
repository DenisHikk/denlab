import { darkTheme, lightTheme} from "naive-ui";
import { defineStore } from "pinia";
import { computed, ref } from "vue";

export const useThemeStore = defineStore('theme', () => {
	const isDarkTheme = ref(localStorage.getItem('theme') === 'dark');
	const currentTheme = computed(() => isDarkTheme.value ? darkTheme : lightTheme);
	const toggleTheme = () => {
		isDarkTheme.value = !isDarkTheme.value;
		localStorage.setItem('theme', isDarkTheme.value ? 'dark' : 'light');
	};

	return {
		isDarkTheme,
		currentTheme,
		toggleTheme
	}
})

