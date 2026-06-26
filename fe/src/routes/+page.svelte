<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { authStore } from '$lib/stores/auth.svelte';

	onMount(() => {
		if (authStore.isLoggedIn) {
			goto(authStore.isAdmin ? '/admin' : '/dashboard');
		} else {
			goto('/login');
		}
	});
</script>
