<script lang="ts">
    import { onMount } from 'svelte';
    import { goto } from '$app/navigation';
    import { authStore } from '$lib/stores/auth.svelte';
    import { showAppModal, showAppConfirm } from '$lib/stores/modal.svelte';
    import { PUBLIC_API_URL } from '$env/static/public';
    import { driver } from 'driver.js';
    import 'driver.js/dist/driver.css';

    const API_URL = PUBLIC_API_URL; 

    let isCompact = $state(false);

    // State untuk Modal & Input Room
    let roomCode = $state('');
    let isJoining = $state(false);
    let errorMessage = $state('');

    // State untuk Menampung Kelas/Materi Peserta secara Real-time
    let listMateriPeserta = $state<any[]>([]);
    let certificates = $state<any[]>([]);

    // Logika Hitung Statistik Otomatis Berdasarkan Data Nyata DB
    let totalMateri = $derived(listMateriPeserta.length);
    let sudahDikerjakan = $derived(listMateriPeserta.filter(m => m.status === 'selesai').length);
    let belumDikerjakan = $derived(listMateriPeserta.filter(m => m.status !== 'selesai').length);

    async function loadData() {
        try {
            const [roomsRes, certRes] = await Promise.all([
                fetch(`${API_URL}/participant/rooms`, { headers: { 'Authorization': `Bearer ${authStore.token}` } }),
                fetch(`${API_URL}/participant/certificates`, { headers: { 'Authorization': `Bearer ${authStore.token}` } })
            ]);
            
            const roomsJson = await roomsRes.json();
            const certJson = await certRes.json();
            
            if (roomsJson.success) {
                listMateriPeserta = roomsJson.data || [];
            }
            if (certJson.success) {
                certificates = certJson.data || [];
            }
        } catch (err) {
            console.error(err);
        }
    }

    onMount(() => {
        if (!authStore.isLoggedIn) {
            goto('/login');
        } else {
            loadData();
        }
    });

    $effect(() => {
        // Dashboard Tour Logic
        if (authStore.user && authStore.user.is_profile_complete && listMateriPeserta.length >= 0) {
            const hasSeenDashboardTour = localStorage.getItem('hasSeenDashboardTour');
            if (!hasSeenDashboardTour) {
                setTimeout(() => {
                    const driverObj = driver({
                        showProgress: true,
                        nextBtnText: 'Lanjut &rarr;',
                        prevBtnText: '&larr; Kembali',
                        doneBtnText: 'Mengerti',
                        steps: [
                            {
                                element: '#tour-tambah-materi',
                                popover: { title: 'Tambah Materi', description: 'Klik tombol ini untuk memasukkan Kode Sesi pelatihan (Induksi / Refreshment) yang diberikan oleh instruktur.', side: 'bottom', align: 'center' }
                            },
                            {
                                element: '#tour-materi-list',
                                popover: { title: 'Materi Pelatihan Anda', description: 'Semua materi yang Anda ikuti akan muncul di sini. Klik Mulai untuk mengerjakannya.', side: 'top', align: 'start' }
                            },
                            {
                                element: '#tour-sertifikat-link',
                                popover: { title: 'Sertifikat Kelulusan', description: 'Setelah berhasil menyelesaikan materi dan lulus ujian, Anda dapat mengunduh sertifikat Anda dengan mengklik kotak ini.', side: 'bottom', align: 'center' }
                            }
                        ],
                        onDestroyStarted: () => {
                            driverObj.destroy();
                            localStorage.setItem('hasSeenDashboardTour', 'true');
                        }
                    });
                    driverObj.drive();
                }, 1000);
            }
        }
    });

    function handleLogout() {
        authStore.logout();
        goto('/login');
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
                
                showAppModal("Berhasil!", "Anda telah terdaftar ke pelatihan ini.");
                loadData(); 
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
        const konfirmasi = await showAppConfirm("Konfirmasi Reset", "Yakin ingin menghapus seluruh riwayat pelatihan Anda untuk keperluan testing?");
        if (!konfirmasi) return;

        try {
            const res = await fetch(`${API_URL}/participant/rooms/reset`, {
                method: 'POST',
                headers: { 'Authorization': `Bearer ${authStore.token}` }
            });
            const json = await res.json();
            if (json.success) {
                showAppModal("Sukses", json.message);
                roomCode = '';
                document.getElementById('room_modal').close();
                loadData(); 
            } else {
                showAppModal("Error", "Gagal mereset: " + json.error);
            }
        } catch (err) {
            showAppModal("Error", "Gagal terhubung ke server.");
        }
    }
</script>

    <div>
        <h1 class="text-3xl font-bold text-base-content">Selamat Datang, {authStore.user?.name || 'Peserta'}</h1>
        <p class="text-base-content/70 mt-1">Dashboard Materi Induksi dan Refreshment</p>
        
        <div class="mt-4 flex flex-wrap gap-2">
            <div class={!authStore.user?.is_profile_complete ? 'tooltip tooltip-bottom' : ''} data-tip="Lengkapi profil Anda terlebih dahulu">
                <button id="tour-tambah-materi" class="btn btn-primary" disabled={!authStore.user?.is_profile_complete} onclick={() => document.getElementById('room_modal').showModal()}>
                    <svg xmlns="http://www.w3.org/2000/svg" class="inline-block size-5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 5v2m0 4v2m0 4v2M5 5a2 2 0 00-2 2v3a2 2 0 110 4v3a2 2 0 002 2h14a2 2 0 002-2v-3a2 2 0 110-4V7a2 2 0 00-2-2H5z" /></svg>
                    Tambah Materi
                </button>
            </div>
            <button class="btn btn-error btn-outline" onclick={handleResetPelatihan}>
                <svg xmlns="http://www.w3.org/2000/svg" class="inline-block size-5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" /></svg>
                Reset Materi
            </button>
        </div>
    </div>

    <div class="stats stats-vertical lg:stats-horizontal shadow-sm border border-base-300 w-full bg-base-100 mt-4">
        <div class="stat">
            <div class="stat-title font-medium">Total Materi Diikuti</div>
            <div class="stat-value text-primary">{totalMateri}</div>
            <div class="stat-desc"></div>
        </div>
        <a id="tour-sertifikat-link" href="/sertifikat" class="stat hover:bg-base-200 transition-colors cursor-pointer border-x border-base-300 tooltip tooltip-bottom" data-tip="Lihat Sertifikat">
            <div class="stat-title font-medium">Materi Sudah Selesai</div>
            <div class="stat-value text-success">{sudahDikerjakan}</div>
        </a>
        <div class="stat">
            <div class="stat-title font-medium">Materi Belum Dikerjakan</div>
            <div class="stat-value text-warning">{belumDikerjakan}</div>
        </div>
    </div>

    <div class="mt-4" id="tour-materi-list">
        <h2 class="text-xl font-bold text-base-content mb-4">Materi Pelatihan Anda</h2>
        
        {#if listMateriPeserta.length === 0}
            <div class="flex flex-col items-center justify-center h-48 border-2 border-dashed border-base-300 rounded-box text-base-content/50 bg-base-100">
                <p class="font-medium text-center px-4">Anda belum terdaftar di materi apa pun. Klik tombol "Tambah Materi" di atas dan masukkan kode materi.</p>
            </div>
        {:else}
            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                {#each listMateriPeserta as materi}
                    <div class="card bg-base-100 shadow-md border border-base-300 hover:border-primary card-hover">
                        <div class="card-body p-6 flex flex-col justify-between">
                            <div>
                                <div class="badge {materi.Room?.type === 'induksi' ? 'badge-primary' : 'badge-secondary'} mb-2 capitalize">{materi.Room?.type || '-'}</div>
                                <h3 class="card-title text-xl font-bold text-base-content leading-snug">{materi.Room?.title || 'Materi Tanpa Judul'}</h3>
                            </div>
                            
                            <div class="flex items-center justify-between mt-6 pt-4 border-t border-base-200">
                                <span class="text-xs font-bold uppercase font-mono">
                                    Status: <span class={materi.status === 'selesai' ? 'text-success' : 'text-warning'}>{materi.status === 'selesai' ? 'Selesai' : 'Belum Selesai'}</span>
                                </span>
                                
                                {#if materi.status === 'selesai'}
                                    <div class="indicator">
                                        <div class="indicator-item badge badge-secondary badge-xs animate-bounce shadow-lg shadow-secondary/50 right-1 top-1"></div>
                                        <button onclick={() => showAppModal("Hasil Pelatihan", `Skor Anda: ${materi.total_score.toFixed(0)}\nStatus: ${materi.is_passed ? 'LULUS ✅' : 'TIDAK LULUS ❌'}`)} class="btn btn-sm btn-outline rounded-md">
                                            Lihat Nilai
                                        </button>
                                    </div>
                                {:else}
                                    <button onclick={() => goto(`/room/${materi.Room?.type}/${materi.room_id}`)} class="btn btn-sm btn-primary rounded-md">
                                        Mulai Ujian ➔
                                    </button>
                                {/if}
                            </div>
                        </div>
                    </div>
                {/each}
            </div>
        {/if}
    </div>

<dialog id="room_modal" class="modal modal-bottom sm:modal-middle">
    <div class="modal-box relative">
        <form method="dialog"><button class="btn btn-sm btn-circle btn-ghost absolute right-4 top-4">✕</button></form>
        <h3 class="font-bold text-xl mb-1">Tambahkan Materi</h3>
        <p class="text-sm text-base-content/70 mb-6"></p>

        <form onsubmit={handleJoinRoom} class="flex flex-col gap-4">
            {#if errorMessage}
                <div role="alert" class="alert alert-error alert-soft p-3 text-sm shadow-sm">
                    <span>{errorMessage}</span>
                </div>
            {/if}
            <input type="text" bind:value={roomCode} placeholder="(Kode 6 Digit)" class="input input-bordered input-lg uppercase font-mono tracking-widest text-center w-full focus:border-primary focus:ring-1 focus:ring-primary" required />
            <button type="submit" class="btn btn-primary w-full mt-2" disabled={isJoining}>
                {#if isJoining}<span class="loading loading-spinner"></span> Memverifikasi...{:else}Tambah Materi{/if}
            </button>
        </form>
    </div>
    <form method="dialog" class="modal-backdrop"><button>Tutup</button></form>
</dialog>