<script lang="ts">
    import { onMount } from 'svelte';
    import { goto } from '$app/navigation';
    import { authStore } from '$lib/stores/auth.svelte';
    import { showAppModal, showAppConfirm, showAppPrompt } from '$lib/stores/modal.svelte';
    import { PUBLIC_API_URL } from '$env/static/public';
    import { driver } from 'driver.js';
    import 'driver.js/dist/driver.css';
    import { Trash2, Plus } from 'lucide-svelte';

    const API_URL = PUBLIC_API_URL + '/admin';

    let daftarMateri = $state<any[]>([]);
    let selectedRooms = $state<number[]>([]);
    let filterMode = $state<string>('semua');
    let filteredMateri = $derived(
        filterMode === 'semua' ? daftarMateri : daftarMateri.filter(m => m.type.toLowerCase() === filterMode)
    );
    
    // --- STATE UNTUK MENU NAVIGATION ---
    let fabOpen = $state(false);

    onMount(() => {
        if (!authStore.isLoggedIn) {
            goto('/login');
        } else if (authStore.user?.role !== 'admin') {
            goto('/dashboard');
        } else {
            fetchMateri(); 
        }
    });
    let isTourInitialized = false;

    $effect(() => {
        if (authStore.user?.role === 'admin' && !isTourInitialized) {
            const hasSeenMateriEmptyTour = localStorage.getItem('hasSeenAdminMateriEmptyTour');
            const hasSeenMateriPopulatedTour = localStorage.getItem('hasSeenAdminMateriPopulatedTour');

            if (daftarMateri.length === 0 && !hasSeenMateriEmptyTour) {
                isTourInitialized = true;
                setTimeout(() => {
                    const driverObj = driver({
                        showProgress: true,
                        nextBtnText: 'Mengerti',
                        prevBtnText: '&larr; Kembali',
                        doneBtnText: 'Selesai',
                        steps: [
                            {
                                element: '#tour-fab-buat',
                                popover: { title: 'Langkah 1: Buat Modul Baru', description: 'Daftar modul Anda saat ini masih kosong. Silakan klik tombol (+) ini untuk membuat modul Pre-Test, Post-Test, atau Refreshment baru terlebih dahulu.', side: 'top', align: 'center' }
                            }
                        ],
                        onDestroyStarted: () => {
                            driverObj.destroy();
                            localStorage.setItem('hasSeenAdminMateriEmptyTour', 'true');
                        }
                    });
                    driverObj.drive();
                }, 1000);
            } else if (daftarMateri.length > 0 && !hasSeenMateriPopulatedTour) {
                isTourInitialized = true;
                setTimeout(() => {
                    const driverObj = driver({
                        showProgress: true,
                        nextBtnText: 'Lanjut &rarr;',
                        prevBtnText: '&larr; Kembali',
                        doneBtnText: 'Selesai',
                        steps: [
                            {
                                element: '#tour-pilih-modul',
                                popover: { title: 'Langkah 2: Pilih Modul', description: 'Hebat! Anda sudah membuat modul. Sekarang centang modul yang ada di kotak ini.', side: 'bottom', align: 'start' }
                            },
                            {
                                element: '#tour-fab-buat',
                                popover: { title: 'Buat Modul Lain', description: 'Jika Anda ingin menambahkan modul jenis lain, Anda selalu bisa mengeklik tombol ini.', side: 'top', align: 'center' }
                            }
                        ],
                        onDestroyStarted: () => {
                            driverObj.destroy();
                            localStorage.setItem('hasSeenAdminMateriPopulatedTour', 'true');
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

    async function fetchMateri() {
        try {
            const res = await fetch(`${API_URL}/rooms`, { headers: { 'Authorization': `Bearer ${authStore.token}` } });
            const json = await res.json();
            if (json.success) daftarMateri = json.data || [];
        } catch (err) { console.error(err); }
    }

    async function buatMateriBaru(jenis: string) {
        const title = await showAppPrompt(`Masukkan Judul Materi ${jenis}:`, `Pelatihan ${jenis} Baru`);
        if (!title) return;
        try {
            const res = await fetch(`${API_URL}/rooms`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json', 'Authorization': `Bearer ${authStore.token}` },
                body: JSON.stringify({ title: title, type: jenis.toLowerCase() })
            });
            const json = await res.json();
            if (json.success) {
                showAppModal("Sukses", `Berhasil membuat materi ${jenis}!`);
                fetchMateri();
                (document.activeElement as HTMLElement)?.blur();
            } else { showAppModal("Error", "Gagal: " + json.error); }
        } catch (err) { showAppModal("Error", "Koneksi ke server gagal."); }
    }

    async function buatSessionDariPilihan() {
        if (selectedRooms.length === 0) return;
        const title = await showAppPrompt("Beri nama Sesi Ruangan:", "Sesi Ujian Baru");
        if (!title) return;
        try {
            const res = await fetch(`${API_URL}/sessions`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json', 'Authorization': `Bearer ${authStore.token}` },
                body: JSON.stringify({ title: title, room_ids: selectedRooms })
            });
            const json = await res.json();
            if (json.success) {
                showAppModal("Sukses", "Sesi pelatihan baru berhasil dibuat! Silakan bagikan kode sesi ini kepada peserta.", json.data.code);
                selectedRooms = []; 
            } else { showAppModal("Error", "Gagal: " + json.error); }
        } catch (err) { showAppModal("Error", "Koneksi gagal."); }
    }

    async function hapusModulTerpilih() {
        if (selectedRooms.length === 0) return;
        const isOk = await showAppConfirm("Konfirmasi Hapus", `Anda yakin ingin menghapus ${selectedRooms.length} modul beserta isinya?`);
        if (!isOk) return;
        
        try {
            const res = await fetch(`${API_URL}/rooms`, {
                method: 'DELETE',
                headers: { 'Content-Type': 'application/json', 'Authorization': `Bearer ${authStore.token}` },
                body: JSON.stringify({ room_ids: selectedRooms })
            });
            const json = await res.json();
            if (json.success) {
                showAppModal("Sukses", "Modul berhasil dihapus.");
                selectedRooms = [];
                fetchMateri();
            } else {
                showAppModal("Error", "Gagal menghapus: " + json.error);
            }
        } catch (err) {
            showAppModal("Error", "Koneksi gagal.");
        }
    }

    function togglePilihMateri(id: number, event: Event) {
        event.stopPropagation();
        selectedRooms = selectedRooms.includes(id) ? selectedRooms.filter(r => r !== id) : [...selectedRooms, id];
    }
</script>

<svelte:head>
    <title>Manajemen Materi K3</title>
</svelte:head>

    <div class="mb-8 flex flex-col md:flex-row md:items-center justify-between gap-4">
        <div>
            <h1 class="text-3xl font-extrabold text-base-content">Modul Pelatihan</h1>
            <p class="text-base-content/70 mt-1 max-w-lg">Buat materi baru, lalu centang modul untuk membuat Sesi Room Key.</p>
        </div>
        
        <div class="flex flex-wrap gap-2">
            {#if selectedRooms.length > 0}
                <button onclick={hapusModulTerpilih} class="btn btn-outline btn-error shadow-lg hover:-translate-y-1 transition-all">
                    <Trash2 class="h-5 w-5" />
                    Hapus
                </button>
            {/if}
            <div class="join shadow-lg">
                <button onclick={() => filterMode = 'semua'} class="join-item btn btn-sm sm:btn-md {filterMode === 'semua' ? 'btn-neutral' : 'bg-base-100'}">Semua</button>
                <button onclick={() => filterMode = 'pre-test'} class="join-item btn btn-sm sm:btn-md {filterMode === 'pre-test' ? 'btn-accent' : 'bg-base-100'}">Pre-Test</button>
                <button onclick={() => filterMode = 'post-test'} class="join-item btn btn-sm sm:btn-md {filterMode === 'post-test' ? 'btn-primary' : 'bg-base-100'}">Post-Test</button>
                <button onclick={() => filterMode = 'refreshment'} class="join-item btn btn-sm sm:btn-md {filterMode === 'refreshment' ? 'btn-secondary' : 'bg-base-100'}">Refreshment</button>
            </div>
        </div>
    </div>

    {#if filteredMateri.length === 0}
        <div class="flex flex-col items-center justify-center h-64 border-2 border-dashed border-base-300 rounded-box text-base-content/50">
            <p class="text-lg font-medium">Belum ada materi atau mengambil data...</p>
        </div>
    {:else}
        <div class="flex flex-wrap gap-6" id="tour-pilih-modul">
            {#each filteredMateri as materi}
                <div class="card card-dash bg-base-100 w-80 shadow-md transition-all relative {selectedRooms.includes(materi.id) ? 'border-primary ring-2 ring-primary ring-offset-2 ring-offset-base-200' : 'card-hover hover:border-primary'}">
                    <div class="absolute top-4 right-4 z-20 tooltip tooltip-left" data-tip="Pilih Modul Ini">
                        <label class="cursor-pointer label p-0">
                            <input type="checkbox" class="checkbox checkbox-primary checkbox-lg border-2" checked={selectedRooms.includes(materi.id)} onchange={(e) => togglePilihMateri(materi.id, e)} />
                        </label>
                    </div>
                    <button onclick={() => goto(`/materi/${materi.type.toLowerCase()}/${materi.id}`)} class="card-body p-5 text-left group w-full cursor-pointer">
                        <div class="badge {materi.type === 'pre-test' ? 'badge-accent' : materi.type === 'post-test' ? 'badge-primary' : 'badge-secondary'} mb-2 capitalize">{materi.type}</div>
                        <h2 class="card-title text-xl group-hover:text-primary transition-colors pr-12 leading-tight">{materi.title}</h2>
                        <div class="flex justify-between items-end mt-4 w-full">
                            <p class="text-xs opacity-50 font-mono">ID: {materi.id}</p>
                            <p class="text-xs opacity-50">Dibuat: {materi.created_at ? materi.created_at.split('T')[0] : '-'}</p>
                        </div>
                    </button>
                </div>
            {/each}
        </div>
    {/if}

    {#if selectedRooms.length > 0}
        <div class="fixed bottom-8 left-1/2 -translate-x-1/2 z-50 animate-bounce">
            <div class="bg-primary text-primary-content px-6 py-4 rounded-full shadow-2xl flex items-center gap-4">
                <span class="font-bold text-lg"><span class="badge badge-lg bg-base-100 text-primary border-none mr-2 font-bold">{selectedRooms.length}</span> Modul Terpilih</span>
                <button onclick={buatSessionDariPilihan} class="btn btn-neutral btn-sm rounded-full">Buat Kunci Room ➔</button>
            </div>
        </div>
    {/if}

    <div class="fixed bottom-28 right-8 z-40 flex flex-col-reverse items-center gap-4">
        
        <button id="tour-fab-buat" onclick={() => fabOpen = !fabOpen} class="btn btn-lg btn-circle btn-accent shadow-2xl z-50 transition-transform duration-300 {fabOpen ? 'rotate-45 bg-error border-error text-error-content' : ''}">
            <Plus class="size-8" />
        </button>

        <div class="flex flex-col-reverse items-center gap-3 transition-all duration-300 origin-bottom {fabOpen ? 'scale-100 opacity-100 translate-y-0' : 'scale-50 opacity-0 pointer-events-none translate-y-10'}">
            <button onclick={() => buatMateriBaru('Post-Test')} class="btn btn-circle btn-primary tooltip tooltip-left shadow-xl" data-tip="Buat Post-Test"><span class="font-bold">PO</span></button>
            <button onclick={() => buatMateriBaru('Pre-Test')} class="btn btn-circle btn-accent tooltip tooltip-left shadow-xl" data-tip="Buat Pre-Test"><span class="font-bold">PRE</span></button>
            <button onclick={() => buatMateriBaru('Refreshment')} class="btn btn-circle btn-secondary tooltip tooltip-left shadow-xl" data-tip="Buat Refreshment"><span class="font-bold">RF</span></button>
        </div>
    </div>