<script lang="ts">
    import { goto } from '$app/navigation';
    import { loginUser } from '$lib/api/auth';
    import { authStore } from '$lib/stores/auth.svelte';
    import { ApiError } from '$lib/api/client';

    let email = $state('');
    let password = $state('');
    let rememberMe = $state(true);
    let isLoading = $state(false);
    let errorMessage = $state('');

    async function handleSubmit(e: SubmitEvent) {
        e.preventDefault();
        errorMessage = '';
        isLoading = true;

        try {
            const result = await loginUser({ email, password });
            authStore.setAuth(result.token, result.user);
            
            // PERBAIKAN DI SINI: Arahkan admin ke /materi
            goto(result.user.role === 'admin' ? '/materi' : '/dashboard');
            
        } catch (err) {
            errorMessage = err instanceof ApiError ? err.message : 'Gagal masuk. Coba lagi.';
        } finally {
            isLoading = false;
        }
    }
</script>

<svelte:head>
    <title>Masuk — Training App</title>
</svelte:head>

<div class="hero bg-base-200 min-h-screen">
    <div class="hero-content flex-col lg:flex-row-reverse">
        
        <div class="text-center lg:text-left md:ml-8">
            <h1 class="text-5xl font-bold">Masuk sekarang!</h1>
            <p class="py-6 text-base-content/80 max-w-lg">
                Selamat datang kembali di Training App. Silakan masuk menggunakan akun Anda.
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

                        <label class="label">Email</label>
                        <input type="email" bind:value={email} class="input input-bordered w-full" placeholder="nama@perusahaan.com" required />
                        
                        <label class="label mt-2">Kata Sandi</label>
                        <input type="password" bind:value={password} class="input w-full" placeholder="••••••••" required />
                        
                        <div class="mt-2 text-sm">
                            <a href="/register" class="link link-hover">Belum punya akun? Daftar</a>
                        </div>

                        <div class="flex items-center gap-3 mt-4 mb-2">
                            <div class="relative inline-block w-11 h-5 shrink-0">
                                <input id="remember-me-toggle" type="checkbox" bind:checked={rememberMe} class="peer appearance-none w-11 h-5 bg-slate-200 rounded-full checked:bg-slate-800 cursor-pointer transition-colors duration-300" />
                                <label for="remember-me-toggle" class="absolute top-0 left-0 w-5 h-5 bg-white rounded-full border border-slate-300 shadow-sm transition-transform duration-300 peer-checked:translate-x-6 peer-checked:border-slate-800 cursor-pointer"></label>
                            </div>
                            <label for="remember-me-toggle" class="text-slate-600 text-sm cursor-pointer select-none">
                                <span class="font-medium text-base-content block">Ingat Saya</span>
                                <span class="text-base-content/60 text-xs block">Simpan sesi masuk selama 24 jam.</span>
                            </label>
                        </div>

                        <button type="submit" disabled={isLoading} class="btn btn-neutral mt-4 w-full">
                            {isLoading ? 'Memproses...' : 'Login'}
                        </button>

                    </fieldset>
                </form>
            </div>
        </div>

    </div>
</div>