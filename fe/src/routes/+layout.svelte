<script lang="ts">
	import '../app.css';
	import { page } from '$app/stores';
	import { goto } from '$app/navigation';
	import { authStore } from '$lib/stores/auth.svelte';
    import { appModalStore, hideAppModal, handleModalOk } from '$lib/stores/modal.svelte';
    import { themeStore, initTheme, toggleTheme } from '$lib/stores/theme.svelte';
    import { onMount } from 'svelte';
    import { driver } from 'driver.js';
    import 'driver.js/dist/driver.css';

	let { children } = $props();
    let isCompact = $state(true);

    $effect(() => {
        const dialog = document.getElementById('global_app_modal') as HTMLDialogElement;
        if (dialog) {
            if (appModalStore.isOpen) {
                dialog.showModal();
            } else {
                dialog.close();
            }
        }
    });

    onMount(() => {
        initTheme();
    });

    $effect(() => {
        // Onboarding Tour Logic for New Users
        if (authStore.user && !authStore.user.is_profile_complete) {
            const hasSeenTour = localStorage.getItem('hasSeenOnboarding');
            if (!hasSeenTour) {
                setTimeout(() => {
                    showToast = true; // Show toast so it can be targeted
                    setTimeout(() => {
                        const driverObj = driver({
                            showProgress: true,
                            nextBtnText: 'Lanjut &rarr;',
                            prevBtnText: '&larr; Kembali',
                            doneBtnText: 'Selesai',
                            steps: [
                                {
                                    element: '#tour-welcome-toast',
                                    popover: { title: 'Selamat Datang! 🎉', description: 'Pendaftaran Anda berhasil. Mari kita lihat sekilas apa yang harus Anda lakukan selanjutnya.', side: 'bottom', align: 'center' }
                                },
                                {
                                    element: '#tour-theme-toggle',
                                    popover: { title: 'Ganti Tema', description: 'Klik di sini untuk beralih antara Mode Terang (Light) dan Gelap (Dark) sesuai selera Anda.', side: 'bottom', align: 'center' }
                                },
                                {
                                    element: '#tour-notification-bell',
                                    popover: { title: 'Notifikasi', description: 'Di sini Anda bisa mengecek pemberitahuan penting.', side: 'bottom', align: 'center' }
                                },
                                {
                                    element: '#tour-profile-menu',
                                    popover: { title: 'Profil & Pengaturan', description: 'Klik menu ini untuk Melengkapi Profil Anda, atau mengubah Kata Sandi (Password) Anda di dalam menu Lengkapi Profil.', side: 'bottom', align: 'end' }
                                }
                            ],
                            onDestroyStarted: () => {
                                driverObj.destroy();
                                localStorage.setItem('hasSeenOnboarding', 'true');
                                showToast = false;
                            }
                        });
                        driverObj.drive();
                    }, 500); // Wait for toast animation
                }, 1000); // Delay after initial load
            }
        }
    });

    // Toast State
    let showToast = $state(false);
    let toastTimeout: any;
    function showNotificationToast() {
        showToast = true;
        if (toastTimeout) clearTimeout(toastTimeout);
        toastTimeout = setTimeout(() => showToast = false, 5000);
    }


    let sidebarTimeout: ReturnType<typeof setTimeout>;
    function toggleSidebar() {
        isCompact = !isCompact;
        if (!isCompact) {
            if (sidebarTimeout) clearTimeout(sidebarTimeout);
            sidebarTimeout = setTimeout(() => {
                isCompact = true;
            }, 5000);
        } else {
            if (sidebarTimeout) clearTimeout(sidebarTimeout);
        }
    }

    function handleLogout() {
        authStore.logout();
        goto('/login');
    }
</script>

{#if !['/login', '/register'].includes($page.url.pathname) && authStore.isLoggedIn}
    <!-- PRIVATE DASHBOARD LAYOUT -->
    <div class="drawer lg:drawer-open">
        <input id="main-drawer" type="checkbox" class="drawer-toggle" />
        
        <div class="drawer-content flex flex-col bg-base-200 min-h-screen">
            <!-- NAVBAR -->
            <div class="navbar bg-base-100 shadow-sm sticky top-0 z-30 px-2 sm:px-4">
                <div class="navbar-start flex items-center gap-1 sm:gap-2">
                    <label for="main-drawer" class="btn btn-square btn-ghost lg:hidden"><svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h7" /></svg></label>
                    <button onclick={toggleSidebar} class="btn btn-square btn-ghost hidden lg:flex"><svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h7" /></svg></button>
                    <a class="btn btn-ghost text-xl font-bold px-1 hidden sm:flex">SIB</a>
                    
                    <!-- MEGAMENU -->
                    <button class="btn sm:hidden ml-2" popovertarget="my-megamenu-1">Menu</button>

                    <div class="megamenu max-sm:megamenu-vertical p-2 border border-base-300 rounded-box" id="my-megamenu-1" popover>
                        <span class="megamenu-active"></span>

                        <button popovertarget="a1">Services</button>
                        <div id="a1" popover>
                            <ul class="menu">
                            <li><a>Enterprise</a></li>
                            <li><a>CRM software</a></li>
                            <li><a>Security</a></li>
                            <li><a>Consulting</a></li>
                            </ul>
                        </div>

                        <button popovertarget="a2">AI</button>
                        <div id="a2" popover>
                            <ul class="menu">
                            <li><a>AI infrastructure</a></li>
                            <li><a>Image generation</a></li>
                            <li><a>MCP servers</a></li>
                            </ul>
                        </div>

                        <button popovertarget="a3">Cloud Solutions</button>
                        <div id="a3" popover>
                            <ul class="menu">
                            <li><a>Cloud computing</a></li>
                            <li><a>Storage solutions</a></li>
                            <li><a>Database services</a></li>
                            <li><a>CDN performance</a></li>
                            </ul>
                        </div>
                    </div>
                </div>
                
                <div class="navbar-end gap-2 sm:gap-3">
                    
                <!-- NOTIFICATION BELL -->
                <div class="tooltip tooltip-bottom" data-tip="Notifikasi">
                    <button id="tour-notification-bell" class="btn btn-ghost btn-circle" onclick={showNotificationToast}>
                        <div class="indicator">
                            {#if authStore.user && !authStore.user.is_profile_complete}
                                <span class="indicator-item badge badge-secondary badge-sm mt-1 mr-1 animate-bounce shadow-lg shadow-secondary/50">1</span>
                            {/if}
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 {authStore.user && !authStore.user.is_profile_complete ? 'animate-pulse text-secondary' : ''}" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.165 6 8.388 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9" /></svg>
                        </div>
                    </button>
                </div>

                    <!-- THEME TOGGLE -->
                    <div class="tooltip tooltip-bottom" data-tip="Ganti Tema">
                        <label id="tour-theme-toggle" class="swap swap-rotate btn btn-ghost btn-circle">
                            <input type="checkbox" onchange={toggleTheme} checked={themeStore.isDarkMode} />

                            <!-- sun icon -->
                            <svg
                                class="swap-on h-6 w-6 fill-current"
                                xmlns="http://www.w3.org/2000/svg"
                                viewBox="0 0 24 24">
                                <path
                                d="M5.64,17l-.71.71a1,1,0,0,0,0,1.41,1,1,0,0,0,1.41,0l.71-.71A1,1,0,0,0,5.64,17ZM5,12a1,1,0,0,0-1-1H3a1,1,0,0,0,0,2H4A1,1,0,0,0,5,12Zm7-7a1,1,0,0,0,1-1V3a1,1,0,0,0-2,0V4A1,1,0,0,0,12,5ZM5.64,7.05a1,1,0,0,0,.7.29,1,1,0,0,0,.71-.29,1,1,0,0,0,0-1.41l-.71-.71A1,1,0,0,0,4.93,6.34Zm12,.29a1,1,0,0,0,.7-.29l.71-.71a1,1,0,1,0-1.41-1.41L17,5.64a1,1,0,0,0,0,1.41A1,1,0,0,0,17.66,7.34ZM21,11H20a1,1,0,0,0,0,2h1a1,1,0,0,0,0-2Zm-9,8a1,1,0,0,0-1,1v1a1,1,0,0,0,2,0V20A1,1,0,0,0,12,19ZM18.36,17A1,1,0,0,0,17,18.36l.71.71a1,1,0,0,0,1.41,0,1,1,0,0,0,0-1.41ZM12,6.5A5.5,5.5,0,1,0,17.5,12,5.51,5.51,0,0,0,12,6.5Zm0,9A3.5,3.5,0,1,1,15.5,12,3.5,3.5,0,0,1,12,15.5Z" />
                            </svg>

                            <!-- moon icon -->
                            <svg
                                class="swap-off h-6 w-6 fill-current"
                                xmlns="http://www.w3.org/2000/svg"
                                viewBox="0 0 24 24">
                                <path
                                d="M21.64,13a1,1,0,0,0-1.05-.14,8.05,8.05,0,0,1-3.37.73A8.15,8.15,0,0,1,9.08,5.49a8.59,8.59,0,0,1,.25-2A1,1,0,0,0,8,2.36,10.14,10.14,0,1,0,22,14.05,1,1,0,0,0,21.64,13Zm-9.5,6.69A8.14,8.14,0,0,1,7.08,5.22v.27A10.15,10.15,0,0,0,17.22,15.63a9.79,9.79,0,0,0,2.1-.22A8.11,8.11,0,0,1,12.14,19.73Z" />
                            </svg>
                        </label>
                    </div>

                    <div id="tour-profile-menu" class="dropdown dropdown-end ml-1 tooltip tooltip-bottom" data-tip="Profil & Akun">
                        <div tabindex="0" role="button" class="btn btn-ghost btn-circle avatar border border-base-300">
                            <div class="w-9 rounded-full">
                                <img alt="Profile" src={authStore.user?.photo_url || 'https://img.daisyui.com/images/profile/demo/spiderperson@192.webp'} />
                            </div>
                        </div>
                        <ul tabindex="-1" class="menu menu-sm dropdown-content bg-base-100 rounded-box z-[1] mt-3 w-40 p-2 shadow-2xl border border-base-200">
                            <li class="menu-title text-center text-primary font-bold">{authStore.user?.alias_name || authStore.user?.name || 'User'}</li>
                            <li><button onclick={() => goto('/complete-profile')} class="font-bold text-accent">{authStore.user?.is_profile_complete ? 'Edit Profil' : 'Lengkapi Profil'}</button></li>
                            {#if authStore.user?.role === 'admin'}
                                <li><button onclick={() => goto('/materi')} class="text-secondary font-bold">Menu Admin</button></li>
                            {/if}
                            <li><button onclick={handleLogout} class="text-error mt-2 font-bold">Keluar</button></li>
                        </ul>
                    </div>
                </div>
            </div>

            <!-- MAIN CONTENT -->
            <main class="flex-grow p-4 sm:p-6 lg:p-8 pb-32 flex flex-col max-w-7xl w-full mx-auto relative">
                {@render children()}
            </main>

            <!-- TOAST NOTIFICATION -->
            {#if showToast}
            <div id="tour-welcome-toast" class="toast toast-top toast-center mt-16 z-50">
                <div class="alert alert-info shadow-lg flex items-start">
                    <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" class="stroke-current shrink-0 w-6 h-6"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
                    <div class="text-left">
                        <h3 class="font-bold">Selamat berhasil daftar!</h3>
                        <div class="text-xs mt-1">Lengkapi profil untuk bisa memulai materi induksi dan refreshment.</div>
                    </div>
                </div>
            </div>
            {/if}

            <!-- FOOTER -->
            <footer class="footer sm:footer-horizontal bg-neutral text-neutral-content items-center p-4">
                <aside class="grid-flow-col items-center">
                    <svg
                    width="36"
                    height="36"
                    viewBox="0 0 24 24"
                    xmlns="http://www.w3.org/2000/svg"
                    fill-rule="evenodd"
                    clip-rule="evenodd"
                    class="fill-current">
                    <path
                        d="M22.672 15.226l-2.432.811.841 2.515c.33 1.019-.209 2.127-1.23 2.456-1.15.325-2.148-.321-2.463-1.226l-.84-2.518-5.013 1.677.84 2.517c.391 1.203-.434 2.542-1.831 2.542-.88 0-1.601-.564-1.86-1.314l-.842-2.516-2.431.809c-1.135.328-2.145-.317-2.463-1.229-.329-1.018.211-2.127 1.231-2.456l2.432-.809-1.621-4.823-2.432.808c-1.355.384-2.558-.59-2.558-1.839 0-.817.509-1.582 1.327-1.846l2.433-.809-.842-2.515c-.33-1.02.211-2.129 1.232-2.458 1.02-.329 2.13.209 2.461 1.229l.842 2.515 5.011-1.677-.839-2.517c-.403-1.238.484-2.553 1.843-2.553.819 0 1.585.509 1.85 1.326l.841 2.517 2.431-.81c1.02-.33 2.131.211 2.461 1.229.332 1.018-.21 2.126-1.23 2.456l-2.433.809 1.622 4.823 2.433-.809c1.242-.401 2.557.484 2.557 1.838 0 .819-.51 1.583-1.328 1.847m-8.992-6.428l-5.01 1.675 1.619 4.828 5.011-1.674-1.62-4.829z"></path>
                    </svg>
                    <p>Copyright © {new Date().getFullYear()} - PT Induksi Tambang</p>
                </aside>
                <nav class="grid-flow-col gap-4 md:place-self-center md:justify-self-end">
                    <a>
                    <svg
                        xmlns="http://www.w3.org/2000/svg"
                        width="24"
                        height="24"
                        viewBox="0 0 24 24"
                        class="fill-current">
                        <path
                        d="M24 4.557c-.883.392-1.832.656-2.828.775 1.017-.609 1.798-1.574 2.165-2.724-.951.564-2.005.974-3.127 1.195-.897-.957-2.178-1.555-3.594-1.555-3.179 0-5.515 2.966-4.797 6.045-4.091-.205-7.719-2.165-10.148-5.144-1.29 2.213-.669 5.108 1.523 6.574-.806-.026-1.566-.247-2.229-.616-.054 2.281 1.581 4.415 3.949 4.89-.693.188-1.452.232-2.224.084.626 1.956 2.444 3.379 4.6 3.419-2.07 1.623-4.678 2.348-7.29 2.04 2.179 1.397 4.768 2.212 7.548 2.212 9.142 0 14.307-7.721 13.995-14.646.962-.695 1.797-1.562 2.457-2.549z"></path>
                    </svg>
                    </a>
                    <a>
                    <svg
                        xmlns="http://www.w3.org/2000/svg"
                        width="24"
                        height="24"
                        viewBox="0 0 24 24"
                        class="fill-current">
                        <path
                        d="M19.615 3.184c-3.604-.246-11.631-.245-15.23 0-3.897.266-4.356 2.62-4.385 8.816.029 6.185.484 8.549 4.385 8.816 3.6.245 11.626.246 15.23 0 3.897-.266 4.356-2.62 4.385-8.816-.029-6.185-.484-8.549-4.385-8.816zm-10.615 12.816v-8l8 3.993-8 4.007z"></path>
                    </svg>
                    </a>
                    <a>
                    <svg
                        xmlns="http://www.w3.org/2000/svg"
                        width="24"
                        height="24"
                        viewBox="0 0 24 24"
                        class="fill-current">
                        <path
                        d="M9 8h-3v4h3v12h5v-12h3.642l.358-4h-4v-1.667c0-.955.192-1.333 1.115-1.333h2.885v-5h-3.808c-3.596 0-5.192 1.583-5.192 4.615v3.385z"></path>
                    </svg>
                    </a>
                </nav>
            </footer>
        </div>

        <!-- SIDEBAR -->
        <div class="drawer-side z-40">
            <label for="main-drawer" aria-label="close sidebar" class="drawer-overlay"></label>
            <div class="flex flex-col min-h-full bg-base-100/70 backdrop-blur-md border-r border-base-300/80 shadow-[inset_-1px_0_0_rgba(255,255,255,0.05)] transition-all duration-300 overflow-hidden {isCompact ? 'w-20' : 'w-64'}">
                <ul class="menu w-full grow mt-4 px-2 gap-2">
                    <li>
                        <button class="{$page.url.pathname.startsWith('/dashboard') ? 'text-primary font-bold' : 'text-base-content font-medium'}" onclick={() => goto('/dashboard')}>
                            <svg xmlns="http://www.w3.org/2000/svg" class="my-1.5 inline-block size-5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-6 0a1 1 0 001-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 001 1m-6 0h6" /></svg>
                            {#if !isCompact}<span class="ml-2 whitespace-nowrap">Dashboard</span>{/if}
                        </button>
                    </li>
                    {#if authStore.user?.role === 'admin'}
                    <li>
                        <button class="{$page.url.pathname.startsWith('/materi') ? 'text-primary font-bold' : 'text-base-content font-medium'}" onclick={() => goto('/materi')}>
                            <svg xmlns="http://www.w3.org/2000/svg" class="my-1.5 inline-block size-5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 6.253v13m0-13C10.832 5.477 9.246 5 7.5 5S4.168 5.477 3 6.253v13C4.168 18.477 5.754 18 7.5 18s3.332.477 4.5 1.253m0-13C13.168 5.477 14.754 5 16.5 5c1.747 0 3.332.477 4.5 1.253v13C19.832 18.477 18.247 18 16.5 18c-1.746 0-3.332.477-4.5 1.253" /></svg>
                            {#if !isCompact}<span class="ml-2 whitespace-nowrap">Modul Pelatihan</span>{/if}
                        </button>
                    </li>
                    <li>
                        <button class="{$page.url.pathname.startsWith('/monitoring') ? 'text-primary font-bold' : 'text-base-content font-medium'}" onclick={() => goto('/monitoring')}>
                            <svg xmlns="http://www.w3.org/2000/svg" class="my-1.5 inline-block size-5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" /><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" /></svg>
                            {#if !isCompact}<span class="ml-2 whitespace-nowrap">Monitoring Room</span>{/if}
                        </button>
                    </li>
                    <li>
                        <button class="{$page.url.pathname.startsWith('/history') ? 'text-primary font-bold' : 'text-base-content font-medium'}" onclick={() => goto('/history')}>
                            <svg xmlns="http://www.w3.org/2000/svg" class="my-1.5 inline-block size-5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" /></svg>
                            {#if !isCompact}<span class="ml-2 whitespace-nowrap">Log History Room</span>{/if}
                        </button>
                    </li>
                    <li>
                        <button class="{$page.url.pathname.startsWith('/admin-certificates') ? 'text-primary font-bold' : 'text-base-content font-medium'}" onclick={() => goto('/admin-certificates')}>
                            <svg xmlns="http://www.w3.org/2000/svg" class="my-1.5 inline-block size-5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4M7.835 4.697a3.42 3.42 0 001.946-.806 3.42 3.42 0 014.438 0 3.42 3.42 0 001.946.806 3.42 3.42 0 013.138 3.138 3.42 3.42 0 00.806 1.946 3.42 3.42 0 010 4.438 3.42 3.42 0 00-.806 1.946 3.42 3.42 0 01-3.138 3.138 3.42 3.42 0 00-1.946.806 3.42 3.42 0 01-4.438 0 3.42 3.42 0 00-1.946-.806 3.42 3.42 0 01-3.138-3.138 3.42 3.42 0 00-.806-1.946 3.42 3.42 0 010-4.438 3.42 3.42 0 00.806-1.946 3.42 3.42 0 013.138-3.138z" /></svg>
                            {#if !isCompact}<span class="ml-2 whitespace-nowrap">Data Sertifikat</span>{/if}
                        </button>
                    </li>
                    <li>
                        <button class="{$page.url.pathname.startsWith('/audit-logs') ? 'text-primary font-bold' : 'text-base-content font-medium'}" onclick={() => goto('/audit-logs')}>
                            <svg xmlns="http://www.w3.org/2000/svg" class="my-1.5 inline-block size-5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" /></svg>
                            {#if !isCompact}<span class="ml-2 whitespace-nowrap">Audit Logs</span>{/if}
                        </button>
                    </li>
                    {/if}
                    <li>
                        <button class="{$page.url.pathname.startsWith('/settings') ? 'text-primary font-bold' : 'text-base-content font-medium'}" onclick={() => goto('/settings')}>
                            <svg xmlns="http://www.w3.org/2000/svg" class="my-1.5 inline-block size-5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z" /><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" /></svg>
                            {#if !isCompact}<span class="ml-2 whitespace-nowrap">Setting</span>{/if}
                        </button>
                    </li>
                </ul>
            </div>
        </div>
    </div>

<!-- GLOBAL APP MODAL -->
<dialog id="global_app_modal" class="modal modal-bottom sm:modal-middle" onclose={hideAppModal}>
  <div class="modal-box">
    <h3 class="text-lg font-bold">{appModalStore.title}</h3>
    
    {#if appModalStore.type === 'prompt'}
        <input type="text" bind:value={appModalStore.inputValue} placeholder={appModalStore.inputPlaceholder} class="input input-bordered w-full mt-4" autofocus />
    {:else}
        <p class="py-4 whitespace-pre-line">{appModalStore.message}</p>
    {/if}

    <div class="modal-action">
      <form method="dialog">
        {#if appModalStore.type === 'alert'}
            <button class="btn btn-primary" onclick={hideAppModal}>Tutup</button>
        {:else}
            <button class="btn" onclick={hideAppModal}>Batal</button>
            <button class="btn btn-primary" onclick={handleModalOk}>Ok</button>
        {/if}
      </form>
    </div>
  </div>
  <form method="dialog" class="modal-backdrop">
    <button onclick={hideAppModal}>tutup</button>
  </form>
</dialog>
{:else}
    <!-- PUBLIC PAGES (Login, Register, Complete Profile) -->
    {@render children()}
{/if}
