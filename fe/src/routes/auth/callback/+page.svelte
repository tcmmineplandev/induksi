<script lang="ts">
    import { page } from '$app/stores';
    import { goto } from '$app/navigation';
    import { onMount } from 'svelte';
    import { apiRequest } from '$lib/api/client';
    import type { AuthUser } from '$lib/api/auth';
    import { authStore } from '$lib/stores/auth.svelte';

    let error = $state<string | null>(null);
    let isLoading = $state(true);

    onMount(async () => {
        // Ambil token atau error dari URL query param
        const token = $page.url.searchParams.get('token');
        const errParam = $page.url.searchParams.get('error');

        if (errParam) {
            error = errParam;
            isLoading = false;
            // Arahkan kembali ke login setelah 3 detik
            setTimeout(() => goto('/login'), 3000);
            return;
        }

        if (!token) {
            error = "Token otentikasi tidak ditemukan.";
            isLoading = false;
            setTimeout(() => goto('/login'), 3000);
            return;
        }

        try {
            // Kita punya token dari Google SSO, sekarang kita minta profil lengkap user dari backend
            const user = await apiRequest<AuthUser>('/me', { token });
            
            // Simpan ke authStore, set rememberMe = true sebagai default untuk SSO
            authStore.setAuth(token, user, true);

            // Redirect ke halaman dashboard atau materi (tergantung role)
            goto(user.role === 'admin' ? '/materi' : '/dashboard');
        } catch (err) {
            console.error('Gagal mengambil profil SSO:', err);
            error = "Gagal memverifikasi akun Anda.";
            isLoading = false;
            setTimeout(() => goto('/login'), 3000);
        }
    });
</script>

<div class="min-h-screen flex items-center justify-center bg-base-200">
    <div class="text-center">
        {#if isLoading}
            <span class="loading loading-spinner loading-lg text-primary mb-4"></span>
            <h1 class="text-xl font-bold">Memproses Login Anda...</h1>
            <p class="text-base-content/60 text-sm mt-2">Mohon tunggu sebentar.</p>
        {:else if error}
            <div class="mx-auto flex items-center justify-center h-16 w-16 rounded-full bg-red-100 mb-4">
                <svg class="h-8 w-8 text-red-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                </svg>
            </div>
            <h1 class="text-xl font-bold text-red-600 mb-2">Login Gagal</h1>
            <p class="text-base-content/80">{error}</p>
            <p class="text-sm mt-4">Mengalihkan kembali ke halaman login...</p>
        {/if}
    </div>
</div>
