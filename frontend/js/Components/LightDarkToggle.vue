<script setup>
import { ref, onMounted } from 'vue'

// variables
const isDark = ref(false)

// lifecycle hooks
onMounted(() => {
	const stored = localStorage.getItem('theme')
	const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches
	isDark.value = stored === 'dark' || (stored === null && prefersDark)

	// Stay in sync if the OS theme changes and if the user hasn't overriden things
	window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', (e) => {
		if (!localStorage.getItem('theme')) applyTheme(e.matches)
	})
})

// methods
const applyTheme = (dark) => {
	document.documentElement.classList.toggle('dark', dark)
	document.documentElement.style.colorScheme = dark ? 'dark' : 'light'
	isDark.value = dark
}

const toggleTheme = () => {
	const next = !isDark.value
	applyTheme(next)
	localStorage.setItem('theme', next ? 'dark' : 'light')
}
</script>

<template>

</template>

<style scoped>

</style>
