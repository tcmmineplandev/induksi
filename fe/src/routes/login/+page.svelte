<script lang="ts">
    import { goto } from '$app/navigation';
    import { loginUser, verifyOTP } from '$lib/api/auth';
    import { authStore } from '$lib/stores/auth.svelte';
    import { ApiError } from '$lib/api/client';
    import { PUBLIC_API_URL } from '$env/static/public';

    let email = $state('');
    let password = $state('');
    let rememberMe = $state(true);
    let isLoading = $state(false);
    let step = $state<'login' | 'otp' | 'forgot_email' | 'forgot_sent' | 'forgot_reset'>('login');
    let otpCode = $state('');
    let otpArray = $state(['', '', '', '', '', '']);
    let errorMessage = $state('');
    let showPassword = $state(false);
    let resetPassword = $state('');
    let confirmResetPassword = $state('');
    let resetOtp = $state('');

    async function handleSubmit(e: SubmitEvent) {
        e.preventDefault();
        errorMessage = '';
        isLoading = true;

        try {
            const result = await loginUser({ email, password });
            
            if ('requires_otp' in result && result.requires_otp) {
                step = 'otp';
                return;
            }

            if ('token' in result) {
                authStore.setAuth(result.token, result.user, rememberMe);
                goto(result.user.role === 'admin' ? '/materi' : '/dashboard');
            }
            
        } catch (err) {
            errorMessage = err instanceof ApiError ? err.message : 'Gagal masuk. Coba lagi.';
        } finally {
            isLoading = false;
        }
    }

    async function handleVerifyOTP(e: SubmitEvent) {
        e.preventDefault();
        errorMessage = '';
        isLoading = true;

        try {
            const result = await verifyOTP({ email, code: otpCode });
            authStore.setAuth(result.token, result.user, rememberMe);
            goto(result.user.role === 'admin' ? '/materi' : '/dashboard');
        } catch (err) {
            errorMessage = err instanceof ApiError ? err.message : 'Kode OTP salah. Coba lagi.';
        } finally {
            isLoading = false;
        }
    }

    async function handleForgotEmail(e: SubmitEvent) {
        e.preventDefault();
        if (!email) {
            errorMessage = 'Masukkan email Anda.';
            return;
        }
        isLoading = true;
        errorMessage = '';
        try {
            const res = await fetch(`${PUBLIC_API_URL}/auth/forgot-password`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ email })
            });
            const json = await res.json();
            if (json.success) {
                step = 'forgot_sent';
            } else {
                errorMessage = json.error || 'Gagal memproses permintaan.';
            }
        } catch (err) {
            errorMessage = 'Terjadi kesalahan koneksi.';
        } finally {
            isLoading = false;
        }
    }

    function handleSimulateEmailClick() {
        step = 'forgot_reset';
        resetOtp = '';
        resetPassword = '';
        confirmResetPassword = '';
    }

    async function handleResetPassword(e: SubmitEvent) {
        e.preventDefault();
        if (!resetOtp) {
            errorMessage = 'Kode OTP harus diisi.';
            return;
        }
        if (resetPassword !== confirmResetPassword) {
            errorMessage = 'Konfirmasi password tidak cocok.';
            return;
        }
        if (resetPassword.length < 6) {
            errorMessage = 'Password minimal 6 karakter.';
            return;
        }
        isLoading = true;
        errorMessage = '';
        try {
            const res = await fetch(`${PUBLIC_API_URL}/auth/reset-password`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ email, code: resetOtp, new_password: resetPassword })
            });
            const json = await res.json();
            if (json.success) {
                alert('Password berhasil diperbarui. Silakan login dengan password baru.');
                step = 'login';
                password = '';
                resetOtp = '';
                resetPassword = '';
                confirmResetPassword = '';
            } else {
                errorMessage = json.error || 'Gagal mengubah password.';
            }
        } catch (err) {
            errorMessage = 'Terjadi kesalahan koneksi.';
        } finally {
            isLoading = false;
        }
    }
</script>

<svelte:head>
    <title>Masuk — Training App</title>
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

    <div class="hero-content flex-col lg:flex-row-reverse w-full max-w-5xl relative" style="z-index: auto;">
        
        <div class="text-center md:ml-8 flex flex-col items-center w-full">
            
            <!-- Logo SIB -->
            <div class="flex justify-center items-center w-full mb-8">
                <img src="/images/BEKRM.png" alt="SIB Logo" class="h-28 sm:h-36 object-contain ml-6 sm:ml-0" />
            </div>
            
            <h1 class="text-5xl font-bold">Login sekarang!</h1>
            <p class="py-6 text-base-content/80 max-w-lg">
                Selamat datang di Aplikasi SIB. 
                Silakan masuk menggunakan akun Anda.
            </p>
        </div>
        
        <div class="card bg-base-100 w-full max-w-sm shrink-0 shadow-2xl">
            <div class="card-body">
                
                <!-- Title SIB di dalam form -->
                <div class="mb-8 text-center mt-2 w-full">
                    <span class="text-2xl font-bold text-[#4D3685] tracking-tight leading-tight block">Sistem Induksi BEK</span>
                </div>

                {#if step === 'login'}
                    <form onsubmit={handleSubmit}>
                        <fieldset class="fieldset">
                            
                            {#if errorMessage}
                                <div class="alert alert-error text-sm text-error-content p-3 mb-2 rounded-md">
                                    {errorMessage}
                                </div>
                            {/if}

                            <label class="label text-sm font-medium pb-1">Email</label>
                            <label class="input input-bordered flex items-center gap-2 w-full bg-base-100">
                                <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" class="h-4 w-4 opacity-60"><path d="M2.5 3A1.5 1.5 0 0 0 1 4.5v.793c.026.009.051.02.076.032L7.674 8.51c.206.1.446.1.652 0l6.598-3.185A.755.755 0 0 1 15 5.293V4.5A1.5 1.5 0 0 0 13.5 3h-11Z" /><path d="M15 6.954 8.978 9.86a2.25 2.25 0 0 1-1.956 0L1 6.954V11.5A1.5 1.5 0 0 0 2.5 13h11a1.5 1.5 0 0 0 1.5-1.5V6.954Z" /></svg>
                                <input type="text" bind:value={email} class="grow" placeholder="Login Username/Email" required />
                            </label>
                            
                            <label class="label text-sm font-medium mt-2 pb-1">Kata Sandi</label>
                            <label class="input input-bordered flex items-center gap-2 w-full bg-base-100">
                                <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" class="h-4 w-4 opacity-60"><path fill-rule="evenodd" d="M8 1a3.5 3.5 0 0 0-3.5 3.5V7A1.5 1.5 0 0 0 3 8.5v5A1.5 1.5 0 0 0 4.5 15h7a1.5 1.5 0 0 0 1.5-1.5v-5A1.5 1.5 0 0 0 11.5 7V4.5A3.5 3.5 0 0 0 8 1Zm2 6V4.5a2 2 0 1 0-4 0V7h4Z" clip-rule="evenodd" /></svg>
                                <input type={showPassword ? "text" : "password"} bind:value={password} class="grow" placeholder="••••••••" required />
                                <button type="button" class="btn btn-ghost btn-xs btn-circle text-base-content/50 hover:text-base-content" onclick={() => showPassword = !showPassword}>
                                    {#if showPassword}
                                        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor" class="w-4 h-4"><path fill-rule="evenodd" d="M3.28 2.22a.75.75 0 0 0-1.06 1.06l14.5 14.5a.75.75 0 1 0 1.06-1.06l-1.745-1.745a10.029 10.029 0 0 0 3.3-4.38 1.651 1.651 0 0 0 0-1.185A10.004 10.004 0 0 0 9.999 3a9.956 9.956 0 0 0-4.744 1.194L3.28 2.22ZM7.752 6.69l1.092 1.092a2.5 2.5 0 0 1 3.374 3.373l1.091 1.092a4 4 0 0 0-5.557-5.557Zm1.653 4.78-1.531-1.531a2.5 2.5 0 0 0 3.062 3.062l-1.531-1.531Z" clip-rule="evenodd" /></svg>
                                    {:else}
                                        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor" class="w-4 h-4"><path d="M10 12.5a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5Z" /><path fill-rule="evenodd" d="M.664 10.59a1.651 1.651 0 0 1 0-1.186A10.004 10.004 0 0 1 10 3c4.257 0 7.874 2.62 9.336 5.404.542 1.017.542 2.152 0 3.182A10.004 10.004 0 0 1 10 17c-4.257 0-7.874-2.62-9.336-5.404ZM14 10a4 4 0 1 1-8 0 4 4 0 0 1 8 0Z" clip-rule="evenodd" /></svg>
                                    {/if}
                                </button>
                            </label>
                            
                            <div class="mt-2 text-sm">
                                <a href="/register" class="link link-hover">Belum punya akun? Daftar</a>
                            </div>

                            <div class="flex items-center justify-between mt-4 mb-2">
                                <div class="flex items-center gap-3">
                                    <div class="relative inline-block w-11 h-5 shrink-0">
                                        <input id="remember-me-toggle" type="checkbox" bind:checked={rememberMe} class="peer appearance-none w-11 h-5 bg-slate-200 rounded-full checked:bg-slate-800 cursor-pointer transition-colors duration-300" />
                                        <label for="remember-me-toggle" class="absolute top-0 left-0 w-5 h-5 bg-white rounded-full border border-slate-300 shadow-sm transition-transform duration-300 peer-checked:translate-x-6 peer-checked:border-slate-800 cursor-pointer"></label>
                                    </div>
                                    <label for="remember-me-toggle" class="text-slate-600 text-sm cursor-pointer select-none">
                                        <span class="text-base-content/60 text-xs block">Remember Me</span>
                                    </label>
                                </div>
                                <button type="button" onclick={() => { step = 'forgot_email'; errorMessage = ''; }} class="text-xs font-medium link link-hover text-[#4D3685]">Lupa kata sandi?</button>
                            </div>

                            <button type="submit" disabled={isLoading} class="btn btn-neutral mt-4 w-full">
                                {isLoading ? 'Memproses...' : 'Login'}
                            </button>

                            <div class="divider text-base-content/50 text-xs mt-6 mb-3 uppercase font-medium tracking-wider">atau</div>

                            <div class="flex flex-col gap-2.5">
                                <button type="button" onclick={() => window.location.href = `${PUBLIC_API_URL}/auth/google/login`} class="btn bg-base-100 hover:bg-base-200 border border-base-300 w-full shadow-sm text-base-content font-medium">
                                    <svg class="h-5 w-5 mr-1" viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg"><path d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z" fill="#4285F4"/><path d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z" fill="#34A853"/><path d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z" fill="#FBBC05"/><path d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z" fill="#EA4335"/></svg>
                                    Lanjut dengan Google
                                </button>
                                <button type="button" onclick={() => window.location.href = `${PUBLIC_API_URL}/auth/outlook/login`} class="btn bg-base-100 hover:bg-base-200 border border-base-300 w-full shadow-sm text-base-content font-medium">
                                    <svg class="h-5 w-5 mr-1" viewBox="0 0 21 21" xmlns="http://www.w3.org/2000/svg"><path d="M10 0H0v10h10V0z" fill="#f25022"/><path d="M21 0H11v10h10V0z" fill="#7fba00"/><path d="M10 11H0v10h10V11z" fill="#00a4ef"/><path d="M21 11H11v10h10V11z" fill="#ffb900"/></svg>
                                    Lanjut dengan Outlook
                                </button>
                            </div>

                        </fieldset>
                    </form>
                {:else if step === 'forgot_email'}
                    <form onsubmit={handleForgotEmail}>
                        <fieldset class="fieldset">
                            <h2 class="text-xl font-bold mb-2">Lupa Kata Sandi</h2>
                            <p class="text-sm text-base-content/70 mb-4">Masukkan email Anda. Kami akan mengirimkan tautan untuk mengatur ulang kata sandi.</p>

                            {#if errorMessage}
                                <div class="alert alert-error text-sm text-error-content p-3 mb-2 rounded-md">
                                    {errorMessage}
                                </div>
                            {/if}

                            <label class="label text-sm font-medium pb-1">Email</label>
                            <label class="input input-bordered flex items-center gap-2 w-full bg-base-100 mb-4">
                                <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" class="h-4 w-4 opacity-60"><path d="M2.5 3A1.5 1.5 0 0 0 1 4.5v.793c.026.009.051.02.076.032L7.674 8.51c.206.1.446.1.652 0l6.598-3.185A.755.755 0 0 1 15 5.293V4.5A1.5 1.5 0 0 0 13.5 3h-11Z" /><path d="M15 6.954 8.978 9.86a2.25 2.25 0 0 1-1.956 0L1 6.954V11.5A1.5 1.5 0 0 0 2.5 13h11a1.5 1.5 0 0 0 1.5-1.5V6.954Z" /></svg>
                                <input type="email" bind:value={email} class="grow" placeholder="Isi email" required />
                            </label>

                            <button type="submit" disabled={isLoading} class="btn btn-neutral w-full">
                                {isLoading ? 'Memproses...' : 'Kirim Tautan'}
                            </button>
                            
                            <button type="button" onclick={() => { step = 'login'; errorMessage = ''; }} class="btn btn-ghost w-full mt-2">
                                Kembali ke Login
                            </button>
                        </fieldset>
                    </form>

                {:else if step === 'forgot_sent'}
                    <div class="text-center py-4">
                        <div class="mx-auto flex items-center justify-center h-16 w-16 rounded-full bg-green-100 mb-4">
                            <svg class="h-8 w-8 text-green-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
                            </svg>
                        </div>
                        <h2 class="text-xl font-bold mb-2">Periksa Email Anda</h2>
                        <p class="text-sm text-base-content/70 mb-6">Kami telah mengirimkan tautan untuk mengubah kata sandi ke <strong>{email}</strong>.</p>
                        
                        <button type="button" onclick={handleSimulateEmailClick} class="btn btn-primary w-full text-sm">
                            Lanjut ke Atur Ulang Password
                        </button>
                    </div>

                {:else if step === 'forgot_reset'}
                    <form onsubmit={handleResetPassword}>
                        <fieldset class="fieldset">
                            <h2 class="text-xl font-bold mb-2">Buat Kata Sandi Baru</h2>
                            <p class="text-sm text-base-content/70 mb-4">Silakan masukkan kata sandi baru Anda.</p>

                            {#if errorMessage}
                                <div class="alert alert-error text-sm text-error-content p-3 mb-2 rounded-md">
                                    {errorMessage}
                                </div>
                            {/if}

                            <label class="label text-sm font-medium pb-1">Kode OTP</label>
                            <label class="input input-bordered flex items-center gap-2 w-full bg-base-100 mb-2">
                                <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" class="h-4 w-4 opacity-60"><path d="M8 8a2 2 0 1 1-4 0 2 2 0 0 1 4 0ZM2 8a6 6 0 1 1 12 0A6 6 0 0 1 2 8Z" /></svg>
                                <input type="text" bind:value={resetOtp} class="grow" placeholder="6 digit OTP" required />
                            </label>

                            <label class="label text-sm font-medium pb-1">Kata Sandi Baru</label>
                            <label class="input input-bordered flex items-center gap-2 w-full bg-base-100 mb-2">
                                <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" class="h-4 w-4 opacity-60"><path fill-rule="evenodd" d="M8 1a3.5 3.5 0 0 0-3.5 3.5V7A1.5 1.5 0 0 0 3 8.5v5A1.5 1.5 0 0 0 4.5 15h7a1.5 1.5 0 0 0 1.5-1.5v-5A1.5 1.5 0 0 0 11.5 7V4.5A3.5 3.5 0 0 0 8 1Zm2 6V4.5a2 2 0 1 0-4 0V7h4Z" clip-rule="evenodd" /></svg>
                                <input type={showPassword ? "text" : "password"} bind:value={resetPassword} class="grow" placeholder="Minimal 8 karakter" required />
                                <button type="button" class="btn btn-ghost btn-xs btn-circle text-base-content/50 hover:text-base-content" onclick={() => showPassword = !showPassword}>
                                    {#if showPassword}
                                        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor" class="w-4 h-4"><path fill-rule="evenodd" d="M3.28 2.22a.75.75 0 0 0-1.06 1.06l14.5 14.5a.75.75 0 1 0 1.06-1.06l-1.745-1.745a10.029 10.029 0 0 0 3.3-4.38 1.651 1.651 0 0 0 0-1.185A10.004 10.004 0 0 0 9.999 3a9.956 9.956 0 0 0-4.744 1.194L3.28 2.22ZM7.752 6.69l1.092 1.092a2.5 2.5 0 0 1 3.374 3.373l1.091 1.092a4 4 0 0 0-5.557-5.557Zm1.653 4.78-1.531-1.531a2.5 2.5 0 0 0 3.062 3.062l-1.531-1.531Z" clip-rule="evenodd" /></svg>
                                    {:else}
                                        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor" class="w-4 h-4"><path d="M10 12.5a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5Z" /><path fill-rule="evenodd" d="M.664 10.59a1.651 1.651 0 0 1 0-1.186A10.004 10.004 0 0 1 10 3c4.257 0 7.874 2.62 9.336 5.404.542 1.017.542 2.152 0 3.182A10.004 10.004 0 0 1 10 17c-4.257 0-7.874-2.62-9.336-5.404ZM14 10a4 4 0 1 1-8 0 4 4 0 0 1 8 0Z" clip-rule="evenodd" /></svg>
                                    {/if}
                                </button>
                            </label>

                            <label class="label text-sm font-medium pb-1 mt-2">Konfirmasi Kata Sandi</label>
                            <label class="input input-bordered flex items-center gap-2 w-full bg-base-100 mb-6">
                                <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" class="h-4 w-4 opacity-60"><path fill-rule="evenodd" d="M8 1a3.5 3.5 0 0 0-3.5 3.5V7A1.5 1.5 0 0 0 3 8.5v5A1.5 1.5 0 0 0 4.5 15h7a1.5 1.5 0 0 0 1.5-1.5v-5A1.5 1.5 0 0 0 11.5 7V4.5A3.5 3.5 0 0 0 8 1Zm2 6V4.5a2 2 0 1 0-4 0V7h4Z" clip-rule="evenodd" /></svg>
                                <input type={showPassword ? "text" : "password"} bind:value={confirmResetPassword} class="grow" placeholder="Ulangi kata sandi" required />
                            </label>

                            <button type="submit" disabled={isLoading} class="btn btn-neutral w-full">
                                {isLoading ? 'Menyimpan...' : 'Simpan & Login'}
                            </button>
                        </fieldset>
                    </form>
                {:else}
                    <form onsubmit={handleVerifyOTP}>
                        <fieldset class="fieldset">
                            
                            {#if errorMessage}
                                <div class="alert alert-error text-sm text-error-content p-3 mb-2 rounded-md">
                                    {errorMessage}
                                </div>
                            {/if}

                            <div class="mb-4">
                                <p class="text-sm">Kami telah mengirimkan 6 digit kode OTP ke email <strong>{email}</strong>. Silakan periksa kotak masuk atau folder spam Anda.</p>
                            </div>

                            <label class="label text-sm font-medium pb-1 mt-2">Kode OTP</label>
                            <div class="flex justify-center w-full mb-6">
                                <label class="otp mx-auto">
                                    <span></span>
                                    <span></span>
                                    <span></span>
                                    <span></span>
                                    <span></span>
                                    <span></span>
                                    <input type="text" bind:value={otpCode} autocomplete="one-time-code" inputmode="numeric" maxlength="6" required />
                                </label>
                            </div>

                            <div class="flex flex-col gap-2 mt-6">
                                <button type="submit" disabled={isLoading || otpCode.length < 6} class="btn btn-primary w-full">
                                    {isLoading ? 'Memverifikasi...' : 'Verifikasi OTP'}
                                </button>
                                <button type="button" class="btn btn-ghost w-full" onclick={() => step = 'login'} disabled={isLoading}>
                                    Kembali
                                </button>
                            </div>

                        </fieldset>
                    </form>
                {/if}
            </div>
        </div>

    </div>
</div>
</div>