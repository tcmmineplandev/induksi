<script lang="ts">
    import { onMount } from 'svelte';
    import { getAuditLogs } from '$lib/api/client';
    import { fade } from 'svelte/transition';
    import { Search, FileText, ClipboardList, BookOpen, Eye } from 'lucide-svelte';
    import { showAppModal } from '$lib/stores/modal.svelte';

    let logs = $state<any[]>([]);
    let loading = $state(true);
    let searchQuery = $state('');
    let actionFilter = $state('all');
    let activeTab = $state('all');
    let page = $state(1);
    let limit = $state(15);
    let total = $state(0);

    let totalPages = $derived(Math.ceil(total / limit) || 1);

    async function loadLogs() {
        loading = true;
        try {
            const filterType = activeTab === 'materi' ? 'materi' : activeTab === 'login' ? 'login' : '';
            const res = await getAuditLogs(page, limit, searchQuery, actionFilter, filterType);
            logs = res.logs || [];
            total = res.total || 0;
        } catch (error) {
            console.error("Failed to load audit logs:", error);
        } finally {
            loading = false;
        }
    }

    $effect(() => {
        page;
        searchQuery;
        actionFilter;
        activeTab;
        loadLogs();
    });

    $effect(() => {
        searchQuery;
        actionFilter;
        activeTab;
        if (page !== 1) {
            page = 1;
        }
    });

    function getActionBadgeClass(action: string) {
        switch (action.toUpperCase()) {
            case 'USER_LOGIN':
                return 'badge-success text-white';
            case 'RESET_USER_TRAINING':
                return 'badge-error text-white';
            case 'MATERI_CREATE':
                return 'badge-primary text-white';
            case 'MATERI_UPDATE':
                return 'badge-info text-white';
            case 'MATERI_DELETE':
                return 'badge-warning text-white';
            case 'SOAL_CREATE':
                return 'badge-accent text-white';
            case 'SOAL_DELETE':
                return 'badge-warning text-white';
            default:
                return 'badge-info text-white';
        }
    }
</script>

<svelte:head>
    <title>Audit Logs - Admin | SADAR</title>
</svelte:head>

<div class="mb-8 flex flex-col md:flex-row md:justify-between md:items-start gap-4">
    <div>
        <h1 class="text-3xl font-extrabold text-base-content tracking-tight">Audit Logs / Trail</h1>
        <p class="text-base-content/70 mt-1 max-w-lg">Pantau seluruh riwayat aktivitas penting dan keamanan sistem secara real-time.</p>
    </div>

    <div class="flex flex-col sm:flex-row gap-3 w-full md:w-auto items-center">
        <select class="select select-bordered select-sm w-full sm:w-auto font-medium" bind:value={actionFilter}>
            <option value="all">Semua Aksi</option>
            <option value="USER_LOGIN">User Login</option>
            <option value="RESET_USER_TRAINING">Reset Pelatihan</option>
            <option value="MATERI_CREATE">Materi - Buat</option>
            <option value="MATERI_UPDATE">Materi - Update</option>
            <option value="MATERI_DELETE">Materi - Hapus</option>
            <option value="SOAL_CREATE">Soal - Tambah</option>
            <option value="SOAL_DELETE">Soal - Hapus</option>
        </select>
        <div class="relative w-full sm:w-80">
            <Search class="h-5 w-5 absolute left-3 top-3 text-base-content/50" />
            <input type="text" placeholder="Cari user / IP / detail..." bind:value={searchQuery} class="input input-bordered input-sm w-full pl-10" />
        </div>
    </div>
</div>

<div class="tabs tabs-bordered mb-6">
    <button class="tab tab-lg font-semibold {activeTab === 'all' ? 'tab-active' : ''}" onclick={() => activeTab = 'all'}>
        <ClipboardList class="h-5 w-5 mr-1" />
        Semua Aktivitas
    </button>
    <button class="tab tab-lg font-semibold {activeTab === 'login' ? 'tab-active' : ''}" onclick={() => activeTab = 'login'}>
        <ClipboardList class="h-5 w-5 mr-1" />
        Log Login
    </button>
    <button class="tab tab-lg font-semibold {activeTab === 'materi' ? 'tab-active' : ''}" onclick={() => activeTab = 'materi'}>
        <BookOpen class="h-5 w-5 mr-1" />
        Perubahan Materi
    </button>
</div>

<div class="card bg-base-100 shadow-xl border border-base-200">
    <div class="card-body p-0 overflow-hidden">
        {#if loading}
            <div class="flex justify-center items-center h-64">
                <span class="loading loading-spinner loading-lg text-primary"></span>
            </div>
        {:else if logs.length === 0}
            <div class="flex flex-col items-center justify-center h-64 text-base-content/50 bg-base-200/20">
                <FileText class="h-16 w-16 mb-4 text-base-content/30" />
                <p class="text-lg font-medium text-base-content/70">Belum Ada Log Tercatat</p>
                <p class="text-sm mt-1">Aktivitas penting sistem akan otomatis dicatat dan ditampilkan di sini.</p>
            </div>
        {:else}
            <div class="overflow-x-auto">
                <table class="table table-zebra w-full">
                    <thead class="bg-base-200 text-base-content text-sm">
                        <tr>
                            <th>Waktu Kejadian</th>
                            <th>Aktor / User</th>
                            <th>Aksi / Modul</th>
                            <th>Detail Deskripsi</th>
                            <th>IP Address</th>
                        </tr>
                    </thead>
                    <tbody>
                        {#each logs as log}
                            <tr class="hover" in:fade>
                                <td>
                                    <span class="text-sm font-semibold">{new Date(log.created_at).toLocaleString('id-ID', {day: 'numeric', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit'})}</span>
                                </td>
                                <td>
                                    <div class="font-bold">{log.username}</div>
                                    <div class="text-xs opacity-60 font-mono">UID: {log.user_id}</div>
                                </td>
                                <td>
                                    <span class="badge badge-sm font-bold uppercase tracking-wider py-2.5 px-3 {getActionBadgeClass(log.action)}">
                                        {log.action.replace(/_/g, ' ')}
                                    </span>
                                </td>
                                <td>
                                    {#if (log.details || '').length > 16}
                                        <div class="flex items-center gap-1.5">
                                            <p class="text-sm text-base-content/95 font-medium max-w-[16ch] truncate">{log.details}</p>
                                            <button class="btn btn-ghost btn-xs btn-square tooltip tooltip-top" data-tip="Lihat Detail" onclick={() => showAppModal("Detail Perubahan", log.details)}>
                                                <Eye class="h-4 w-4 text-primary" />
                                            </button>
                                        </div>
                                    {:else}
                                        <p class="text-sm text-base-content/95 font-medium">{log.details}</p>
                                    {/if}
                                </td>
                                <td>
                                    <span class="font-mono text-xs bg-base-200 px-2 py-1 rounded border border-base-300 font-bold">{log.ip_address}</span>
                                </td>
                            </tr>
                        {/each}
                    </tbody>
                </table>
            </div>

            <div class="p-4 border-t border-base-200 flex justify-between items-center text-sm bg-base-50 rounded-b-xl">
                <span class="text-base-content/70">Total: {total} log audit</span>
                <div class="join">
                    <button class="btn btn-sm btn-outline join-item" disabled={page <= 1} onclick={() => page--}>Prev</button>
                    <button class="btn btn-sm btn-active join-item">Hal {page} / {totalPages}</button>
                    <button class="btn btn-sm btn-outline join-item" disabled={page >= totalPages} onclick={() => page++}>Next</button>
                </div>
            </div>
        {/if}
    </div>
</div>