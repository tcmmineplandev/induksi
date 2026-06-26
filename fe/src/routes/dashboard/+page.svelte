<script lang="ts">
    import { onMount } from 'svelte';
    import { goto } from '$app/navigation';
    import { authStore } from '$lib/stores/auth.svelte';

    const API_URL = 'http://172.26.200.91:8090/api'; 

    let isCompact = $state(false);

    // State untuk Modal & Input Room
    let roomCode = $state('');
    let isJoining = $state(false);
    let errorMessage = $state('');

    // State untuk Menampung Kelas/Materi Peserta secara Real-time
    let listMateriPeserta = $state<any[]>([]);

    // Logika Hitung Statistik Otomatis Berdasarkan Data Nyata DB
    let totalMateri = $derived(listMateriPeserta.length);
    let sudahDikerjakan = $derived(listMateriPeserta.filter(m => m.status === 'selesai').length);
    let belumDikerjakan = $derived(totalMateri - sudahDikerjakan);

    onMount(() => {
        if (!authStore.isLoggedIn) {
            goto('/login');
        } else {
            loadParticipantRooms(); 
        }
    });

    function handleLogout() {
        authStore.logout();
        goto('/login');
    }

    async function loadParticipantRooms() {
        try {
            const res = await fetch(`${API_URL}/participant/rooms`, {
                headers: { 'Authorization': `Bearer ${authStore.token}` }
            });
            const json = await res.json();
            if (json.success) {
                listMateriPeserta = json.data || [];
            }
        } catch (err) {
            console.error("Gagal load materi peserta:", err);
        }
    }

    async function handleJoinRoom(e: SubmitEvent) {
        e.preventDefault();
        errorMessage = '';
        const cleanedCode = roomCode.trim().toUpperCase();

        if (cleanedCode.length < 4) {
            errorMessage = 'Kode kupon terlalu pendek.';
            return;
        }

        isJoining = true;

        try {
            const res = await fetch(`${API_URL}/sessions/join`, {
                method: 'POST',
                headers: { 
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${authStore.token}` 
                },
                body: JSON.stringify({ code: cleanedCode })
            });
            
            const json = await res.json();
            
            if (json.success) {
                const modal = document.getElementById('room_modal') as HTMLDialogElement;
                modal.close();
                roomCode = '';
                
                alert("Berhasil! Anda telah terdaftar ke pelatihan ini.");
                loadParticipantRooms(); 
            } else {
                errorMessage = json.error || 'Gagal masuk room.';
            }
        } catch (err) {
            errorMessage = 'Koneksi ke server gagal.';
        } finally {
            isJoining = false;
        }
    }

    // FUNGSI RESET TESTING
    async function handleResetPelatihan() {
        const konfirmasi = confirm("Yakin ingin menghapus seluruh riwayat pelatihan Anda untuk keperluan testing?");
        if (!konfirmasi) return;

        try {
            const res = await fetch(`${API_URL}/participant/rooms/reset`, {
                method: 'POST',
                headers: { 'Authorization': `Bearer ${authStore.token}` }
            });
            const json = await res.json();
            if (json.success) {
                alert(json.message);
                loadParticipantRooms(); 
            } else {
                alert("Gagal mereset: " + json.error);
            }
        } catch (err) {
            alert("Gagal terhubung ke server.");
        }
    }
</script>

<div class="drawer lg:drawer-open">
    <input id="main-drawer" type="checkbox" class="drawer-toggle" />
    
    <div class="drawer-content flex flex-col bg-base-200 min-h-screen">
        <div class="navbar bg-base-100 shadow-sm sticky top-0 z-30 px-2 sm:px-4">
            <div class="navbar-start flex items-center gap-1 sm:gap-2">
                <label for="main-drawer" class="btn btn-square btn-ghost lg:hidden"><svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h7" /></svg></label>
                <button onclick={() => isCompact = !isCompact} class="btn btn-square btn-ghost hidden lg:flex"><svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h7" /></svg></button>
                <a class="btn btn-ghost text-xl font-bold px-1">Pelatihan K3 Tambang</a>
            </div>
            
            <div class="navbar-end gap-2 sm:gap-3">
                <div class="dropdown dropdown-end ml-1">
                    <div tabindex="0" role="button" class="btn btn-ghost btn-circle avatar border border-base-300">
                        <div class="w-9 rounded-full"><img alt="Profile" src="https://img.daisyui.com/images/stock/photo-1534528741775-53994a69daeb.webp" /></div>
                    </div>
                    <ul tabindex="-1" class="menu menu-sm dropdown-content bg-base-100 rounded-box z-1 mt-3 w-40 p-2 shadow-2xl border border-base-200">
                        <li class="menu-title text-center text-primary font-bold">{authStore.user?.name || 'User'}</li>
                        {#if authStore.user?.role === 'admin'}
                            <li><button onclick={() => goto('/materi')} class="text-secondary font-bold">Menu Admin</button></li>
                        {/if}
                        <li><button onclick={handleLogout} class="text-error mt-2 font-bold">Keluar</button></li>
                    </ul>
                </div>
            </div>
        </div>

        <main class="p-4 sm:p-6 lg:p-8 flex flex-col gap-8 max-w-5xl w-full mx-auto">
            <div>
                <h1 class="text-3xl font-bold text-base-content">Selamat Datang, {authStore.user?.name || 'Peserta'}</h1>
                <p class="text-base-content/70 mt-1">Silakan masukkan kode room atau pilih materi aktif Anda di bawah.</p>
            </div>

            <div class="stats stats-vertical lg:stats-horizontal shadow-sm border border-base-300 w-full bg-base-100">
                <div class="stat">
                    <div class="stat-title font-medium">Total Materi Diikuti</div>
                    <div class="stat-value text-primary">{totalMateri}</div>
                    <div class="stat-desc">Terhubung ke Neon DB</div>
                </div>
                <div class="stat">
                    <div class="stat-title font-medium">Sudah Selesai</div>
                    <div class="stat-value text-success">{sudahDikerjakan}</div>
                </div>
                <div class="stat">
                    <div class="stat-title font-medium">Belum Dikerjakan</div>
                    <div class="stat-value text-warning">{belumDikerjakan}</div>
                </div>
            </div>

            <div>
                <h2 class="text-xl font-bold text-base-content mb-4">Materi Pelatihan Anda</h2>
                
                {#if listMateriPeserta.length === 0}
                    <div class="flex flex-col items-center justify-center h-48 border-2 border-dashed border-base-300 rounded-box text-base-content/50 bg-base-100">
                        <p class="font-medium text-center px-4">Anda belum terdaftar di materi apa pun. Klik menu "Masuk Room" di samping dan masukkan kode kupon.</p>
                    </div>
                {:else}
                    <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                        {#each listMateriPeserta as materi}
                            <div class="card bg-base-100 shadow-md border border-base-300 hover:border-primary transition-all">
                                <div class="card-body p-6 flex flex-col justify-between">
                                    <div>
                                        <div class="badge {materi.Room?.type === 'induksi' ? 'badge-primary' : 'badge-secondary'} mb-2 capitalize">{materi.Room?.type || '-'}</div>
                                        <h3 class="card-title text-xl font-bold text-base-content leading-snug">{materi.Room?.title || 'Materi Tanpa Judul'}</h3>
                                    </div>
                                    
                                    <div class="flex items-center justify-between mt-6 pt-4 border-t border-base-200">
                                        <span class="text-xs font-bold uppercase font-mono">
                                            Status: <span class={materi.status === 'selesai' ? 'text-success' : 'text-warning'}>{materi.status === 'selesai' ? 'Selesai' : 'Belum Selesai'}</span>
                                        </span>
                                        
                                        <button onclick={() => goto(`/room/${materi.Room?.type}/${materi.room_id}`)} class="btn btn-sm {materi.status === 'selesai' ? 'btn-outline' : 'btn-primary'} rounded-md">
                                            {materi.status === 'selesai' ? 'Lihat Nilai' : 'Mulai Ujian ➔'}
                                        </button>
                                    </div>
                                </div>
                            </div>
                        {/each}
                    </div>
                {/if}
            </div>
        </main>
    </div>

    <div class="drawer-side z-40">
        <label for="main-drawer" aria-label="close sidebar" class="drawer-overlay"></label>
        <div class="flex flex-col min-h-full bg-base-100 border-r border-base-300 transition-all duration-300 overflow-hidden {isCompact ? 'w-20' : 'w-64'}">
            <ul class="menu w-full grow mt-4 px-2 gap-2">
                <li>
                    <button class="text-primary font-bold" onclick={() => document.getElementById('room_modal').showModal()}>
                        <svg xmlns="http://www.w3.org/2000/svg" class="my-1.5 inline-block size-5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 5v2m0 4v2m0 4v2M5 5a2 2 0 00-2 2v3a2 2 0 110 4v3a2 2 0 002 2h14a2 2 0 002-2v-3a2 2 0 110-4V7a2 2 0 00-2-2H5z" /></svg>
                        {#if !isCompact}<span class="font-bold ml-2 whitespace-nowrap">Masuk Room (Kupon)</span>{/if}
                    </button>
                </li>
                <li>
                    <button class="text-error font-bold mt-2" onclick={handleResetPelatihan}>
                        <svg xmlns="http://www.w3.org/2000/svg" class="my-1.5 inline-block size-5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" /></svg>
                        {#if !isCompact}<span class="font-bold ml-2 whitespace-nowrap">Reset Testing</span>{/if}
                    </button>
                </li>
            </ul>
        </div>
    </div>
</div>

<dialog id="room_modal" class="modal modal-bottom sm:modal-middle">
    <div class="modal-box relative">
        <form method="dialog"><button class="btn btn-sm btn-circle btn-ghost absolute right-4 top-4">✕</button></form>
        <h3 class="font-bold text-xl mb-1">Masuk Sesi Pelatihan</h3>
        <p class="text-sm text-base-content/70 mb-6">Silakan ketik kode room (kupon) yang diberikan oleh Instruktur Anda.</p>

        <form onsubmit={handleJoinRoom} class="flex flex-col gap-4">
            {#if errorMessage}
                <div role="alert" class="alert alert-error alert-soft p-3 text-sm shadow-sm">
                    <span>{errorMessage}</span>
                </div>
            {/if}
            <input type="text" bind:value={roomCode} placeholder="Contoh: TCM2026" class="input input-bordered input-lg uppercase font-mono tracking-widest text-center w-full focus:border-primary focus:ring-1 focus:ring-primary" required />
            <button type="submit" class="btn btn-primary w-full mt-2" disabled={isJoining}>
                {#if isJoining}<span class="loading loading-spinner"></span> Memverifikasi...{:else}Masuk Room{/if}
            </button>
        </form>
    </div>
    <form method="dialog" class="modal-backdrop"><button>Tutup</button></form>
</dialog>