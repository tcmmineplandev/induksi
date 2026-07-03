<script lang="ts">
    import { PUBLIC_API_URL } from '$env/static/public';
    import { authStore } from '$lib/stores/auth.svelte';
    import { themeStore, updateThemePreferences } from '$lib/stores/theme.svelte';
    import { showAppModal } from '$lib/stores/modal.svelte';
    import { driver } from 'driver.js';
    import 'driver.js/dist/driver.css';

    // List of 35 standard DaisyUI themes
    const themes = [
        "light", "dark", "cupcake", "bumblebee", "emerald", "corporate", "synthwave", "retro", 
        "cyberpunk", "valentine", "halloween", "garden", "forest", "aqua", "lofi", "pastel", 
        "fantasy", "wireframe", "black", "luxury", "dracula", "cmyk", "autumn", "business", 
        "acid", "lemonade", "night", "coffee", "winter", "dim", "nord", "sunset", "caramellatte", 
        "abyss", "silk"
    ];

    let lightTheme = $state(themeStore.preferredLightTheme);
    let darkTheme = $state(themeStore.preferredDarkTheme);

    let showPasswordModal = $state(false);
    let oldPassword = $state("");
    let newPassword = $state("");
    let confirmPassword = $state("");
    let isSubmittingPassword = $state(false);

    $effect(() => {
        if (authStore.user) {
            const hasSeenSettingsTour = localStorage.getItem('hasSeenSettingsTour');
            if (!hasSeenSettingsTour) {
                setTimeout(() => {
                    const driverObj = driver({
                        showProgress: true,
                        nextBtnText: 'Lanjut &rarr;',
                        prevBtnText: '&larr; Kembali',
                        doneBtnText: 'Selesai',
                        steps: [
                            {
                                element: '#tour-ubah-password',
                                popover: { title: 'Keamanan Akun', description: 'Ganti password Anda jika diperlukan demi menjaga keamanan akun Anda.', side: 'bottom', align: 'center' }
                            },
                            {
                                element: '#tour-ganti-tema',
                                popover: { title: 'Pilih Tema Aplikasi', description: 'Tentukan tema favorit untuk mode Terang dan Gelap yang akan digunakan ketika Anda beralih mode pada tombol Navigasi di atas.', side: 'top', align: 'start' }
                            }
                        ],
                        onDestroyStarted: () => {
                            driverObj.destroy();
                            localStorage.setItem('hasSeenSettingsTour', 'true');
                        }
                    });
                    driverObj.drive();
                }, 1000);
            }
        }
    });

    function applyThemes() {
        updateThemePreferences(lightTheme, darkTheme);
        showAppModal("Berhasil", "Pengaturan tema berhasil disimpan!");
    }

    async function handleResetPassword() {
        showPasswordModal = true;
    }

    async function submitPasswordChange(e: Event) {
        e.preventDefault();
        
        if (newPassword !== confirmPassword) {
            showAppModal("Error", "Konfirmasi password baru tidak cocok.");
            return;
        }
        if (newPassword.length < 6) {
            showAppModal("Error", "Password baru minimal 6 karakter.");
            return;
        }

        isSubmittingPassword = true;
        try {
            const res = await fetch(`${PUBLIC_API_URL}/profile/password`, {
                method: 'PUT',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${authStore.token}`
                },
                body: JSON.stringify({
                    old_password: oldPassword,
                    new_password: newPassword
                })
            });
            const data = await res.json();
            if (res.ok) {
                showAppModal("Berhasil", "Password berhasil diubah!");
                showPasswordModal = false;
                oldPassword = "";
                newPassword = "";
                confirmPassword = "";
            } else {
                showAppModal("Gagal", data.message || "Gagal mengubah password.");
            }
        } catch (error) {
            showAppModal("Error", "Terjadi kesalahan jaringan.");
        } finally {
            isSubmittingPassword = false;
        }
    }
</script>

<svelte:head>
    <title>Setting | SIB</title>
</svelte:head>

<!-- Modal Ganti Password -->
<dialog class="modal {showPasswordModal ? 'modal-open' : ''}">
    <div class="modal-box">
        <h3 class="font-bold text-lg">Ganti Password</h3>
        <p class="py-2 text-sm text-base-content/70">Masukkan password lama Anda dan password baru yang diinginkan.</p>
        
        <form onsubmit={submitPasswordChange} class="flex flex-col gap-4 mt-4">
            <div class="form-control w-full">
                <label class="label"><span class="label-text">Password Lama</span></label>
                <input type="password" bind:value={oldPassword} class="input input-bordered w-full" required />
            </div>
            <div class="form-control w-full">
                <label class="label"><span class="label-text">Password Baru</span></label>
                <input type="password" bind:value={newPassword} class="input input-bordered w-full" required minlength="6" />
            </div>
            <div class="form-control w-full">
                <label class="label"><span class="label-text">Konfirmasi Password Baru</span></label>
                <input type="password" bind:value={confirmPassword} class="input input-bordered w-full" required minlength="6" />
            </div>
            
            <div class="modal-action mt-6">
                <button type="button" class="btn" onclick={() => showPasswordModal = false} disabled={isSubmittingPassword}>Batal</button>
                <button type="submit" class="btn btn-primary" disabled={isSubmittingPassword}>
                    {#if isSubmittingPassword}<span class="loading loading-spinner loading-xs"></span>{/if}
                    Simpan Password
                </button>
            </div>
        </form>
    </div>
</dialog>

<div class="mb-8 flex justify-between items-start">
    <div>
        <h1 class="text-3xl font-extrabold text-base-content tracking-tight">Setting</h1>
        <p class="text-base-content/70 mt-1 max-w-lg">Atur preferensi akun dan tampilan aplikasi Anda di sini.</p>
    </div>
</div>

<div class="grid grid-cols-1 lg:grid-cols-2 gap-8 pb-10">
    
    <!-- Bagian Role / User Management -->
    <div class="card bg-base-100 shadow-md border border-base-200">
        <div class="card-body">
            <h2 class="card-title text-primary"><svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4.354a4 4 0 110 5.292M15 21H3v-1a6 6 0 0112 0v1zm0 0h6v-1a6 6 0 00-9-5.197M13 7a4 4 0 11-8 0 4 4 0 018 0z" /></svg> Role & Pengguna</h2>
            <p class="text-sm text-base-content/70 mb-4">Pengaturan role admin dan manajemen daftar pengguna.</p>
            
            {#if authStore.user?.role === 'admin'}
                <div class="mt-2">
                    <a href="/settings/users" class="btn btn-outline btn-primary w-full sm:w-auto">Kelola Pengguna</a>
                </div>
            {:else}
                <div class="alert alert-info bg-info/10 text-info-content border-info/20 shadow-sm mt-2">
                    <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" class="stroke-current shrink-0 w-6 h-6"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
                    <span>Fitur manajemen pengguna hanya tersedia untuk akun Administrator.</span>
                </div>
            {/if}
        </div>
    </div>

    <!-- Bagian Akun / Reset Password -->
    <div class="card bg-base-100 shadow-md border border-base-200">
        <div class="card-body">
            <h2 class="card-title text-warning"><svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" /></svg> Keamanan Akun</h2>
            <p class="text-sm text-base-content/70 mb-4">Ganti kata sandi untuk akun Anda jika merasa keamanan terancam.</p>
            
            <div class="card-actions">
                <button id="tour-ubah-password" onclick={handleResetPassword} class="btn btn-outline btn-warning w-full sm:w-auto">Ubah Password</button>
            </div>
        </div>
    </div>

    <!-- Bagian Tema Aplikasi -->
    <div class="card bg-base-100 shadow-md border border-base-200 lg:col-span-2" id="tour-ganti-tema">
        <div class="card-body">
            <h2 class="card-title text-secondary"><svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 21a4 4 0 01-4-4V5a2 2 0 012-2h4a2 2 0 012 2v12a4 4 0 01-4 4zm0 0h12a2 2 0 002-2v-4a2 2 0 00-2-2h-2.343M11 7.343l1.657-1.657a2 2 0 012.828 0l2.829 2.829a2 2 0 010 2.828l-8.486 8.485M7 17h.01" /></svg> Tampilan & Tema</h2>
            <p class="text-sm text-base-content/70 mb-4">Pilih 2 tema favorit Anda dari 35 pilihan tema DaisyUI. Tema ini akan digunakan secara bergantian ketika Anda menekan tombol mode terang/gelap di navigasi atas.</p>
            
            <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5 gap-4 pt-4">
                {#each themes as t}
                    <div 
                        class="card bg-base-100 shadow-sm border rounded-2xl {lightTheme === t ? 'border-primary' : darkTheme === t ? 'border-secondary' : 'border-base-300'} relative"
                        data-theme={t}
                    >
                        <div class="p-3">
                            <div class="flex justify-between items-center mb-2">
                                <span class="font-bold text-xs capitalize text-base-content">{t}</span>
                                <div class="flex flex-col gap-2">
                                    <label class="cursor-pointer flex items-center justify-between tooltip tooltip-left" data-tip="Jadikan Tema Terang">
                                        <span class="text-[10px] mr-2">☀️</span>
                                        <input 
                                            type="checkbox" 
                                            class="toggle toggle-xs toggle-primary toggle-round-forced" 
                                            checked={lightTheme === t}
                                            onchange={(e) => { if (e.currentTarget.checked) { lightTheme = t; updateThemePreferences(lightTheme, darkTheme); } }}
                                        />
                                    </label>
                                    <label class="cursor-pointer flex items-center justify-between tooltip tooltip-left" data-tip="Jadikan Tema Gelap">
                                        <span class="text-[10px] mr-2">🌙</span>
                                        <input 
                                            type="checkbox" 
                                            class="toggle toggle-xs toggle-secondary toggle-round-forced" 
                                            checked={darkTheme === t}
                                            onchange={(e) => { if (e.currentTarget.checked) { darkTheme = t; updateThemePreferences(lightTheme, darkTheme); } }}
                                        />
                                    </label>
                                </div>
                            </div>
                            <div class="flex gap-1 h-6 w-full rounded-lg overflow-hidden shadow-sm mt-1 border border-base-200/50">
                                <div class="bg-primary flex-1"></div>
                                <div class="bg-secondary flex-1"></div>
                                <div class="bg-accent flex-1"></div>
                                <div class="bg-neutral flex-1"></div>
                            </div>
                        </div>
                    </div>
                {/each}
            </div>
        </div>
    </div>
</div>

<style>
    /* Force rounded corners on toggle track and thumb regardless of theme */
    :global(.toggle-round-forced) {
        border-radius: 9999px !important;
    }
    :global(.toggle-round-forced::before),
    :global(.toggle-round-forced::after) {
        border-radius: 9999px !important;
    }
</style>
