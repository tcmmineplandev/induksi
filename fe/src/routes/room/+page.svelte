<script lang="ts">
    import { onMount } from 'svelte';
    import { goto } from '$app/navigation';
    import { page } from '$app/stores';
    import { authStore } from '$lib/stores/auth.svelte';
    import { PUBLIC_API_URL } from '$env/static/public';
    import { showAppModal, showAppConfirm } from '$lib/stores/modal.svelte';
    import { ArrowLeft } from 'lucide-svelte';
    import { sesiHabis } from '$lib/session';

    const API_URL = PUBLIC_API_URL;
    let roomId = $state<string | null>(null);

    // --- STATE DARI DATABASE ---
    let activeMateri = $state<any>(null);
    let totalSoal = $state<any[]>([]);
    // Dibedakan dari `activeMateri` supaya modul tanpa soal / gagal dimuat
    // tidak berakhir sebagai spinner yang berputar selamanya.
    let isLoadingContent = $state(true);
    let videoSrc = $state('');

    // --- STATE UJIAN ---
    let currentQuestion = $state(1); 
    let jawabanPeserta = $state<Record<number, string>>({}); 
    let isSubmitting = $state(false);

    onMount(() => {
        roomId = $page.url.searchParams.get('id');
        
        if (!authStore.isLoggedIn) {
            goto('/login');
        } else if (!roomId) {
            goto('/dashboard');
        } else {
            loadRoomContent(); 
        }
    });

    async function loadRoomContent() {
        try {
            const res = await fetch(`${API_URL}/participant/rooms/${roomId}`, {
                headers: { 'Authorization': `Bearer ${authStore.token}` }
            });
            if (sesiHabis(res.status)) return;
            const json = await res.json();
            
            if (json.success) {
                activeMateri = json.data.room;
                videoSrc = json.data.video_url || '';
                totalSoal = json.data.questions || [];
            } else {
                showAppModal("Error", json.error);
                goto('/dashboard');
            }
        } catch (err) {
            showAppModal("Error", "Koneksi gagal saat memuat materi.");
            goto('/dashboard');
        } finally {
            isLoadingContent = false;
        }
    }

    function pilihJawaban(pilihan: string) {
        jawabanPeserta[currentQuestion] = pilihan;
    }

    function handleNext() {
        if (currentQuestion < totalSoal.length) {
            currentQuestion += 1;
        } else {
            selesaikanUjian();
        }
    }

    async function selesaikanUjian() {
        if (Object.keys(jawabanPeserta).length < totalSoal.length) {
            const konfirmasi = await showAppConfirm("Konfirmasi", "Masih ada soal yang belum dijawab. Yakin ingin mengakhiri ujian?");
            if (!konfirmasi) return;
        }

        isSubmitting = true;
        try {
            const res = await fetch(`${API_URL}/participant/rooms/${roomId}/submit`, {
                method: 'POST',
                headers: { 'Authorization': `Bearer ${authStore.token}` }
            });
            
            if (sesiHabis(res.status)) return;
            const json = await res.json();
            if (json.success) {
                showAppModal("Sukses", "Selamat! Anda telah menyelesaikan ujian ini.");
                goto('/dashboard');
            }
        } catch (err) {
            showAppModal("Error", "Terjadi kesalahan saat menyimpan hasil.");
        } finally {
            isSubmitting = false;
        }
    }
</script>

<svelte:head>
    <title>{activeMateri?.title || 'Sesi Ujian'} — Training App</title>
</svelte:head>

<div class="min-h-screen bg-base-200 flex flex-col pb-20">
    
    <div class="navbar bg-base-100 shadow-sm px-4 lg:px-8 justify-between sticky top-0 z-50">
        <div class="flex items-center gap-3">
            <button onclick={() => goto('/dashboard')} class="btn btn-ghost btn-circle btn-sm">
                <ArrowLeft class="h-5 w-5" />
            </button>
            <div>
                <div class="font-bold text-lg leading-tight">{activeMateri?.title || 'Memuat...'}</div>
                <div class="text-xs opacity-70">Soal {currentQuestion} dari {totalSoal.length || 0}</div>
            </div>
        </div>
        
        <div class="flex items-center gap-2 font-mono text-lg font-bold text-error bg-error/10 px-4 py-2 rounded-box">
            <span>45:00</span>
        </div>
    </div>

    <main class="flex-grow flex flex-col items-center justify-start p-4 sm:p-6 lg:p-8 mt-4 w-full max-w-5xl mx-auto gap-6">
        
        {#if isLoadingContent}
            <div class="flex justify-center mt-20"><span class="loading loading-spinner loading-lg text-primary"></span></div>
        {:else if !activeMateri || totalSoal.length === 0}
            <div class="w-full max-w-2xl mt-20 mx-auto text-center bg-base-100 border border-base-300 rounded-box p-10 shadow-sm">
                <h2 class="text-2xl font-bold mb-3">Materi belum siap</h2>
                <p class="text-base-content/70 mb-6">
                    {activeMateri ? 'Admin belum menambahkan soal pada modul ini.' : 'Materi tidak ditemukan atau Anda tidak memiliki akses.'}
                </p>
                <button class="btn btn-primary" onclick={() => goto('/dashboard')}>Kembali ke Dasbor</button>
            </div>
        {:else}

            {#if activeMateri.type === 'refreshment' && videoSrc}
                <div class="card bg-black shadow-xl rounded-box overflow-hidden border border-base-300 w-full max-w-4xl">
                    <video controls src={videoSrc} class="w-full max-h-[400px] object-contain"></video>
                </div>
            {/if}

            <div class="card w-full max-w-4xl bg-base-100 shadow-xl border border-base-300">
                <progress class="progress progress-primary w-full h-1.5 rounded-t-2xl rounded-b-none" value={currentQuestion} max={totalSoal.length}></progress>
                
                <div class="card-body p-6 sm:p-10">
                    <h2 class="text-xl sm:text-2xl font-bold mb-10 leading-relaxed">
                        {totalSoal[currentQuestion - 1]?.question_text}
                    </h2>

                    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                        {#each ['A', 'B', 'C', 'D', 'E'] as opt}
                            {#if totalSoal[currentQuestion - 1]?.[`choice_${opt.toLowerCase()}`]}
                                <button 
                                    onclick={() => pilihJawaban(opt)} 
                                    class="card min-h-[70px] p-4 flex flex-row items-center gap-4 transition-all border-2 cursor-pointer
                                    {jawabanPeserta[currentQuestion] === opt 
                                        ? 'bg-primary border-primary text-primary-content shadow-lg scale-[1.02]' 
                                        : 'bg-base-200 border-base-300 hover:border-primary'}">
                                    
                                    <span class="btn btn-sm btn-circle {jawabanPeserta[currentQuestion] === opt ? 'btn-ghost text-white' : 'btn-primary'} font-black shrink-0">
                                        {opt}
                                    </span>
                                    <span class="text-left font-medium leading-tight">
                                        {totalSoal[currentQuestion - 1]?.[`choice_${opt.toLowerCase()}`]}
                                    </span>
                                </button>
                            {/if}
                        {/each}
                    </div>

                    <div class="divider mt-10 mb-6"></div>

                    <div class="flex justify-between items-center">
                        <button class="btn btn-outline" disabled={currentQuestion === 1} onclick={() => currentQuestion -= 1}>Sebelumnya</button>
                        <button class="btn btn-primary shadow-lg" disabled={!jawabanPeserta[currentQuestion] || isSubmitting} onclick={handleNext}>
                            {#if isSubmitting}
                                <span class="loading loading-spinner"></span>
                            {:else}
                                {currentQuestion === totalSoal.length ? 'Selesai & Kumpulkan' : 'Selanjutnya'}
                            {/if}
                        </button>
                    </div>
                </div>
            </div>
        {/if}
    </main>
</div>