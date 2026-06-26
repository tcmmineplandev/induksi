<script lang="ts">
    import { onMount } from 'svelte';
    import { goto } from '$app/navigation';
    import { page } from '$app/stores';
    import { authStore } from '$lib/stores/auth.svelte';

    const API_URL = 'http://172.26.200.91:8090/api';
    const roomId = $page.params.id; 

    let activeMateri = $state<any>(null);
    let totalSoal = $state<any[]>([]);

    let currentQuestion = $state(1); 
    // Key sekarang adalah ID SOAL (dari database), bukan nomor urut tampilan,
    // karena backend mencocokkan jawaban berdasarkan question_id.
    let jawabanPeserta = $state<Record<number, string>>({}); 
    let isSubmitting = $state(false);

    onMount(() => {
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
            const json = await res.json();
            
            if (json.success) {
                activeMateri = json.data.room;
                totalSoal = json.data.questions || [];
            } else {
                alert(json.error);
                goto('/dashboard');
            }
        } catch (err) {
            alert("Koneksi gagal saat memuat materi.");
            goto('/dashboard');
        }
    }

    function pilihJawaban(pilihan: string) {
        const questionId = totalSoal[currentQuestion - 1]?.id;
        if (questionId === undefined) return;
        jawabanPeserta[questionId] = pilihan;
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
            const konfirmasi = confirm("Masih ada soal yang belum dijawab. Yakin ingin mengakhiri ujian?");
            if (!konfirmasi) return;
        }

        isSubmitting = true;
        try {
            const res = await fetch(`${API_URL}/participant/rooms/${roomId}/submit`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${authStore.token}`
                },
                body: JSON.stringify({ answers: jawabanPeserta })
            });
            
            const json = await res.json();
            if (json.success) {
                const hasil = json.data;
                alert(
                    `Ujian selesai!\n\n` +
                    `Skor Anda: ${hasil.total_score.toFixed(0)}\n` +
                    `Status: ${hasil.is_passed ? 'LULUS ✅' : 'TIDAK LULUS ❌'}\n` +
                    `Jawaban benar: ${hasil.correct_count} dari ${hasil.total_question}`
                );
                goto('/dashboard');
            } else {
                alert("Gagal: " + json.error);
            }
        } catch (err) {
            alert("Terjadi kesalahan saat menyimpan hasil.");
        } finally {
            isSubmitting = false;
        }
    }
</script>

<svelte:head>
    <title>{activeMateri?.title || 'Sesi Ujian'} — Induksi K3</title>
</svelte:head>

<div class="min-h-screen bg-base-200 flex flex-col pb-20">
    
    <div class="navbar bg-base-100 shadow-sm px-4 lg:px-8 justify-between sticky top-0 z-50">
        <div class="flex items-center gap-3">
            <button onclick={() => goto('/dashboard')} class="btn btn-ghost btn-circle btn-sm">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 19l-7-7m0 0l7-7m-7 7h18" /></svg>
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
        
        {#if !activeMateri || totalSoal.length === 0}
            <div class="flex justify-center mt-20"><span class="loading loading-spinner loading-lg text-primary"></span></div>
        {:else}

            <div class="card w-full max-w-4xl bg-base-100 shadow-xl border border-base-300">
                <progress class="progress progress-primary w-full h-1.5 rounded-t-2xl rounded-b-none" value={currentQuestion} max={totalSoal.length}></progress>
                
                <div class="card-body p-6 sm:p-10">
                    
                    {#if totalSoal[currentQuestion - 1]?.image_url}
                        <div class="w-full flex justify-center mb-8">
                            <img 
                                src={totalSoal[currentQuestion - 1].image_url} 
                                alt="Gambar Pendukung Soal" 
                                class="max-w-full max-h-80 object-contain rounded-xl border border-base-300 shadow-sm bg-base-200" 
                            />
                        </div>
                    {/if}

                    <h2 class="text-xl sm:text-2xl font-bold mb-10 leading-relaxed text-center sm:text-left">
                        {totalSoal[currentQuestion - 1]?.question_text}
                    </h2>

                    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                        {#each ['A', 'B', 'C', 'D', 'E'] as opt}
                            {#if totalSoal[currentQuestion - 1]?.[`choice_${opt.toLowerCase()}`]}
                                <button 
                                    onclick={() => pilihJawaban(opt)} 
                                    class="card min-h-[70px] p-4 flex flex-row items-center gap-4 transition-all border-2 cursor-pointer
                                    {jawabanPeserta[totalSoal[currentQuestion - 1]?.id] === opt 
                                        ? 'bg-primary border-primary text-primary-content shadow-lg scale-[1.02]' 
                                        : 'bg-base-200 border-base-300 hover:border-primary'}">
                                    
                                    <span class="btn btn-sm btn-circle {jawabanPeserta[totalSoal[currentQuestion - 1]?.id] === opt ? 'btn-ghost text-white' : 'btn-primary'} font-black shrink-0">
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
                        <button class="btn btn-primary shadow-lg" disabled={!jawabanPeserta[totalSoal[currentQuestion - 1]?.id] || isSubmitting} onclick={handleNext}>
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