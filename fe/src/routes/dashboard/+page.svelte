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
                (document.getElementById('room_modal') as HTMLDialogElement)?.close();
                loadData(); 
            } else {
                showAppModal("Error", "Gagal mereset: " + json.error);
            }
        } catch (err) {
            showAppModal("Error", "Gagal terhubung ke server.");
        }
    }
</script>
 
    <div class="flex flex-col md:flex-row md:justify-between md:items-center gap-4">
        <div>
            <h1 class="text-3xl font-extrabold text-base-content tracking-tight">Selamat Datang, {authStore.user?.name || 'Peserta'}</h1>
            <p class="text-base-content/70 mt-1 max-w-lg">Pantau progres pembelajaran, ujian, dan sertifikat pelatihan K3L Anda.</p>
        </div>
        
        <div class="flex items-center gap-2">
            <div class={!authStore.user?.is_profile_complete ? 'tooltip tooltip-bottom' : ''} data-tip="Lengkapi profil Anda terlebih dahulu">
                <button id="tour-tambah-materi" class="btn btn-primary font-bold tracking-wide rounded-lg" disabled={!authStore.user?.is_profile_complete} onclick={() => (document.getElementById('room_modal') as HTMLDialogElement)?.showModal()}>
                    <svg xmlns="http://www.w3.org/2000/svg" class="inline-block size-5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v3m0 0v3m0-3h3m-3 0H9m12 0a9 9 0 11-18 0 9 9 0 0118 0z" /></svg>
                    Tambah Materi
                </button>
            </div>
            <button class="btn btn-error btn-outline font-bold tracking-wide rounded-lg" onclick={handleResetPelatihan}>
                <svg xmlns="http://www.w3.org/2000/svg" class="inline-block size-5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" /></svg>
                Reset Materi
            </button>
        </div>
    </div>

    <!-- Bento Grid Section for Stats -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4 mt-6">
        <!-- Card 1 -->
        <div class="card bg-base-100 border border-base-300/80 rounded-xl p-6 transition-all duration-300 hover:border-primary/50 relative overflow-hidden">
            <span class="text-xs font-mono uppercase tracking-wider text-base-content/50">Statistik Pelatihan</span>
            <h3 class="text-lg font-bold text-base-content mt-2">Total Materi Diikuti</h3>
            <div class="text-4xl font-extrabold text-primary mt-4 font-mono">{totalMateri}</div>
        </div>
        
        <!-- Card 2 (Interactive Link to Certificates) -->
        <a id="tour-sertifikat-link" href="/sertifikat" class="card bg-base-100 border border-base-300/80 rounded-xl p-6 transition-all duration-300 hover:border-success/50 hover:bg-base-200/20 tooltip tooltip-bottom text-left block" data-tip="Lihat Sertifikat">
            <span class="text-xs font-mono uppercase tracking-wider text-base-content/50">Prestasi Kelulusan</span>
            <h3 class="text-lg font-bold text-base-content mt-2">Materi Sudah Selesai</h3>
            <div class="text-4xl font-extrabold text-success mt-4 font-mono">{sudahDikerjakan}</div>
        </a>
        
        <!-- Card 3 -->
        <div class="card bg-base-100 border border-base-300/80 rounded-xl p-6 transition-all duration-300 hover:border-warning/50 relative overflow-hidden">
            <span class="text-xs font-mono uppercase tracking-wider text-base-content/50">Tugas Tertunda</span>
            <h3 class="text-lg font-bold text-base-content mt-2">Materi Belum Dikerjakan</h3>
            <div class="text-4xl font-extrabold text-warning mt-4 font-mono">{belumDikerjakan}</div>
        </div>
    </div>

    <!-- Materi Pelatihan Section -->
    <div class="mt-8" id="tour-materi-list">
        <div class="border-b border-base-300/80 pb-3 mb-6">
            <h2 class="text-xl font-bold text-base-content">Materi Pelatihan Anda</h2>
        </div>
        
        {#if listMateriPeserta.length === 0}
            <div class="flex flex-col items-center justify-center h-48 border-2 border-dashed border-base-300/80 rounded-xl text-base-content/50 bg-base-100">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-12 w-12 mb-3 text-base-content/30" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 6.253v13m0-13C10.832 5.477 9.246 5 7.5 5S4.168 5.477 3 6.253v13C4.168 18.477 5.754 18 7.5 18s3.332.477 4.5 1.253m0-13C13.168 5.477 14.754 5 16.5 5c1.747 0 3.332.477 4.5 1.253v13C19.832 18.477 18.247 18 16.5 18c-1.746 0-3.332.477-4.5 1.253" /></svg>
                <p class="font-medium text-center px-4 max-w-sm">Anda belum terdaftar di materi apa pun. Silakan klik tombol "Tambah Materi" dan masukkan kode room.</p>
            </div>
        {:else}
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                {#each listMateriPeserta as materi}
                    <div class="card bg-base-100 border border-base-300/80 rounded-xl p-6 flex flex-col justify-between transition-all duration-300 hover:border-primary/80 hover:-translate-y-0.5 shadow-none">
                        <div>
                            <span class="badge badge-sm font-mono tracking-wider font-bold rounded uppercase {materi.Room?.type === 'induksi' ? 'badge-primary' : 'badge-secondary'}">{materi.Room?.type || '-'}</span>
                            <h3 class="text-xl font-bold text-base-content leading-snug mt-3">{materi.Room?.title || 'Materi Tanpa Judul'}</h3>
                        </div>
                        
                        <div class="flex items-center justify-between mt-6 pt-4 border-t border-base-200">
                            <span class="text-xs font-mono font-bold uppercase tracking-wider text-base-content/60">
                                Status: <span class={materi.status === 'selesai' ? 'text-success' : 'text-warning'}>{materi.status === 'selesai' ? 'Selesai' : 'Belum Selesai'}</span>
                            </span>
                            
                            {#if materi.status === 'selesai'}
                                <div class="indicator">
                                    <div class="indicator-item badge badge-secondary badge-xs animate-bounce shadow-lg shadow-secondary/50 right-1 top-1"></div>
                                    <button onclick={() => showAppModal("Hasil Pelatihan", `Skor Anda: ${materi.total_score.toFixed(0)}\nStatus: ${materi.is_passed ? 'LULUS ✅' : 'TIDAK LULUS ❌'}`)} class="btn btn-sm btn-outline font-bold tracking-wide rounded-md">
                                        Lihat Nilai
                                    </button>
                                </div>
                            {:else}
                                <button onclick={() => goto(`/room/${materi.Room?.type}/${materi.room_id}`)} class="btn btn-sm btn-primary font-bold tracking-wide rounded-md">
                                    Mulai Ujian ➔
                                </button>
                            {/if}
                        </div>
                    </div>
                {/each}
            </div>
        {/if}
    </div>

<dialog id="room_modal" class="modal modal-bottom sm:modal-middle">
    <div class="modal-box relative border border-base-300 rounded-xl shadow-2xl">
        <form method="dialog"><button class="btn btn-sm btn-circle btn-ghost absolute right-4 top-4">✕</button></form>
        <h3 class="font-bold text-xl mb-1 text-base-content">Tambahkan Materi</h3>
        <p class="text-sm text-base-content/70 mb-6">Masukkan 6 digit kode sesi untuk terdaftar ke ujian K3L.</p>

        <form onsubmit={handleJoinRoom} class="flex flex-col gap-4">
            {#if errorMessage}
                <div role="alert" class="alert alert-error alert-soft p-3 text-sm rounded-md font-medium">
                    <span>{errorMessage}</span>
                </div>
            {/if}
            <input type="text" bind:value={roomCode} placeholder="(Kode 6 Digit)" class="input input-bordered input-lg uppercase font-mono tracking-widest text-center w-full focus:border-primary focus:ring-1 focus:ring-primary rounded-lg" required />
            <button type="submit" class="btn btn-primary w-full mt-2 font-bold tracking-wide rounded-lg" disabled={isJoining}>
                {#if isJoining}<span class="loading loading-spinner"></span> Memverifikasi...{:else}Tambah Materi{/if}
            </button>
        </form>
    </div>
    <form method="dialog" class="modal-backdrop"><button>Tutup</button></form>
</dialog>