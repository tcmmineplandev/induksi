<script lang="ts">
    import { onMount } from 'svelte';
    import { goto } from '$app/navigation';
    import { page } from '$app/stores';
    import { authStore } from '$lib/stores/auth.svelte';

    const API_URL = 'http://172.26.200.91:8090/api';
    const roomId = $page.params.id; 

    let activeMateri = $state<any>(null);
    let sequence = $state<any[]>([]);
    let currentSlide = $state(0);

    let jawabanPeserta = $state<Record<number, string>>({}); 
    let isSubmitting = $state(false);

    let time = $state(0);
    let duration = $state(0);
    let paused = $state(true);
    let showControls = $state(true);
    let showControlsTimeout: any;
    let lastMouseDown = $state<Date | null>(null);

    onMount(() => {
        if (!authStore.isLoggedIn) goto('/login');
        else if (!roomId) goto('/dashboard');
        else loadRoomContent(); 
    });

    async function loadRoomContent() {
        try {
            const res = await fetch(`${API_URL}/participant/rooms/${roomId}`, {
                headers: { 'Authorization': `Bearer ${authStore.token}` }
            });
            const json = await res.json();
            
            if (json.success) {
                activeMateri = json.data.room;
                
                // RAKIT SLIDE BERDASARKAN URUTAN DARI BACKEND
                let buildSeq: any[] = [];
                if (json.data.segments) {
                    json.data.segments.forEach((s: any) => {
                        buildSeq[s.order_index] = { type: 'video', url: s.video_url };
                    });
                }
                if (json.data.questions) {
                    json.data.questions.forEach((q: any) => {
                        buildSeq[q.order_index] = { type: 'question', data: q };
                    });
                }
                sequence = buildSeq.filter(s => s !== undefined);

            } else {
                alert(json.error); goto('/dashboard');
            }
        } catch (err) { alert("Koneksi gagal saat memuat materi."); goto('/dashboard'); }
    }

    function pilihJawaban(pilihan: string, soalId: number) {
        jawabanPeserta[soalId] = pilihan;
    }

    function handleNext() {
        if (currentSlide < sequence.length - 1) {
            currentSlide += 1;
            if(sequence[currentSlide].type === 'video') resetVideoState();
        } else {
            selesaikanUjian();
        }
    }

    async function selesaikanUjian() {
    const totalSoal = sequence.filter(s => s.type === 'question').length;
    if (Object.keys(jawabanPeserta).length < totalSoal) {
        const konfirmasi = confirm("Masih ada soal yang belum dijawab. Yakin ingin mengakhiri pelatihan?");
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
                `Pelatihan selesai!\n\nSkor Anda: ${hasil.total_score.toFixed(0)}\n` +
                `Status: ${hasil.is_passed ? 'LULUS ✅' : 'TIDAK LULUS ❌'}\n` +
                `Jawaban benar: ${hasil.correct_count} dari ${hasil.total_question}`
            );
            goto('/dashboard');
        } else {
            alert("Gagal: " + json.error);
        }
    } catch (err) { alert("Terjadi kesalahan saat menyimpan hasil."); }
    finally { isSubmitting = false; }
}

    function resetVideoState() { time = 0; duration = 0; paused = true; }
    function handleMove(e: any) { clearTimeout(showControlsTimeout); showControlsTimeout = setTimeout(() => (showControls = false), 2500); showControls = true; if (!duration) return; if (e.type !== 'touchmove' && !(e.buttons & 1)) return; const clientX = e.type === 'touchmove' ? e.touches[0].clientX : e.clientX; const { left, right } = e.currentTarget.getBoundingClientRect(); time = (duration * (clientX - left)) / (right - left); }
    function handleMousedown() { lastMouseDown = new Date(); }
    function handleMouseup(e: any) { if (lastMouseDown && (new Date().getTime() - lastMouseDown.getTime() < 300)) { if (paused) e.currentTarget.play(); else e.currentTarget.pause(); } }
    function formatTime(seconds: number) { if (isNaN(seconds)) return '0:00'; const m = Math.floor(seconds / 60); let s: any = Math.floor(seconds % 60); if (s < 10) s = '0' + s; return `${m}:${s}`; }
</script>

<svelte:head>
    <title>{activeMateri?.title || 'Sesi Refreshment'} — K3 Tambang</title>
</svelte:head>

<div class="min-h-screen bg-base-200 flex flex-col pb-20">
    
    <div class="navbar bg-base-100 shadow-sm px-4 lg:px-8 justify-between sticky top-0 z-50">
        <div class="flex items-center gap-3">
            <button onclick={() => goto('/dashboard')} class="btn btn-ghost btn-circle btn-sm">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 19l-7-7m0 0l7-7m-7 7h18" /></svg>
            </button>
            <div>
                <div class="font-bold text-lg leading-tight">{activeMateri?.title || 'Memuat...'}</div>
                <div class="text-xs opacity-70">Progress {currentSlide + 1} / {sequence.length || 0}</div>
            </div>
        </div>
        
        <div class="flex items-center gap-2 font-mono text-lg font-bold text-secondary bg-secondary/10 px-4 py-2 rounded-box">
            <span>Refreshment</span>
        </div>
    </div>

    <main class="flex-grow flex flex-col items-center justify-start p-4 sm:p-6 lg:p-8 mt-4 w-full max-w-5xl mx-auto gap-6">
        
        {#if sequence.length === 0}
            <div class="flex justify-center mt-20"><span class="loading loading-spinner loading-lg text-primary"></span></div>
        {:else}

            <div class="card w-full max-w-4xl bg-base-100 shadow-xl border border-base-300 overflow-hidden">
                <progress class="progress progress-primary w-full h-1.5 rounded-none" value={currentSlide + 1} max={sequence.length}></progress>
                
                <div class="card-body p-6 sm:p-10">
                    
                    {#if sequence[currentSlide].type === 'video'}
                        <h2 class="text-xl font-bold mb-6 text-center">Silakan tonton materi video berikut</h2>
                        <div class="relative flex flex-col items-center justify-center w-full bg-black rounded-xl overflow-hidden shadow-2xl aspect-video mb-8">
                            <video 
                                src={sequence[currentSlide].url} 
                                onmousemove={handleMove}
                                ontouchmove={e => { e.preventDefault(); handleMove(e); }}
                                onmousedown={handleMousedown}
                                onmouseup={handleMouseup}
                                bind:currentTime={time}
                                bind:duration
                                bind:paused
                                class="w-full h-full object-contain cursor-pointer">
                            </video>

                            <div class="absolute top-0 left-0 w-full transition-opacity duration-700 bg-gradient-to-b from-black/80 to-transparent pointer-events-none" style="opacity: {duration && showControls ? 1 : 0}">
                                <progress class="custom-progress" value={time / duration || 0}></progress>
                                <div class="flex w-full justify-between px-4 py-3">
                                    <span class="font-mono text-white text-lg drop-shadow-md w-16">{formatTime(time)}</span>
                                    <span class="text-white/80 text-sm drop-shadow-md pt-1">Klik layar untuk {paused ? 'putar' : 'jeda'} / Geser navigasi</span>
                                    <span class="font-mono text-white text-lg drop-shadow-md text-right w-16">{formatTime(duration)}</span>
                                </div>
                            </div>
                        </div>

                    {:else}
                        <h2 class="text-xl sm:text-2xl font-bold mb-10 leading-relaxed">
                            {sequence[currentSlide].data.question_text}
                        </h2>

                        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                            {#each ['A', 'B', 'C', 'D', 'E'] as opt}
                                {#if sequence[currentSlide].data[`choice_${opt.toLowerCase()}`]}
                                    <button 
                                        onclick={() => pilihJawaban(opt, sequence[currentSlide].data.id)} 
                                        class="card min-h-[70px] p-4 flex flex-row items-center gap-4 transition-all border-2 cursor-pointer
                                        {jawabanPeserta[sequence[currentSlide].data.id] === opt 
                                            ? 'bg-primary border-primary text-primary-content shadow-lg scale-[1.02]' 
                                            : 'bg-base-200 border-base-300 hover:border-primary'}">
                                        
                                        <span class="btn btn-sm btn-circle {jawabanPeserta[sequence[currentSlide].data.id] === opt ? 'btn-ghost text-white' : 'btn-primary'} font-black shrink-0">
                                            {opt}
                                        </span>
                                        <span class="text-left font-medium leading-tight">
                                            {sequence[currentSlide].data[`choice_${opt.toLowerCase()}`]}
                                        </span>
                                    </button>
                                {/if}
                            {/each}
                        </div>
                    {/if}

                    <div class="divider mt-10 mb-6"></div>

                    <div class="flex justify-between items-center">
                        <button class="btn btn-outline" disabled={currentSlide === 0} onclick={() => { currentSlide -= 1; if(sequence[currentSlide].type === 'video') resetVideoState(); }}>Kembali</button>
                        
                        <button class="btn btn-primary shadow-lg" disabled={isSubmitting || (sequence[currentSlide].type === 'question' && !jawabanPeserta[sequence[currentSlide].data.id])} onclick={handleNext}>
                            {#if isSubmitting}
                                <span class="loading loading-spinner"></span>
                            {:else}
                                {currentSlide === sequence.length - 1 ? 'Selesai & Kumpulkan' : 'Selanjutnya ➔'}
                            {/if}
                        </button>
                    </div>
                </div>
            </div>
        {/if}
    </main>
</div>

<style>
    .custom-progress { display: block; width: 100%; height: 8px; -webkit-appearance: none; appearance: none; pointer-events: auto; cursor: pointer; }
    .custom-progress::-webkit-progress-bar { background-color: rgba(0, 0, 0, 0.4); }
    .custom-progress::-webkit-progress-value { background-color: var(--color-primary, #4f46e5); }
</style>