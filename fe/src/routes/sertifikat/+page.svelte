<script lang="ts">
    import { onMount } from 'svelte';
    import { goto } from '$app/navigation';
    import { authStore } from '$lib/stores/auth.svelte';
    import { PUBLIC_API_URL } from '$env/static/public';
    import { showAppModal } from '$lib/stores/modal.svelte';
    import { ArrowLeft, FileText, BadgeCheck } from 'lucide-svelte';
    import { sesiHabis } from '$lib/session';

    const API_URL = PUBLIC_API_URL;
    let riwayatLulus = $state<any[]>([]);
    let isLoading = $state(true);

    async function loadRiwayat() {
        try {
            const res = await fetch(`${API_URL}/participant/rooms`, {
                headers: { 'Authorization': `Bearer ${authStore.token}` }
            });
            if (sesiHabis(res.status)) return;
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
                    <ArrowLeft class="h-6 w-6" />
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
                <FileText class="h-12 w-12 text-base-content/30" />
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
                            <BadgeCheck class="h-24 w-24 text-primary/40 absolute" />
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
