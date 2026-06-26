<script lang="ts">
    import { onMount } from 'svelte';
    import { goto } from '$app/navigation';
    import { authStore } from '$lib/stores/auth.svelte';

    const API_URL = 'http://172.26.200.91:8090/api/admin';

    let daftarMateri = $state<any[]>([]);
    let selectedRooms = $state<number[]>([]);
    
    // --- STATE UNTUK MENU NAVIGATION ---
    let isCompact = $state(false);

    onMount(() => {
        if (!authStore.isLoggedIn) {
            goto('/login');
        } else if (authStore.user?.role !== 'admin') {
            goto('/dashboard');
        } else {
            fetchMateri(); 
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
        const title = prompt(`Masukkan Judul Materi ${jenis}:`, `Pelatihan ${jenis} Baru`);
        if (!title) return;
        try {
            const res = await fetch(`${API_URL}/rooms`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json', 'Authorization': `Bearer ${authStore.token}` },
                body: JSON.stringify({ title: title, type: jenis.toLowerCase() })
            });
            const json = await res.json();
            if (json.success) {
                fetchMateri();
                (document.activeElement as HTMLElement)?.blur();
            } else { alert("Gagal: " + json.error); }
        } catch (err) { alert("Koneksi ke server gagal."); }
    }

    async function buatSessionDariPilihan() {
        if (selectedRooms.length === 0) return;
        const title = prompt("Beri nama Sesi Ruangan:", "Sesi Ujian Baru");
        if (!title) return;
        try {
            const res = await fetch(`${API_URL}/sessions`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json', 'Authorization': `Bearer ${authStore.token}` },
                body: JSON.stringify({ title: title, room_ids: selectedRooms })
            });
            const json = await res.json();
            if (json.success) {
                alert(`BERHASIL!\nSesi Kelas dibuat.\nKODE ROOM ANDA: ${json.data.code}`);
                selectedRooms = [];
            } else { alert("Gagal: " + json.error); }
        } catch (err) { alert("Koneksi ke server gagal."); }
    }

    function togglePilihMateri(id: number, event: Event) {
        event.stopPropagation();
        selectedRooms = selectedRooms.includes(id) ? selectedRooms.filter(r => r !== id) : [...selectedRooms, id];
    }
</script>

<svelte:head>
    <title>Manajemen Materi K3</title>
</svelte:head>

<div class="drawer lg:drawer-open">
    <input id="main-drawer" type="checkbox" class="drawer-toggle" />
    
    <div class="drawer-content flex flex-col bg-base-200 min-h-screen pb-32">
        <div class="navbar bg-base-100 shadow-sm sticky top-0 z-40 px-2 sm:px-4">
            <div class="navbar-start flex items-center gap-1 sm:gap-2">
                <label for="main-drawer" class="btn btn-square btn-ghost lg:hidden">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h7" /></svg>
                </label>
                <button onclick={() => isCompact = !isCompact} class="btn btn-square btn-ghost hidden lg:flex">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h7" /></svg>
                </button>
                <a class="btn btn-ghost text-xl font-bold px-1">Manajemen Materi</a>
            </div>
            
            <div class="navbar-end gap-2 sm:gap-3">
                <div class="dropdown dropdown-end ml-1">
                    <div tabindex="0" role="button" class="btn btn-ghost btn-circle avatar border border-base-300">
                        <div class="w-9 rounded-full">
                            <img alt="Profile" src="https://img.daisyui.com/images/stock/photo-1534528741775-53994a69daeb.webp" />
                        </div>
                    </div>
                    <ul tabindex="-1" class="menu menu-sm dropdown-content bg-base-100 rounded-box z-1 mt-3 w-40 p-2 shadow-xl border border-base-200">
                        <li class="menu-title text-center text-primary font-bold">{authStore.user?.name || 'Admin'}</li>
                        <li><button onclick={handleLogout} class="text-error mt-2 font-bold justify-center">Keluar</button></li>
                    </ul>
                </div>
            </div>
        </div>

        <main class="p-4 sm:p-6 lg:p-8 max-w-6xl mx-auto w-full relative">
            <div class="mb-8">
                <h1 class="text-3xl font-extrabold text-base-content">Modul Pelatihan</h1>
                <p class="text-base-content/70 mt-2">Buat materi baru, lalu centang modul untuk membuat <b>Sesi Room Key</b>.</p>
            </div>

            {#if daftarMateri.length === 0}
                <div class="flex flex-col items-center justify-center h-64 border-2 border-dashed border-base-300 rounded-box text-base-content/50">
                    <p class="text-lg font-medium">Belum ada materi atau mengambil data...</p>
                </div>
            {:else}
                <div class="flex flex-wrap gap-6">
                    {#each daftarMateri as materi}
                        <div class="card card-dash bg-base-100 w-80 shadow-md transition-all relative {selectedRooms.includes(materi.id) ? 'border-primary ring-2 ring-primary ring-offset-2 ring-offset-base-200' : 'hover:shadow-xl hover:border-primary'}">
                            <div class="absolute top-4 right-4 z-20 tooltip tooltip-left" data-tip="Pilih Modul Ini">
                                <label class="cursor-pointer label p-0">
                                    <input type="checkbox" class="checkbox checkbox-primary checkbox-lg border-2" checked={selectedRooms.includes(materi.id)} onchange={(e) => togglePilihMateri(materi.id, e)} />
                                </label>
                            </div>
                            <button onclick={() => goto(`/materi/${materi.type.toLowerCase()}/${materi.id}`)} class="card-body p-5 text-left group w-full cursor-pointer">
                                <div class="badge {materi.type === 'induksi' ? 'badge-primary' : 'badge-secondary'} mb-2 capitalize">{materi.type}</div>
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

            <div class="fab fab-bottom fab-end fixed bottom-8 right-8 z-40">
                <div tabindex="0" role="button" class="btn btn-lg btn-circle btn-accent shadow-2xl"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" class="size-8"><path stroke-linecap="round" stroke-linejoin="round" d="M12 4.5v15m7.5-7.5h-15" /></svg></div>
                <button onclick={() => buatMateriBaru('Induksi')} class="btn btn-circle btn-primary tooltip tooltip-left" data-tip="Buat Induksi"><span class="font-bold">IN</span></button>
                <button onclick={() => buatMateriBaru('Refreshment')} class="btn btn-circle btn-secondary tooltip tooltip-left" data-tip="Buat Refreshment"><span class="font-bold">RF</span></button>
            </div>
        </main>
    </div>

    <div class="drawer-side z-50">
        <label for="main-drawer" aria-label="close sidebar" class="drawer-overlay"></label>
        <div class="flex flex-col min-h-full bg-base-100 border-r border-base-300 transition-all duration-300 overflow-hidden {isCompact ? 'w-20' : 'w-64'}">
            <ul class="menu w-full grow mt-4 px-2 gap-2">
                <li>
                    <button class={isCompact ? 'tooltip tooltip-right' : ''} data-tip="Dashboard" onclick={() => goto('/dashboard')}>
                        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" stroke-linejoin="round" stroke-linecap="round" stroke-width="2" fill="none" stroke="currentColor" class="my-1.5 inline-block size-5 shrink-0"><path d="M15 21v-8a1 1 0 0 0-1-1h-4a1 1 0 0 0-1 1v8"></path><path d="M3 10a2 2 0 0 1 .709-1.528l7-5.999a2 2 0 0 1 2.582 0l7 5.999A2 2 0 0 1 21 10v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"></path></svg>
                        {#if !isCompact}<span class="font-medium ml-2 whitespace-nowrap">Dashboard</span>{/if}
                    </button>
                </li>
                <li>
                    <button class={isCompact ? 'tooltip tooltip-right text-secondary' : 'text-secondary'} data-tip="Manajemen Materi" onclick={() => goto('/materi')}>
                        <svg xmlns="http://www.w3.org/2000/svg" class="my-1.5 inline-block size-5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 6.253v13m0-13C10.832 5.477 9.246 5 7.5 5S4.168 5.477 3 6.253v13C4.168 18.477 5.754 18 7.5 18s3.332.477 4.5 1.253m0-13C13.168 5.477 14.754 5 16.5 5c1.747 0 3.332.477 4.5 1.253v13C19.832 18.477 18.247 18 16.5 18c-1.746 0-3.332.477-4.5 1.253" /></svg>
                        {#if !isCompact}<span class="font-bold ml-2 whitespace-nowrap">Materi</span>{/if}
                    </button>
                </li>
            </ul>
        </div>
    </div>
</div>