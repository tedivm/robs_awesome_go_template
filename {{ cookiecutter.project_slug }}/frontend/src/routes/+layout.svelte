<script>
	import '../lib/styles/app.css';
	import { onMount } from 'svelte';

	onMount(() => {
		document.documentElement.dataset.hydrated = 'true';
		return () => {
			delete document.documentElement.dataset.hydrated;
		};
	});

	let { children } = $props();
</script>

{@render children()}
