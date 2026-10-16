<script lang="ts">
	import '../app.css';
	import { page } from '$app/stores';
	import { goto, onNavigate } from '$app/navigation';
	import { authStore } from '$lib/stores/auth.svelte';
    import QrCode from '$lib/components/QrCode.svelte';
    import { appModalStore, hideAppModal, handleModalOk } from '$lib/stores/modal.svelte';
    import { copyToClipboard } from '$lib/clipboard';
    import { themeStore, initTheme, toggleTheme } from '$lib/stores/theme.svelte';
    import { installTourGuard, dismissActiveTour } from '$lib/tour';
    import { onMount } from 'svelte';
    import { driver } from 'driver.js';
    import 'driver.js/dist/driver.css';
    import Lenis from 'lenis';
    import { 
        Menu, Bell, Sun, Moon, Info, LayoutDashboard,
        BookOpen,         Activity, History, Award, FileText, Settings, Copy,
        X, Globe, MessageCircle, Check, Presentation
    } from 'lucide-svelte';

	let { children } = $props();
    let isCompact = $state(true);
    let modalCopied = $state(false);
    let isLoggingOut = $state(false);
    let appModalEl = $state<HTMLDialogElement | null>(null);

    // Transisi halaman yang halus (View Transitions API)
    // DILEWATI untuk navigasi lintas layout publik <-> privat (login/logout/SSO callback),
    // karena DOM berubah total saat transisi sehingga navigasi hang dan layar "stuck".
    onNavigate((navigation) => {
        // Tur yang masih terbuka akan ikut terbawa ke halaman berikutnya dan
        // mengunci pointer-events di sana (elemen target-nya sudah tidak ada).
        dismissActiveTour();

        if (!document.startViewTransition || navigation.willUnload) return;

        const to = navigation.to?.url.pathname ?? '';
        const from = navigation.from?.url.pathname ?? '';
        const authPages = ['/login', '/register', '/auth/callback'];
        if (authPages.includes(to) || authPages.includes(from)) return;

        // Tab tidak terlihat -> browser pasti skip transisinya, jadi jangan mulai sama sekali.
        if (document.visibilityState === 'hidden') return;

        return new Promise((resolve) => {
            const transition = document.startViewTransition(async () => {
                resolve();
                // Selama callback ini belum selesai, overlay ::view-transition menutupi
                // halaman dan memblokir semua klik. Kalau navigation.complete tidak
                // pernah settle (navigasi dibatalkan/di-redirect di onMount), halaman
                // terlihat sudah jadi tapi mati total sampai ditekan F5. Batasi waktunya.
                await Promise.race([
                    navigation.complete.catch(() => {}),
                    new Promise((done) => setTimeout(done, 1500))
                ]);
            });

            // Transisi bisa di-skip (tab jadi hidden, navigasi baru menimpa yang lama).
            // Promise ready/finished/updateCallbackDone akan reject; tanpa catch ini
            // muncul "Uncaught (in promise) DOMException: Skipped ViewTransition".
            transition.ready.catch(() => {});
            transition.finished.catch(() => {});
            // Kalau callback-nya tidak pernah jalan, resolve() manual supaya navigasi
            // tidak menggantung selamanya. resolve() kedua kali tidak berefek.
            transition.updateCallbackDone.catch(() => resolve());
        });
    });

    function copyModalText() {
        if (!appModalStore.copyText) return;
        copyToClipboard(appModalStore.copyText);
        modalCopied = true;
        setTimeout(() => { modalCopied = false; }, 2000);
    }

    $effect(() => {
        const dialog = appModalEl;
        if (!dialog) return;
        if (appModalStore.isOpen) {
            if (!dialog.open) dialog.showModal();
        } else if (dialog.open) {
            dialog.close();
        }
    });

    onMount(() => {
        initTheme();
        return installTourGuard();
    });

    $effect(() => {
        // HANYA JALANKAN LENIS DI LANDING PAGE
        if ($page.url.pathname !== '/') {
            return;
        }

        const lenis = new Lenis({
            lerp: 0.08, // Lower lerp for smoother scroll
            wheelMultiplier: 1.0,
            smoothWheel: true
        });

        function raf(time: number) {
            lenis.raf(time);
            requestAnimationFrame(raf);
        }

        const frame = requestAnimationFrame(raf);

        return () => {
            lenis.destroy();
            cancelAnimationFrame(frame);
        };
    });

    let isTourInitialized = false;

    $effect(() => {
        // Onboarding Tour Logic for New Users
        if (authStore.user && !authStore.user.is_profile_complete && !isTourInitialized) {
            const hasSeenTour = localStorage.getItem('hasSeenOnboarding');
            if (!hasSeenTour) {
                isTourInitialized = true;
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
        isLoggingOut = true;
        setTimeout(() => {
            authStore.logout();
            goto('/login');
        }, 800);
    }
</script>

{#if !['/login', '/register'].includes($page.url.pathname) && authStore.isLoggedIn}
    <!-- PRIVATE DASHBOARD LAYOUT -->
    {#if isLoggingOut}
        <div class="fixed inset-0 z-[100] bg-base-100/80 backdrop-blur-sm flex flex-col items-center justify-center gap-4">
            <span class="loading loading-spinner loading-lg text-primary"></span>
            <p class="font-bold text-base-content">Keluar...</p>
        </div>
    {/if}
    <div class="drawer lg:drawer-open">
        <input id="main-drawer" type="checkbox" class="drawer-toggle" />
        
        <div class="drawer-content flex flex-col bg-base-200 min-h-screen">
            <!-- NAVBAR -->
            <div class="navbar bg-base-100 shadow-sm sticky top-0 z-30 px-2 sm:px-4">
                <div class="navbar-start flex items-center gap-1 sm:gap-2">
                    <label for="main-drawer" class="btn btn-square btn-ghost lg:hidden"><Menu class="h-6 w-6" /></label>
                    <button onclick={toggleSidebar} class="btn btn-square btn-ghost hidden lg:flex"><Menu class="h-6 w-6" /></button>
                    <a class="btn btn-ghost text-xl font-bold px-1 hidden sm:flex">SADAR</a>
                    
                    <!-- MEGAMENU -->
                    <button class="btn sm:hidden ml-2" popovertarget="my-megamenu-1">Menu</button>

                    <div class="megamenu max-sm:megamenu-vertical p-2 border border-base-300 rounded-box" id="my-megamenu-1" popover>
                        <span class="megamenu-active"></span>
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
                            <Bell class="h-6 w-6 {authStore.user && !authStore.user.is_profile_complete ? 'animate-pulse text-secondary' : ''}" />
                        </div>
                    </button>
                </div>

                    <!-- THEME TOGGLE -->
                    <div class="tooltip tooltip-bottom" data-tip="Ganti Tema">
                        <label id="tour-theme-toggle" class="swap swap-rotate btn btn-ghost btn-circle">
                            <input type="checkbox" onchange={toggleTheme} checked={themeStore.isDarkMode} />

                            <!-- sun icon -->
                            <Sun class="swap-on h-6 w-6 fill-current" />

                            <!-- moon icon -->
                            <Moon class="swap-off h-6 w-6 fill-current" />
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
                    <Info class="shrink-0 w-6 h-6 text-info" />
                    <div class="text-left">
                        <h3 class="font-bold">Selamat berhasil daftar!</h3>
                        <div class="text-xs mt-1">Lengkapi profil untuk bisa memulai materi pelatihan.</div>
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
                    <p>Copyright © {new Date().getFullYear()} - SADAR</p>
                </aside>
                <nav class="grid-flow-col gap-4 md:place-self-center md:justify-self-end">
                    <a>
                    <X class="fill-current w-6 h-6" />
                    </a>
                    <a>
                    <Globe class="fill-current w-6 h-6" />
                    </a>
                    <a>
                    <MessageCircle class="fill-current w-6 h-6" />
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
                            <LayoutDashboard class="my-1.5 inline-block size-5 shrink-0" />
                            {#if !isCompact}<span class="ml-2 whitespace-nowrap">Dashboard</span>{/if}
                        </button>
                    </li>
                    {#if authStore.user?.role === 'admin'}
                    <li>
                        <button class="{$page.url.pathname.startsWith('/materi') ? 'text-primary font-bold' : 'text-base-content font-medium'}" onclick={() => goto('/materi')}>
                            <BookOpen class="my-1.5 inline-block size-5 shrink-0" />
                            {#if !isCompact}<span class="ml-2 whitespace-nowrap">Modul Pelatihan</span>{/if}
                        </button>
                    </li>
                    <li>
                        <button class="{$page.url.pathname.startsWith('/presentasi') ? 'text-primary font-bold' : 'text-base-content font-medium'}" onclick={() => goto('/presentasi')}>
                            <Presentation class="my-1.5 inline-block size-5 shrink-0" />
                            {#if !isCompact}<span class="ml-2 whitespace-nowrap">Presentasi</span>{/if}
                        </button>
                    </li>
                    <li>
                        <button class="{$page.url.pathname.startsWith('/monitoring') ? 'text-primary font-bold' : 'text-base-content font-medium'}" onclick={() => goto('/monitoring')}>
                            <Activity class="my-1.5 inline-block size-5 shrink-0" />
                            {#if !isCompact}<span class="ml-2 whitespace-nowrap">Monitoring Room</span>{/if}
                        </button>
                    </li>
                    <li>
                        <button class="{$page.url.pathname.startsWith('/history') ? 'text-primary font-bold' : 'text-base-content font-medium'}" onclick={() => goto('/history')}>
                            <History class="my-1.5 inline-block size-5 shrink-0" />
                            {#if !isCompact}<span class="ml-2 whitespace-nowrap">Log History Room</span>{/if}
                        </button>
                    </li>
                    <li>
                        <button class="{$page.url.pathname.startsWith('/admin-certificates') ? 'text-primary font-bold' : 'text-base-content font-medium'}" onclick={() => goto('/admin-certificates')}>
                            <Award class="my-1.5 inline-block size-5 shrink-0" />
                            {#if !isCompact}<span class="ml-2 whitespace-nowrap">Data Sertifikat</span>{/if}
                        </button>
                    </li>
                    <li>
                        <button class="{$page.url.pathname.startsWith('/audit-logs') ? 'text-primary font-bold' : 'text-base-content font-medium'}" onclick={() => goto('/audit-logs')}>
                            <FileText class="my-1.5 inline-block size-5 shrink-0" />
                            {#if !isCompact}<span class="ml-2 whitespace-nowrap">Audit Logs</span>{/if}
                        </button>
                    </li>
                    {/if}
                    <li>
                        <button class="{$page.url.pathname.startsWith('/settings') ? 'text-primary font-bold' : 'text-base-content font-medium'}" onclick={() => goto('/settings')}>
                            <Settings class="my-1.5 inline-block size-5 shrink-0" />
                            {#if !isCompact}<span class="ml-2 whitespace-nowrap">Setting</span>{/if}
                        </button>
                    </li>
                </ul>
            </div>
        </div>
    </div>
{:else}
    <!-- PUBLIC PAGES (Login, Register, Complete Profile) -->
    {@render children()}
{/if}

<!-- GLOBAL APP MODAL — selalu dirender, termasuk di halaman publik (/login, /register,
     /qr, /sertifikat/verify). Sebelumnya dialog ini hanya ada di dalam cabang layout
     privat, jadi showAppModal() dari halaman publik tidak pernah muncul dan Promise-nya
     tidak pernah resolve — tombol "Daftar" nyangkut selamanya di "Memproses...". -->
<dialog bind:this={appModalEl} id="global_app_modal" class="modal modal-bottom sm:modal-middle" onclose={hideAppModal}>
  <div class="modal-box">
    <h3 class="text-lg font-bold">{appModalStore.title}</h3>
    
    {#if appModalStore.type === 'prompt'}
        <!-- Input ini di luar <form method="dialog"> milik tombol Ok, jadi Enter tidak
             mengirim apa pun secara bawaan. Tanpa penanganan di bawah, mengetik judul
             lalu menekan Enter terasa "tidak terjadi apa-apa", dan kalau dialog lalu
             ditutup, Promise-nya selesai dengan null sehingga aksi pemanggil (mis.
             unggah PDF) batal diam-diam. -->
        <input
            type="text"
            bind:value={appModalStore.inputValue}
            placeholder={appModalStore.inputPlaceholder}
            class="input input-bordered w-full mt-4"
            onkeydown={(e) => {
                if (e.key === 'Enter') {
                    e.preventDefault();
                    handleModalOk();
                }
            }}
            autofocus
        />
    {:else}
        <div class="py-4">
            <p class="whitespace-pre-line">{appModalStore.message}</p>
            {#if appModalStore.copyText}
                <div class="mt-4 flex items-center gap-2 bg-base-200 p-3 rounded-lg border border-base-300">
                    <code class="flex-1 font-mono text-sm font-bold text-primary">{appModalStore.copyText}</code>
                    <button class="btn btn-sm btn-ghost btn-square" title="Salin" onclick={copyModalText}>
                        {#if modalCopied}
                            <Check class="h-5 w-5 text-success" />
                        {:else}
                            <Copy class="h-5 w-5" />
                        {/if}
                    </button>
                </div>
                {#if modalCopied}
                    <span class="text-xs text-success font-bold mt-2 inline-block">Berhasil disalin!</span>
                {/if}
                <div class="mt-4 flex flex-col items-center gap-2">
                    <p class="text-xs uppercase font-bold text-base-content/50 tracking-widest">Scan QR Code</p>
                    <QrCode value={appModalStore.copyText} />
                </div>
            {/if}
        </div>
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
