<script lang="ts">
    import { onMount } from 'svelte';
    import { getHistorySessions, getHistoryParticipantsBySession } from '$lib/api/client';
    import type { TrainingSession } from '$lib/api/client';
    import { fade, slide } from 'svelte/transition';
    import { driver } from 'driver.js';
    import 'driver.js/dist/driver.css';
    import { authStore } from '$lib/stores/auth.svelte';
    import { PUBLIC_API_URL } from '$env/static/public';

    let sessions = $state<TrainingSession[]>([]);
    let selectedSession = $state<TrainingSession | null>(null);
    let participants = $state<any[]>([]);
    let loadingSessions = $state(true);
    let loadingParticipants = $state(false);

    let searchQuery = $state("");
    let filterType = $state("all");
    let currentPage = $state(1);
    let rowsPerPage = $state(10);

    // Pagination & search variables for left sessions list
    let sessionPage = $state(1);
    let sessionTotal = $state(0);
    let sessionLimit = $state(10);
    let sessionSearch = $state("");

    // Reset pagination when search or filter changes
    $effect(() => {
        searchQuery;
        filterType;
        rowsPerPage;
        if (currentPage !== 1) {
            currentPage = 1;
        }
    });

    // Reset session page when search query changes
    $effect(() => {
        sessionSearch;
        if (sessionPage !== 1) {
            sessionPage = 1;
        }
    });

    let filteredParticipants = $derived(
        participants.filter((p) => {
            const matchesSearch = 
                (p.name?.toLowerCase().includes(searchQuery.toLowerCase()) ?? false) ||
                (p.company_name?.toLowerCase().includes(searchQuery.toLowerCase()) ?? false) ||
                (p.status?.toLowerCase().includes(searchQuery.toLowerCase()) ?? false);
            
            let matchesType = true;
            if (filterType !== 'all') {
                const type = p.room_type || '';
                matchesType = type.toLowerCase() === filterType;
            }
            return matchesSearch && matchesType;
        })
    );

    let totalPages = $derived(Math.max(1, Math.ceil(filteredParticipants.length / rowsPerPage)));

    let paginatedParticipants = $derived(
        filteredParticipants.slice((currentPage - 1) * rowsPerPage, currentPage * rowsPerPage)
    );

    async function loadSessions() {
        loadingSessions = true;
        try {
            const res = await getHistorySessions(sessionPage, sessionLimit, sessionSearch);
            sessions = res.sessions || [];
            sessionTotal = res.total || 0;
        } catch (error) {
            console.error("Failed to load sessions:", error);
        } finally {
            loadingSessions = false;
        }
    }

    $effect(() => {
        sessionPage;
        sessionSearch;
        loadSessions();
    });

    $effect(() => {
        let driverObj: any;
        const hasSeenHistoryTour = localStorage.getItem('hasSeenAdminHistoryTour');
        if (!hasSeenHistoryTour && !loadingSessions) {
            setTimeout(() => {
                driverObj = driver({
                    showProgress: true,
                    nextBtnText: 'Lanjut &rarr;',
                    prevBtnText: '&larr; Kembali',
                    doneBtnText: 'Selesai',
                    steps: [
                        {
                            element: '#tour-history-list',
                            popover: { title: 'Daftar Kunci Room', description: 'Semua Kunci Room atau Sesi yang pernah dibuat akan muncul di sini. Klik salah satu untuk melihat riwayat peserta.', side: 'right', align: 'start' }
                        },
                        {
                            element: '#tour-history-detail',
                            popover: { title: 'Detail Peserta', description: 'Tabel daftar peserta yang mengikuti ujian beserta nilainya akan muncul di bagian ini.', side: 'top', align: 'center' }
                        }
                    ],
                    onDestroyStarted: () => {
                        driverObj?.destroy();
                        localStorage.setItem('hasSeenAdminHistoryTour', 'true');
                    }
                });
                driverObj.drive();
            }, 1000);
        }

        return () => {
            if (driverObj) driverObj.destroy();
        };
    });

    async function selectSession(session: TrainingSession) {
        if (selectedSession?.id === session.id) {
            return;
        }
        selectedSession = session;
        loadingParticipants = true;
        try {
            participants = await getHistoryParticipantsBySession(session.id);
        } catch (error) {
            console.error("Failed to load participants:", error);
            participants = [];
        } finally {
            loadingParticipants = false;
        }
    }

    async function exportToCSV() {
        if (!selectedSession) return;
        try {
            const res = await fetch(`${PUBLIC_API_URL}/admin/history/sessions/${selectedSession.id}/export`, {
                headers: { 'Authorization': `Bearer ${authStore.token}` }
            });
            if (!res.ok) throw new Error("Gagal mengunduh file laporan.");
            
            const blob = await res.blob();
            const url = window.URL.createObjectURL(blob);
            const link = document.createElement("a");
            link.href = url;
            link.setAttribute("download", `History_Peserta_${selectedSession.code}_${new Date().toISOString().split('T')[0]}.csv`);
            document.body.appendChild(link);
            link.click();
            document.body.removeChild(link);
        } catch (error) {
            console.error("Gagal mengekspor CSV:", error);
            alert("Gagal mengunduh file laporan.");
        }
    }
</script>

<svelte:head>
    <title>Log History Room - Admin</title>
</svelte:head>

<div class="mb-8 flex justify-between items-start">
    <div>
        <h1 class="text-3xl font-extrabold text-base-content tracking-tight">Log History Room</h1>
        <p class="text-base-content/70 mt-1 max-w-lg">Lihat riwayat penggunaan Kunci Room (Kode Sesi) dan daftar peserta yang pernah masuk ke dalamnya.</p>
    </div>
</div>

<div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
    <!-- List of Sessions -->
    <div class="col-span-1" id="tour-history-list">
        <div class="card bg-base-100 shadow-md border border-base-200 h-[600px] flex flex-col">
            <div class="card-body p-0 flex flex-col h-full">
                <div class="p-4 border-b border-base-200 flex flex-col gap-2">
                    <h3 class="font-bold text-lg">Daftar Kunci Room</h3>
                    <input type="text" placeholder="Cari kode/judul..." class="input input-bordered input-sm w-full" bind:value={sessionSearch} />
                </div>
                <div class="overflow-y-auto flex-grow p-2">
                    {#if loadingSessions}
                        <div class="flex justify-center items-center h-32">
                            <span class="loading loading-spinner text-primary"></span>
                        </div>
                    {:else if sessions.length === 0}
                        <div class="text-center p-4 text-base-content/50">Belum ada sesi tercatat.</div>
                    {:else}
                        <div class="join join-vertical w-full">
                            {#each sessions as session}
                                <button class="btn join-item justify-start text-left h-auto py-3 {selectedSession?.id === session.id ? 'btn-primary' : 'btn-ghost'}" onclick={() => selectSession(session)}>
                                    <div class="flex flex-col gap-1 w-full">
                                        <div class="flex justify-between items-center">
                                            <span class="font-bold text-lg tracking-wider font-mono">{session.code}</span>
                                            <span class="text-xs opacity-70">{new Date(session.created_at).toLocaleDateString()}</span>
                                        </div>
                                        <span class="text-sm truncate w-full {selectedSession?.id === session.id ? 'text-primary-content/80' : 'text-base-content/60'}">{session.title}</span>
                                    </div>
                                </button>
                            {/each}
                        </div>
                    {/if}
                </div>
                <div class="p-3 border-t border-base-200 flex justify-between items-center text-xs bg-base-50 rounded-b-xl shrink-0">
                    <button class="btn btn-xs btn-outline" disabled={sessionPage <= 1} onclick={() => sessionPage--}>Prev</button>
                    <span class="font-medium text-base-content/70">Hal {sessionPage} dari {Math.ceil(sessionTotal / sessionLimit) || 1}</span>
                    <button class="btn btn-xs btn-outline" disabled={sessionPage >= Math.ceil(sessionTotal / sessionLimit)} onclick={() => sessionPage++}>Next</button>
                </div>
            </div>
        </div>
    </div>

    <!-- Participants Detail -->
    <div class="col-span-1 lg:col-span-2" id="tour-history-detail">
        {#if !selectedSession}
            <div class="flex flex-col items-center justify-center h-full min-h-[400px] border-2 border-dashed border-base-300 rounded-box text-base-content/50 bg-base-100/50" in:fade>
                <svg xmlns="http://www.w3.org/2000/svg" class="h-16 w-16 mb-4 text-base-content/20" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2" /></svg>
                <p class="text-lg font-medium text-base-content/70">Pilih Kunci Room</p>
                <p class="text-sm mt-1">Klik salah satu kode sesi di sebelah kiri untuk melihat daftar peserta.</p>
            </div>
        {:else}
            <div class="card bg-base-100 shadow-md border border-base-200 h-[600px] flex flex-col" in:slide>
                <div class="card-body p-0 flex flex-col h-full">
                    <div class="p-4 border-b border-base-200 flex justify-between items-center">
                        <div>
                            <h3 class="font-bold text-lg">Detail Sesi: <span class="text-primary font-mono">{selectedSession.code}</span></h3>
                            <p class="text-sm text-base-content/70">{selectedSession.title}</p>
                        </div>
                        <button class="btn btn-sm btn-outline btn-success" onclick={exportToCSV} disabled={participants.length === 0}>
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 mr-1" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 10v6m0 0l-3-3m3 3l3-3m2 8H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" /></svg>
                            Export Excel
                        </button>
                    </div>
                    <div class="p-4 border-b border-base-200 bg-base-100 flex flex-wrap gap-4 items-center justify-between">
                        <div class="flex gap-2 items-center w-full md:w-auto flex-1">
                            <input type="text" placeholder="Cari nama, perusahaan..." class="input input-bordered input-sm w-full max-w-xs" bind:value={searchQuery} />
                            <select class="select select-bordered select-sm" bind:value={filterType}>
                                <option value="all">Semua Materi</option>
                                <option value="induksi">Induksi</option>
                                <option value="refreshment">Refreshment</option>
                            </select>
                        </div>
                        <div class="flex items-center gap-2">
                            <span class="text-sm text-base-content/70">Tampilkan:</span>
                            <select class="select select-bordered select-sm" bind:value={rowsPerPage}>
                                <option value={5}>5</option>
                                <option value={10}>10</option>
                                <option value={25}>25</option>
                                <option value={50}>50</option>
                                <option value={100}>100</option>
                            </select>
                        </div>
                    </div>
                    
                    <div class="overflow-x-auto flex-grow">
                        {#if loadingParticipants}
                            <div class="flex justify-center items-center h-64">
                                <span class="loading loading-spinner text-primary"></span>
                            </div>
                        {:else if participants.length === 0}
                            <div class="flex flex-col items-center justify-center h-64 text-base-content/50">
                                <p>Belum ada peserta yang masuk menggunakan kode ini.</p>
                            </div>
                        {:else}
                            <table class="table table-zebra table-pin-rows w-full">
                                <thead>
                                    <tr>
                                        <th>Nama Karyawan</th>
                                        <th>Perusahaan / Dept</th>
                                        <th>Jenis Materi</th>
                                        <th>Waktu Join</th>
                                        <th>Status</th>
                                        <th>Skor</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    {#if paginatedParticipants.length === 0}
                                        <tr>
                                            <td colspan="6" class="text-center py-8 text-base-content/50">Data tidak ditemukan berdasarkan pencarian Anda.</td>
                                        </tr>
                                    {:else}
                                        {#each paginatedParticipants as p}
                                            <tr class="hover">
                                                <td>
                                                    <div class="font-bold">{p.name}</div>
                                                    <div class="text-xs opacity-70">{p.job_position || '-'}</div>
                                                </td>
                                                <td>
                                                    <div class="font-medium">{p.company_name}</div>
                                                    <div class="text-xs opacity-70">{p.department} - {p.division}</div>
                                                </td>
                                                <td>
                                                    <div class="badge badge-sm badge-outline font-bold uppercase {p.room_type === 'induksi' ? 'badge-info' : p.room_type === 'refreshment' ? 'badge-secondary' : 'badge-ghost'}">
                                                        {p.room_type || '-'}
                                                    </div>
                                                </td>
                                                <td class="text-sm">
                                                    {new Date(p.joined_at).toLocaleString()}
                                                </td>
                                                <td>
                                                    <span class="badge badge-sm {p.status === 'selesai' ? 'badge-success' : 'badge-warning'} uppercase font-bold">{p.status}</span>
                                                </td>
                                                <td>
                                                    {#if p.total_score !== null}
                                                        <div class="font-bold {p.is_passed ? 'text-success' : 'text-error'}">{p.total_score}</div>
                                                        <div class="text-[10px] opacity-70 font-bold uppercase">{p.is_passed ? 'LULUS' : 'GAGAL'}</div>
                                                    {:else}
                                                        <span class="text-base-content/40">-</span>
                                                    {/if}
                                                </td>
                                            </tr>
                                        {/each}
                                    {/if}
                                </tbody>
                            </table>
                        {/if}
                    </div>
                    
                    {#if participants.length > 0 && !loadingParticipants}
                        <div class="p-4 border-t border-base-200 flex flex-col md:flex-row gap-4 justify-between items-center bg-base-100">
                            <span class="text-sm text-base-content/70">
                                Menampilkan {filteredParticipants.length === 0 ? 0 : (currentPage - 1) * rowsPerPage + 1} - 
                                {Math.min(filteredParticipants.length, currentPage * rowsPerPage)} dari {filteredParticipants.length} data
                            </span>
                            <div class="join">
                                <button class="join-item btn btn-sm" onclick={() => currentPage = Math.max(1, currentPage - 1)} disabled={currentPage === 1}>«</button>
                                <button class="join-item btn btn-sm">Hal {currentPage} / {totalPages}</button>
                                <button class="join-item btn btn-sm" onclick={() => currentPage = Math.min(totalPages, currentPage + 1)} disabled={currentPage === totalPages || totalPages === 0}>»</button>
                            </div>
                        </div>
                    {/if}
                </div>
            </div>
        {/if}
    </div>
</div>
