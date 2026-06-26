<script lang="ts">
    import { goto } from '$app/navigation';
    import { registerUser } from '$lib/api/auth';
    import { authStore } from '$lib/stores/auth.svelte';
    import { ApiError } from '$lib/api/client';

    let name = $state('');
    let email = $state('');
    let password = $state('');
    let acceptTerms = $state(true); // Terhubung ke toggle custom
    let isLoading = $state(false);
    let errorMessage = $state('');

    async function handleSubmit(e: SubmitEvent) {
        e.preventDefault();
        errorMessage = '';

        if (!acceptTerms) {
            errorMessage = 'Anda harus menyetujui Syarat & Ketentuan untuk mendaftar.';
            return;
        }

        if (password.length < 6) {
            errorMessage = 'Kata sandi minimal 6 karakter.';
            return;
        }

        isLoading = true;
        try {
            const result = await registerUser({ name, email, password });
            authStore.setAuth(result.token, result.user);
            goto('/dashboard');
        } catch (err) {
            errorMessage = err instanceof ApiError ? err.message : 'Gagal mendaftar. Coba lagi.';
        } finally {
            isLoading = false;
        }
    }
</script>

<svelte:head>
    <title>Daftar — Training App</title>
</svelte:head>

<div class="hero bg-base-200 min-h-screen">
    <div class="hero-content flex-col lg:flex-row">
        
        <div class="text-center lg:text-left md:mr-8">
            <h1 class="text-5xl font-bold">Buat akun baru!</h1>
            <p class="py-6 text-base-content/80 max-w-lg">
                Daftarkan diri Anda untuk mulai mengikuti berbagai pelatihan Induksi dan Refreshment K3. Pastikan Anda menggunakan nama sesuai identitas asli.
            </p>
        </div>
        
        <div class="card bg-base-100 w-full max-w-sm shrink-0 shadow-2xl">
            <div class="card-body">
                <form onsubmit={handleSubmit}>
                    <fieldset class="fieldset">
                        
                        {#if errorMessage}
                            <div class="alert alert-error text-sm text-error-content p-3 mb-2 rounded-md">
                                {errorMessage}
                            </div>
                        {/if}

                        <label class="label">Nama Lengkap</label>
                        <input type="text" bind:value={name} class="input input-bordered w-full" placeholder="Sesuai identitas" required />

                        <label class="label mt-2">Email</label>
                        <input type="email" bind:value={email} class="input input-bordered w-full" placeholder="nama@perusahaan.com" required />
                        
                        <label class="label mt-2">Kata Sandi</label>
                        <input type="password" bind:value={password} class="input input-bordered w-full" placeholder="Minimal 6 karakter" required />
                        
                        <div class="mt-2 text-sm">
                            <a href="/login" class="link link-hover">Sudah punya akun? Masuk di sini</a>
                        </div>

                        <div class="flex items-center gap-3 mt-4 mb-2">
                            <div class="relative inline-block w-11 h-5 shrink-0">
                                <input id="terms-toggle" type="checkbox" bind:checked={acceptTerms} class="peer appearance-none w-11 h-5 bg-slate-200 rounded-full checked:bg-slate-800 cursor-pointer transition-colors duration-300" />
                                <label for="terms-toggle" class="absolute top-0 left-0 w-5 h-5 bg-white rounded-full border border-slate-300 shadow-sm transition-transform duration-300 peer-checked:translate-x-6 peer-checked:border-slate-800 cursor-pointer"></label>
                            </div>
                            <label for="terms-toggle" class="text-slate-600 text-sm cursor-pointer select-none">
                                <span class="font-medium text-base-content block">Syarat & Ketentuan</span>
                                <span class="text-base-content/60 text-xs block">Saya mematuhi aturan pelatihan.</span>
                            </label>
                        </div>

                        <button type="submit" disabled={isLoading} class="btn btn-neutral mt-4 w-full">
                            {isLoading ? 'Memproses...' : 'Daftar'}
                        </button>

                    </fieldset>
                </form>
            </div>
        </div>

    </div>
</div>