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
    let showPassword = $state(false);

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
            if ('requires_otp' in result && result.requires_otp) {
                alert('Registrasi sukses! Silakan login untuk memasukkan kode OTP dari email Anda.');
                goto('/login');
            } else if ('token' in result) {
                authStore.setAuth(result.token, result.user);
                goto('/dashboard');
            }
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

<div class="min-h-screen bg-base-200 flex flex-col selection:bg-primary selection:text-primary-content overflow-x-hidden" style="font-family: 'Outfit', sans-serif;">
    <!-- ==================== NAVBAR ==================== -->
    <header class="w-full py-6 px-6 md:px-12 max-w-7xl mx-auto flex items-center justify-between z-10">
        <!-- Logo -->
        <a href="/" class="text-2xl font-extrabold tracking-tight hover:opacity-90 transition-opacity">
            sib<span class="text-primary">.</span>
        </a>

        <!-- Links (Desktop) -->
        <nav class="hidden md:flex items-center gap-8 text-sm font-semibold text-base-content/75">
            <a href="/#features" class="hover:text-primary transition-colors">Fitur Utama</a>
            <a href="/#mockup" class="hover:text-primary transition-colors">Lihat Dasbor</a>
            <a href="/#faq" class="hover:text-primary transition-colors">FAQ</a>
        </nav>

        <!-- Right CTA -->
        <div>
            <a href="/" class="btn btn-ghost text-primary hover:bg-primary/10 rounded-full px-6 font-bold transition-all">
                Kembali ke Beranda
            </a>
        </div>
    </header>

    <div class="hero flex-grow relative overflow-hidden flex items-center justify-center pb-12">
    <div class="hero-content flex-col lg:flex-row w-full max-w-5xl relative" style="z-index: auto;">
        
        <div class="text-center md:mr-8 flex flex-col items-center w-full">
            
            <!-- Logo SIB -->
            <div class="flex justify-center items-center w-full mb-8">
                <img src="/images/BEKRM.png" alt="SIB Logo" class="h-28 sm:h-36 object-contain ml-6 sm:ml-0" />
            </div>
            
            <h1 class="text-5xl font-bold">Buat akun baru!</h1>
            <p class="py-6 text-base-content/80 max-w-lg">
                Daftarkan diri Anda untuk mulai mengikuti Induksi dan Refreshment. Pastikan Anda menggunakan nama sesuai identitas asli.
            </p>
        </div>
        
        <div class="card bg-base-100 w-full max-w-sm shrink-0 shadow-2xl">
            <div class="card-body">

                <!-- Title SIB di dalam form -->
                <div class="mb-8 text-center mt-2 w-full">
                    <span class="text-2xl font-bold text-[#4D3685] tracking-tight leading-tight block">Sistem Induksi BEK</span>
                </div>

                <form onsubmit={handleSubmit}>
                    <fieldset class="fieldset">
                        
                        {#if errorMessage}
                            <div class="alert alert-error text-sm text-error-content p-3 mb-2 rounded-md">
                                {errorMessage}
                            </div>
                        {/if}

                        <label class="label text-sm font-medium pb-1">Nama Lengkap</label>
                        <label class="input input-bordered flex items-center gap-2 w-full bg-base-100">
                            <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" class="h-4 w-4 opacity-60"><path d="M8 8a3 3 0 1 0 0-6 3 3 0 0 0 0 6ZM12.735 14c.618 0 1.093-.561.872-1.139a6.002 6.002 0 0 0-11.215 0c-.22.578.254 1.139.872 1.139h9.47Z" /></svg>
                            <input type="text" bind:value={name} class="grow" placeholder="Isi Nama Lengkap" required />
                        </label>

                        <label class="label text-sm font-medium mt-2 pb-1">Email</label>
                        <label class="input input-bordered flex items-center gap-2 w-full bg-base-100">
                            <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" class="h-4 w-4 opacity-60"><path d="M2.5 3A1.5 1.5 0 0 0 1 4.5v.793c.026.009.051.02.076.032L7.674 8.51c.206.1.446.1.652 0l6.598-3.185A.755.755 0 0 1 15 5.293V4.5A1.5 1.5 0 0 0 13.5 3h-11Z" /><path d="M15 6.954 8.978 9.86a2.25 2.25 0 0 1-1.956 0L1 6.954V11.5A1.5 1.5 0 0 0 2.5 13h11a1.5 1.5 0 0 0 1.5-1.5V6.954Z" /></svg>
                            <input type="email" bind:value={email} class="grow" placeholder="Isi email" required />
                        </label>
                        
                        <label class="label text-sm font-medium mt-2 pb-1">Kata Sandi</label>
                        <label class="input input-bordered flex items-center gap-2 w-full bg-base-100">
                            <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" class="h-4 w-4 opacity-60"><path fill-rule="evenodd" d="M8 1a3.5 3.5 0 0 0-3.5 3.5V7A1.5 1.5 0 0 0 3 8.5v5A1.5 1.5 0 0 0 4.5 15h7a1.5 1.5 0 0 0 1.5-1.5v-5A1.5 1.5 0 0 0 11.5 7V4.5A3.5 3.5 0 0 0 8 1Zm2 6V4.5a2 2 0 1 0-4 0V7h4Z" clip-rule="evenodd" /></svg>
                            <input type={showPassword ? "text" : "password"} bind:value={password} class="grow" placeholder="Minimal 8 karakter" required />
                            <button type="button" class="btn btn-ghost btn-xs btn-circle text-base-content/50 hover:text-base-content" onclick={() => showPassword = !showPassword}>
                                {#if showPassword}
                                    <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor" class="w-4 h-4"><path fill-rule="evenodd" d="M3.28 2.22a.75.75 0 0 0-1.06 1.06l14.5 14.5a.75.75 0 1 0 1.06-1.06l-1.745-1.745a10.029 10.029 0 0 0 3.3-4.38 1.651 1.651 0 0 0 0-1.185A10.004 10.004 0 0 0 9.999 3a9.956 9.956 0 0 0-4.744 1.194L3.28 2.22ZM7.752 6.69l1.092 1.092a2.5 2.5 0 0 1 3.374 3.373l1.091 1.092a4 4 0 0 0-5.557-5.557Zm1.653 4.78-1.531-1.531a2.5 2.5 0 0 0 3.062 3.062l-1.531-1.531Z" clip-rule="evenodd" /></svg>
                                {:else}
                                    <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor" class="w-4 h-4"><path d="M10 12.5a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5Z" /><path fill-rule="evenodd" d="M.664 10.59a1.651 1.651 0 0 1 0-1.186A10.004 10.004 0 0 1 10 3c4.257 0 7.874 2.62 9.336 5.404.542 1.017.542 2.152 0 3.182A10.004 10.004 0 0 1 10 17c-4.257 0-7.874-2.62-9.336-5.404ZM14 10a4 4 0 1 1-8 0 4 4 0 0 1 8 0Z" clip-rule="evenodd" /></svg>
                                {/if}
                            </button>
                        </label>
                        
                        <div class="mt-2 text-sm">
                            <a href="/login" class="link link-hover">Sudah punya akun? Masuk di sini</a>
                        </div>

                            <div class="flex items-center gap-3 mt-4 mb-2">
                                <div class="relative inline-block w-11 h-5 shrink-0">
                                    <input id="terms-toggle" type="checkbox" bind:checked={acceptTerms} class="peer appearance-none w-11 h-5 bg-slate-200 rounded-full checked:bg-slate-800 cursor-pointer transition-colors duration-300" />
                                    <label for="terms-toggle" class="absolute top-0 left-0 w-5 h-5 bg-white rounded-full border border-slate-300 shadow-sm transition-transform duration-300 peer-checked:translate-x-6 peer-checked:border-slate-800 cursor-pointer"></label>
                                </div>
                                <div class="text-slate-600 text-sm select-none">
                                    <span class="font-medium text-base-content block">Syarat & Ketentuan</span>
                                    <button type="button" onclick={() => (document.getElementById('tos_modal') as HTMLDialogElement)?.showModal()} class="text-xs block text-[#4D3685] hover:underline cursor-pointer">
                                        Saya mematuhi aturan pelatihan.
                                    </button>
                                </div>
                            </div>

                            <button type="submit" disabled={isLoading || !acceptTerms} class="btn btn-neutral mt-4 w-full">
                                {isLoading ? 'Memproses...' : 'Daftar'}
                            </button>
                    </fieldset>
                </form>
            </div>
        </div>

    </div>
</div>
</div>

<!-- Modal Terms of Service -->
<dialog id="tos_modal" class="modal">
    <div class="modal-box">
        <h3 class="font-bold text-lg mb-4">Syarat & Ketentuan Aplikasi SIB</h3>
        <div class="py-2 text-sm text-base-content/80 space-y-4 max-h-[50vh] overflow-y-auto">
            <p>Selamat datang di Sistem Induksi BEK (SIB).</p>
            <p>Dengan mendaftar dan menggunakan aplikasi ini, Anda menyatakan setuju untuk mematuhi seluruh aturan pelatihan dan keselamatan kerja (K3) yang berlaku di lingkungan PT BEK.</p>
            <ul class="list-disc pl-5 space-y-1">
                <li>Anda wajib menggunakan data identitas asli saat mendaftar.</li>
                <li>Akun ini bersifat pribadi dan tidak boleh dipindahtangankan.</li>
                <li>Seluruh materi induksi dan pelatihan wajib diselesaikan sesuai dengan jadwal yang telah ditentukan.</li>
                <li>Pelanggaran terhadap aturan K3 dapat dikenakan sanksi sesuai dengan peraturan perusahaan.</li>
            </ul>
            <p>Ketentuan ini dapat berubah sewaktu-waktu sesuai dengan kebijakan manajemen PT BEK.</p>
        </div>
        <div class="modal-action">
            <form method="dialog">
                <button class="btn btn-primary">Saya Mengerti</button>
            </form>
        </div>
    </div>
    <form method="dialog" class="modal-backdrop">
        <button>Tutup</button>
    </form>
</dialog>