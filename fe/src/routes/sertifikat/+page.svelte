<script lang="ts">
    import { onMount } from 'svelte';
    import { goto } from '$app/navigation';
    import { authStore } from '$lib/stores/auth.svelte';
    import { PUBLIC_API_URL } from '$env/static/public';
    import { showAppModal } from '$lib/stores/modal.svelte';

    const API_URL = PUBLIC_API_URL;
    let riwayatLulus = $state<any[]>([]);
    let isLoading = $state(true);

    async function loadRiwayat() {
        try {
            const res = await fetch(`${API_URL}/participant/rooms`, {
                headers: { 'Authorization': `Bearer ${authStore.token}` }
            });
            const json = await res.json();
            if (json.success) {
                // Filter hanya yang sudah selesai (sesuai status dashboard)
                riwayatLulus = json.data.filter((m: any) => m.status === 'selesai');
            } else {
                showAppModal("Error", "Gagal memuat riwayat sertifikat.");
            }
        } catch (err) {
            console.error(err);
            showAppModal("Error", "Gagal terhubung ke server.");
        } finally {
            isLoading = false;
        }
    }

    function formatTanggal(dString: any) {
        if (!dString) return '-';
        const d = new Date(dString);
        if (isNaN(d.getTime())) return '-';
        return d.toLocaleDateString('id-ID', {day: 'numeric', month: 'long', year: 'numeric'});
    }

    onMount(() => {
        if (!authStore.isLoggedIn) {
            goto('/login');
        } else {
            loadRiwayat();
        }
    });
</script>

<svelte:head>
    <title>Sertifikat Anda — K3 Tambang</title>
</svelte:head>

<div class="flex-grow flex flex-col p-4 sm:p-6 lg:p-8 max-w-7xl mx-auto w-full">
    
    <div class="flex flex-col sm:flex-row justify-between items-start sm:items-center mb-8 gap-4">
        <div>
            <h1 class="text-3xl font-bold text-base-content flex items-center gap-3">
                <button onclick={() => goto('/dashboard')} class="btn btn-ghost btn-circle btn-sm">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 19l-7-7m0 0l7-7m-7 7h18" /></svg>
                </button>
                Sertifikat Keahlian
            </h1>
            <p class="text-base-content/70 mt-1 ml-11">Daftar sertifikat dari materi pelatihan yang telah Anda selesaikan dan lulus.</p>
        </div>
    </div>

    {#if isLoading}
        <div class="flex justify-center mt-20">
            <span class="loading loading-spinner loading-lg text-primary"></span>
        </div>
    {:else if riwayatLulus.length === 0}
        <div class="w-full bg-base-100 rounded-box border border-base-300 p-8 sm:p-16 flex flex-col items-center justify-center text-center shadow-sm my-6">
            <div class="w-24 h-24 bg-base-200 rounded-full flex items-center justify-center mb-6">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-12 w-12 text-base-content/30" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" /></svg>
            </div>
            <h3 class="text-2xl font-bold mb-3">Belum ada sertifikat</h3>
            <p class="text-base-content/70 max-w-md mb-8">Anda belum menyelesaikan ujian pelatihan manapun. Selesaikan ujian di Dasbor untuk mendapatkan sertifikat Anda.</p>
            <button class="btn btn-primary" onclick={() => goto('/dashboard')}>Kembali ke Dasbor</button>
        </div>
    {:else}
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {#each riwayatLulus as riwayat}
                <div class="card bg-base-100 shadow-md border border-base-300 card-hover">
                    <figure class="px-6 pt-6 pb-2">
                        <div class="w-full aspect-[4/3] bg-gradient-to-br from-primary/20 to-secondary/20 rounded-xl flex items-center justify-center relative overflow-hidden">
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-24 w-24 text-primary/40 absolute" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M6.267 3.455a3.066 3.066 0 001.745-.723 3.066 3.066 0 013.976 0 3.066 3.066 0 001.745.723 3.066 3.066 0 012.812 2.812c.051.643.304 1.254.723 1.745a3.066 3.066 0 010 3.976 3.066 3.066 0 00-.723 1.745 3.066 3.066 0 01-2.812 2.812 3.066 3.066 0 00-1.745.723 3.066 3.066 0 01-3.976 0 3.066 3.066 0 00-1.745-.723 3.066 3.066 0 01-2.812-2.812 3.066 3.066 0 00-.723-1.745 3.066 3.066 0 010-3.976 3.066 3.066 0 00.723-1.745 3.066 3.066 0 012.812-2.812zm7.44 5.252a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" /></svg>
                        </div>
                    </figure>
                    <div class="card-body px-6 pt-4 pb-6">
                        <div class="flex justify-between items-start mb-2">
                            <span class="badge badge-accent badge-sm font-bold uppercase">{riwayat.Room?.type || 'PELATIHAN'}</span>
                            <span class="text-xs font-mono font-bold text-base-content/50">Skor: {riwayat.total_score.toFixed(0)}</span>
                        </div>
                        <h2 class="card-title text-lg leading-snug mb-1">{riwayat.Room?.title}</h2>
                        <p class="text-sm text-base-content/70">Diselesaikan pada: {formatTanggal(riwayat.updated_at || riwayat.created_at)}</p>
                        
                        <div class="card-actions justify-end mt-4">
                            <button onclick={() => goto(`/sertifikat/${riwayat.Room?.type}/${riwayat.room_id}`)} class="btn btn-primary btn-sm w-full">Lihat Sertifikat</button>
                        </div>
                    </div>
                </div>
            {/each}
        </div>
    {/if}
</div>
