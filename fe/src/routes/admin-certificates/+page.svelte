<script lang="ts">
    import { onMount } from 'svelte';
    import { getAllCertificates } from '$lib/api/client';
    import { PUBLIC_API_URL } from '$env/static/public';
    import { driver } from 'driver.js';
    import 'driver.js/dist/driver.css';

    let certificates = $state<any[]>([]);
    let loading = $state(true);
    let searchQuery = $state('');
    let roomType = $state('all');
    let page = $state(1);
    let limit = $state(10);
    let total = $state(0);

    let totalPages = $derived(Math.ceil(total / limit) || 1);

    async function loadCertificates() {
        loading = true;
        try {
            const res = await getAllCertificates(page, limit, searchQuery, roomType);
            certificates = res.certificates || [];
            total = res.total || 0;
        } catch (error) {
            console.error("Failed to load certificates:", error);
        } finally {
            loading = false;
        }
    }

    $effect(() => {
        page;
        searchQuery;
        roomType;
        loadCertificates();
    });

    $effect(() => {
        searchQuery;
        roomType;
        if (page !== 1) {
            page = 1;
        }
    });

    $effect(() => {
        let driverObj: any;
        const hasSeenCertTour = localStorage.getItem('hasSeenAdminCertTour');
        if (!hasSeenCertTour && !loading) {
            setTimeout(() => {
                driverObj = driver({
                    showProgress: true,
                    nextBtnText: 'Lanjut &rarr;',
                    prevBtnText: '&larr; Kembali',
                    doneBtnText: 'Selesai',
                    steps: [
                        {
                            element: '#tour-cert-search',
                            popover: { title: 'Pencarian Sertifikat', description: 'Gunakan kotak pencarian ini untuk mencari sertifikat berdasarkan Nama Peserta, Nomor Sertifikat, atau Nama Perusahaan.', side: 'bottom', align: 'start' }
                        },
                        {
                            element: '#tour-cert-table',
                            popover: { title: 'Tabel Master Data', description: 'Semua sertifikat kelulusan tercatat di sini. Anda dapat memvalidasinya atau mengunduh kembali dokumen PDF-nya di kolom Aksi ujung kanan.', side: 'top', align: 'center' }
                        }
                    ],
                    onDestroyStarted: () => {
                        driverObj?.destroy();
                        localStorage.setItem('hasSeenAdminCertTour', 'true');
                    }
                });
                driverObj.drive();
            }, 1000);
        }

        return () => {
            if (driverObj) driverObj.destroy();
        };
    });

</script>

<svelte:head>
    <title>Master Data Sertifikat | SIB</title>
</svelte:head>

<div class="mb-8 flex flex-col md:flex-row md:justify-between md:items-start gap-4">
    <div>
        <h1 class="text-3xl font-extrabold text-base-content tracking-tight">Master Data Sertifikat</h1>
        <p class="text-base-content/70 mt-1 max-w-lg">Lihat dan verifikasi seluruh sertifikat kelulusan yang telah diterbitkan sistem.</p>
    </div>
    
    <div class="flex flex-col sm:flex-row gap-3 w-full md:w-auto items-center" id="tour-cert-search">
        <select class="select select-bordered select-sm w-full sm:w-auto" bind:value={roomType}>
            <option value="all">Semua Tipe</option>
            <option value="induksi">Induksi</option>
            <option value="refreshment">Refreshment</option>
        </select>
        <div class="relative w-full sm:w-80">
            <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5 absolute left-3 top-3 text-base-content/50" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" /></svg>
            <input type="text" placeholder="Cari nama / no seri / PT..." bind:value={searchQuery} class="input input-bordered input-sm w-full pl-10" />
        </div>
    </div>
</div>

<div class="card bg-base-100 shadow-xl border border-base-200" id="tour-cert-table">
    <div class="card-body p-0 overflow-hidden">
        {#if loading}
            <div class="flex justify-center items-center h-64">
                <span class="loading loading-spinner loading-lg text-primary"></span>
            </div>
        {:else if certificates.length === 0}
            <div class="flex flex-col items-center justify-center h-64 text-base-content/50 bg-base-200/20">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-16 w-16 mb-4 text-base-content/30" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" /></svg>
                <p class="text-lg font-medium text-base-content/70">Belum ada Sertifikat</p>
                <p class="text-sm mt-1">Sertifikat akan muncul di sini setelah ada peserta yang lulus ujian.</p>
            </div>
        {:else}
            <div class="overflow-x-auto">
                <table class="table table-zebra w-full">
                    <thead class="bg-base-200 text-base-content text-sm">
                        <tr>
                            <th>No. Seri Sertifikat</th>
                            <th>Nama Karyawan</th>
                            <th>Perusahaan / Dept</th>
                            <th>Jenis Pelatihan</th>
                            <th>Skor</th>
                            <th>Tanggal Lulus</th>
                            <th>Aksi</th>
                        </tr>
                    </thead>
                    <tbody>
                        {#each certificates as cert}
                            <tr class="hover">
                                <td>
                                    <div class="font-mono text-xs font-bold tracking-wider">{cert.certificate_code}</div>
                                </td>
                                <td>
                                    <div class="font-bold">{cert.user_name}</div>
                                </td>
                                <td>
                                    <div class="font-medium text-sm">{cert.company_name}</div>
                                    <div class="text-xs opacity-70">{cert.department}</div>
                                </td>
                                <td>
                                    <span class="badge badge-sm {cert.room_type === 'induksi' ? 'badge-primary' : 'badge-secondary'} uppercase font-bold">{cert.room_type}</span>
                                    <div class="text-[10px] opacity-70 mt-1 truncate max-w-[150px]">{cert.room_title}</div>
                                </td>
                                <td>
                                    <span class="font-bold text-success text-lg">{cert.score}</span>
                                </td>
                                <td>
                                    <span class="text-sm">{new Date(cert.issued_at).toLocaleDateString('id-ID', {day: 'numeric', month: 'long', year: 'numeric'})}</span>
                                </td>
                                <td>
                                    <a href="{PUBLIC_API_URL.replace('/api','')}/api/participant/certificates/{cert.certificate_code}" target="_blank" class="btn btn-sm btn-ghost text-primary tooltip tooltip-left" data-tip="Lihat/Download PDF">
                                        <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 10v6m0 0l-3-3m3 3l3-3m2 8H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" /></svg>
                                    </a>
                                </td>
                            </tr>
                        {/each}
                    </tbody>
                </table>
            </div>
            <div class="p-4 border-t border-base-200 flex justify-between items-center text-sm bg-base-50 rounded-b-xl">
                <span class="text-base-content/70">Total: {total} sertifikat</span>
                <div class="join">
                    <button class="btn btn-sm btn-outline join-item" disabled={page <= 1} onclick={() => page--}>Prev</button>
                    <button class="btn btn-sm btn-active join-item">Hal {page} / {totalPages}</button>
                    <button class="btn btn-sm btn-outline join-item" disabled={page >= totalPages} onclick={() => page++}>Next</button>
                </div>
            </div>
        {/if}
    </div>
</div>
