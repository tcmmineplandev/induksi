<script lang="ts">
    import { onMount, onDestroy } from 'svelte';
    import { goto } from '$app/navigation';
    import { authStore } from '$lib/stores/auth.svelte';
    import { showAppModal, showAppConfirm } from '$lib/stores/modal.svelte';
    import { PUBLIC_API_URL } from '$env/static/public';
    import { driver } from 'driver.js';
    import 'driver.js/dist/driver.css';
    import { PlusCircle, Trash2, BookOpen, ScanLine, Keyboard, Camera } from 'lucide-svelte';
    import { Html5Qrcode } from 'html5-qrcode';
    import { roomTypeBadge, roomTypeLabel } from '$lib/roomTypes';
    import { sesiHabis } from '$lib/session';

    const API_URL = PUBLIC_API_URL; 

    let isCompact = $state(false);

    // State untuk Modal & Input Room
    let roomCode = $state('');
    let isJoining = $state(false);
    let errorMessage = $state('');
    let joinMode = $state<'manual' | 'scan'>('manual');
    let isScanning = $state(false);
    let scanError = $state('');
    let scanner: Html5Qrcode | null = null;

    function stopScanner() {
        if (scanner) {
            try {
                scanner.stop().then(() => scanner!.clear()).catch(() => {});
            } catch (err) {
                console.error(err);
            }
            scanner = null;
        }
        isScanning = false;
    }

    async function startScan() {
        stopScanner();
        scanError = '';
        let scannerEl = document.getElementById('room_barcode_scanner');
        if (!scannerEl) {
            await new Promise((r) => requestAnimationFrame(() => r(null)));
            scannerEl = document.getElementById('room_barcode_scanner');
        }
        if (!scannerEl) return;
        try {
            scanner = new Html5Qrcode('room_barcode_scanner');
            await scanner.start(
                { facingMode: 'environment' },
                { fps: 10, qrbox: { width: 260, height: 260 } },
                (decodedText) => {
                    handleScannedCode(decodedText);
                },
                () => {}
            );
            isScanning = true;
        } catch (err) {
            scanError = 'Kamera tidak tersedia atau izin kamera ditolak. Gunakan input manual.';
            console.error('Gagal memulai kamera:', err);
        }
    }

    function handleScannedCode(decoded: string) {
        roomCode = decoded.trim().toUpperCase();
        stopScanner();
        handleJoinRoom();
    }

    // State untuk Menampung Kelas/Materi Peserta secara Real-time
    let listMateriPeserta = $state<any[]>([]);
    let certificates = $state<any[]>([]);

    // Logika Hitung Statistik Otomatis Berdasarkan Data Nyata DB
    let totalMateri = $derived(listMateriPeserta.length);
    let sudahDikerjakan = $derived(listMateriPeserta.filter(m => m.status === 'selesai' && m.is_passed).length);
    let belumDikerjakan = $derived(listMateriPeserta.filter(m => m.status !== 'selesai').length);

    let isTourInitialized = false;

    async function loadData() {
        try {
            const [roomsRes, certRes] = await Promise.all([
                fetch(`${API_URL}/participant/rooms`, { headers: { 'Authorization': `Bearer ${authStore.token}` } }),
                fetch(`${API_URL}/participant/certificates`, { headers: { 'Authorization': `Bearer ${authStore.token}` } })
            ]);
            
            if (sesiHabis(roomsRes.status)) return;
            if (sesiHabis(certRes.status)) return;

            const roomsJson = await roomsRes.json();
            const certJson = await certRes.json();
            
            if (roomsJson.success) {
                const allData: any[] = roomsJson.data || [];
                listMateriPeserta = allData.filter(m => !m.is_hidden);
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

    onDestroy(() => {
        stopScanner();
    });

    $effect(() => {
        // Dashboard Tour Logic
        if (!isTourInitialized && authStore.user && authStore.user.is_profile_complete && listMateriPeserta.length >= 0) {
            const hasSeenDashboardTour = localStorage.getItem('hasSeenDashboardTour');
            if (!hasSeenDashboardTour) {
                isTourInitialized = true;
                setTimeout(() => {
                    const driverObj = driver({
                        showProgress: true,
                        nextBtnText: 'Lanjut &rarr;',
                        prevBtnText: '&larr; Kembali',
                        doneBtnText: 'Mengerti',
                        steps: [
                            {
                                element: '#tour-tambah-materi',
                                popover: { title: 'Tambah Materi', description: 'Klik tombol ini untuk memasukkan Kode Sesi pelatihan (Pre-Test / Post-Test / Induksi Karyawan / Training DDT) yang diberikan oleh instruktur.', side: 'bottom', align: 'center' }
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

    async function handleJoinRoom() {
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
            
            if (sesiHabis(res.status)) return;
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

    // FUNGSI MENGULANG UJIAN (RETAKE)
    async function handleRetake(roomId: string, type: string) {
        const konfirmasi = await showAppConfirm("Ulangi Ujian", "Apakah Anda yakin ingin mengulang ujian ini? Skor dan jawaban sebelumnya akan dihapus.");
        if (!konfirmasi) return;

        try {
            const res = await fetch(`${API_URL}/participant/room/${roomId}/retake`, {
                method: 'POST',
                headers: { 'Authorization': `Bearer ${authStore.token}` }
            });
            if (sesiHabis(res.status)) return;
            const json = await res.json();
            if (json.success) {
                goto(`/room/${type}/${roomId}`);
            } else {
                showAppModal("Gagal", json.error || "Gagal mengulang ujian");
            }
        } catch (err) {
            showAppModal("Gagal", "Koneksi ke server bermasalah");
        }
    }

    // FUNGSI HAPUS MATERI (HIDE)
    async function handleResetPelatihan() {
        const konfirmasi = await showAppConfirm("Konfirmasi Hapus", "Yakin ingin menghapus/menyembunyikan materi yang sudah selesai (LULUS) dari dashboard Anda? (Data dan Sertifikat tetap aman)");
        if (!konfirmasi) return;

        try {
            const res = await fetch(`${API_URL}/participant/rooms/reset`, {
                method: 'POST',
                headers: { 'Authorization': `Bearer ${authStore.token}` }
            });
            if (sesiHabis(res.status)) return;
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
                    <PlusCircle class="inline-block size-5 shrink-0" />
                    Tambah Materi
                </button>
            </div>
            <button class="btn btn-error btn-outline font-bold tracking-wide rounded-lg" onclick={handleResetPelatihan}>
                <Trash2 class="inline-block size-5 shrink-0" />
                Hapus Materi Selesai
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
                <BookOpen class="h-12 w-12 mb-3 text-base-content/30" />
                <p class="font-medium text-center px-4 max-w-sm">Anda belum terdaftar di materi apa pun. Silakan klik tombol "Tambah Materi" dan masukkan kode room.</p>
            </div>
        {:else}
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                {#each listMateriPeserta as materi}
                    <div class="card bg-base-100 border border-base-300/80 rounded-xl p-6 flex flex-col justify-between transition-all duration-300 hover:border-primary/80 hover:-translate-y-0.5 shadow-none">
                        <div>
                            <span class="badge badge-sm tracking-wide font-bold rounded {roomTypeBadge(materi.Room?.type)}">{roomTypeLabel(materi.Room?.type)}</span>
                            <h3 class="text-xl font-bold text-base-content leading-snug mt-3">{materi.Room?.title || 'Materi Tanpa Judul'}</h3>
                        </div>
                        
                        <div class="flex items-center justify-between mt-6 pt-4 border-t border-base-200">
                            <span class="text-xs font-mono font-bold uppercase tracking-wider text-base-content/60">
                                Status: <span class={materi.status === 'selesai' ? 'text-success' : 'text-warning'}>{materi.status === 'selesai' ? 'Selesai' : 'Belum Selesai'}</span>
                            </span>
                            
                            {#if materi.status === 'selesai'}
                                <div class="flex items-center gap-2">
                                    {#if !materi.is_passed && materi.Room?.type !== 'pre-test'}
                                        <button onclick={() => handleRetake(materi.room_id, materi.Room?.type)} class="btn btn-sm btn-error text-white font-bold tracking-wide rounded-md">
                                            Ulangi Ujian ➔
                                        </button>
                                    {/if}
                                    <div class="indicator">
                                        <div class="indicator-item badge badge-secondary badge-xs animate-bounce shadow-lg shadow-secondary/50 right-1 top-1"></div>
                                        <button onclick={() => showAppModal("Hasil Pelatihan", `Skor Anda: ${materi.total_score.toFixed(0)}\nStatus: ${materi.is_passed ? 'LULUS ✅' : 'TIDAK LULUS ❌'}`)} class="btn btn-sm btn-outline font-bold tracking-wide rounded-md">
                                            Lihat Nilai
                                        </button>
                                    </div>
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

<dialog id="room_modal" class="modal modal-bottom sm:modal-middle" onclose={() => stopScanner()}>
    <div class="modal-box relative border border-base-300 rounded-xl shadow-2xl">
        <form method="dialog"><button class="btn btn-sm btn-circle btn-ghost absolute right-4 top-4" onclick={() => stopScanner()}>✕</button></form>
        <h3 class="font-bold text-xl mb-1 text-base-content">Tambahkan Materi</h3>
        <p class="text-sm text-base-content/70 mb-6">Scan QR code atau masukkan kode sesi untuk terdaftar ke ujian K3L.</p>

        <div class="tabs tabs-boxed bg-base-200/60 p-1 mb-5 gap-1">
            <button class="tab tab-sm flex-1 gap-1 {joinMode === 'scan' ? 'tab-active' : ''}" onclick={() => { joinMode = 'scan'; startScan(); }}>
                <ScanLine class="size-4" /> Scan QR Code
            </button>
            <button class="tab tab-sm flex-1 gap-1 {joinMode === 'manual' ? 'tab-active' : ''}" onclick={() => { joinMode = 'manual'; stopScanner(); scanError = ''; }}>
                <Keyboard class="size-4" /> Input Manual
            </button>
        </div>

        {#if joinMode === 'scan'}
            <div class="flex flex-col items-center gap-3">
                {#if scanError}
                    <div role="alert" class="alert alert-error alert-soft p-3 text-sm rounded-md font-medium w-full">
                        <span>{scanError}</span>
                    </div>
                {:else if isScanning}
                    <div id="room_barcode_scanner" class="w-full overflow-hidden rounded-lg border border-base-300 bg-base-200"></div>
                    <button class="btn btn-ghost btn-sm" onclick={() => stopScanner()}><Camera class="size-4" /> Matikan Kamera</button>
                {:else}
                    <div class="flex flex-col items-center justify-center gap-2 w-full py-8 bg-base-200/50 rounded-lg border-2 border-dashed border-base-300">
                        <Camera class="size-10 text-base-content/40" />
                        <p class="text-sm text-base-content/60">Arahkan kamera ke QR code kode sesi.</p>
                        <button class="btn btn-primary btn-sm mt-2" onclick={startScan}><ScanLine class="size-4" /> Mulai Scan</button>
                    </div>
                {/if}
            </div>
        {:else}
            <form onsubmit={(e) => { e.preventDefault(); handleJoinRoom(); }} class="flex flex-col gap-4">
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
        {/if}
    </div>
    <form method="dialog" class="modal-backdrop"><button onclick={() => stopScanner()}>Tutup</button></form>
</dialog>