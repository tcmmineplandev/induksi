<script lang="ts">
    import { onMount, onDestroy } from 'svelte';
    import { goto } from '$app/navigation';
    import { page } from '$app/stores';
    import { authStore } from '$lib/stores/auth.svelte';
    import { PUBLIC_API_URL } from '$env/static/public';
    import { showAppModal, showAppConfirm } from '$lib/stores/modal.svelte';
    import { driver } from 'driver.js';
    import 'driver.js/dist/driver.css';
    import { sesiHabis } from '$lib/session';

    const API_URL = PUBLIC_API_URL;
    const roomId = $page.params.id; 

    let activeMateri = $state<any>(null);
    // Dibedakan dari `activeMateri` supaya modul tanpa video/soal atau yang gagal
    // dimuat tidak berakhir sebagai spinner yang berputar selamanya.
    let isLoadingContent = $state(true);
    let sequence = $state<any[]>([]);
    let currentSlide = $state(0);

    let jawabanPeserta = $state<Record<number, string>>({}); 
    let isSubmitting = $state(false);

    let time = $state(0);
    let duration = $state(0);
    let maxTimeWatched = $state(0);
    let paused = $state(true);
    let showControls = $state(true);
    let showControlsTimeout: any;
    let lastMouseDown = $state<Date | null>(null);

    let toastMessage = $state('');
    let toastTimeout: any;

    let timeRemaining = $state(0);
    let timerInterval: any;
    let isTimerActive = $state(false);

    function startTimer(minutes: number) {
        clearInterval(timerInterval);
        timeRemaining = (minutes || 1) * 60;
        isTimerActive = true;
        timerInterval = setInterval(() => {
            if (timeRemaining > 0) {
                timeRemaining--;
            } else {
                clearInterval(timerInterval);
                isTimerActive = false;
                if (sequence[currentSlide].type === 'question') {
                    saveProgress();
                }
                handleNext();
            }
        }, 1000);
    }

    onDestroy(() => {
        clearInterval(timerInterval);
    });

    function getMaxAllowed(question: any) {
        if (question.question_type === 'essay') return 1;
        return question.max_allowed || 1;
    }

    function showQuestionToast(question: any) {
        clearTimeout(toastTimeout);
        if (question.question_type === 'essay') {
            toastMessage = "Isi jawaban yang sesuai dengan soal.";
        } else {
            const max = getMaxAllowed(question);
            if (max === 1) {
                toastMessage = "Pilih jawaban yang paling benar.";
            } else {
                toastMessage = `Pilih ${max} jawaban yang menurut Anda paling benar.`;
            }
        }
        toastTimeout = setTimeout(() => { toastMessage = ''; }, 4000);
    }

    let lastSlideIndex = $state(-1);
    let isTourInitialized = false;
    $effect(() => {
        if (sequence.length > 0 && currentSlide !== lastSlideIndex) {
            lastSlideIndex = currentSlide;
            const currentObj = sequence[currentSlide];
            if (currentObj && currentObj.type === 'question') {
                showQuestionToast(currentObj.data);
                startTimer(currentObj.data.time_limit || 1);
                clearInterval(timerInterval);
                isTimerActive = false;
            }

            const hasSeenRoomTour = localStorage.getItem('hasSeenRoomTour');
            if (!hasSeenRoomTour && !isTourInitialized) {
                isTourInitialized = true;
                setTimeout(() => {
                    const driverObj = driver({
                        showProgress: true,
                        nextBtnText: 'Lanjut &rarr;',
                        prevBtnText: '&larr; Kembali',
                        doneBtnText: 'Mengerti',
                        steps: [
                            {
                                element: '#tour-soal-area',
                                popover: { title: 'Materi & Soal', description: 'Tonton video sampai selesai atau jawab soal yang diberikan pada slide ini.', side: 'top', align: 'start' }
                            },
                            {
                                element: '#tour-next-btn',
                                popover: { title: 'Lanjut & Selesai', description: 'Klik tombol ini untuk berpindah slide berikutnya jika materi ini sudah Anda pahami.', side: 'top', align: 'end' }
                            }
                        ],
                        onDestroyStarted: () => {
                            driverObj.destroy();
                            localStorage.setItem('hasSeenRoomTour', 'true');
                        }
                    });
                    driverObj.drive();
                }, 1000);
            }
        }
    });

    $effect(() => {
        // Anti-skip logic: prevent jumping forward more than 2 seconds
        if (time - maxTimeWatched > 2) {
            time = maxTimeWatched;
        } else if (time > maxTimeWatched) {
            maxTimeWatched = time;
        }
    });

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
            if (sesiHabis(res.status)) return;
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
                showAppModal("Error", json.error); goto('/dashboard');
            }
        } catch (err) {
            showAppModal("Error", "Koneksi gagal saat memuat materi."); goto('/dashboard');
        } finally {
            isLoadingContent = false;
        }
    }

    function pilihJawaban(pilihan: string, soalId: number) {
        const question = sequence.find((s: any) => s.type === 'question' && s.data.id === soalId)?.data;
        if (!question) return;

        let existing = jawabanPeserta[soalId] || '';
        const maxAllowed = getMaxAllowed(question);
        
        if (question.question_type === 'essay') {
            jawabanPeserta[soalId] = pilihan;
        } else {
            let arr = existing ? existing.split(',') : [];
            if (arr.includes(pilihan)) {
                arr = arr.filter((p: string) => p !== pilihan);
            } else {
                if (maxAllowed === 1) {
                    arr = [pilihan];
                } else {
                    if (arr.length < maxAllowed) {
                        arr.push(pilihan);
                        arr.sort();
                    } else {
                        toastMessage = `Anda hanya dapat memilih maksimal ${maxAllowed} jawaban!`;
                        clearTimeout(toastTimeout);
                        toastTimeout = setTimeout(() => { toastMessage = ''; }, 3000);
                        return;
                    }
                }
            }
            jawabanPeserta[soalId] = arr.join(',');
        }
        saveProgress();
    }

    function saveProgress() {
        fetch(`${API_URL}/participant/rooms/${roomId}/save-progress`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${authStore.token}`
            },
            body: JSON.stringify({ answers: jawabanPeserta })
        })
            // Autosave berjalan di latar belakang. Kalau tokennya sudah kedaluwarsa,
            // peserta harus tahu sekarang juga -- kalau didiamkan, ia terus menjawab
            // soal yang jawabannya tidak lagi tersimpan dan baru ditendang saat submit.
            .then((res) => sesiHabis(res.status))
            .catch(err => console.error('Failed to autosave progress:', err));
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
        const konfirmasi = await showAppConfirm("Konfirmasi", "Masih ada soal yang belum dijawab. Yakin ingin mengakhiri pelatihan?");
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

        if (sesiHabis(res.status)) return;
        const json = await res.json();
        if (json.success) {
            const hasil = json.data;
            showAppModal("Hasil Pelatihan",
                `Pelatihan selesai!\n\nSkor Anda: ${hasil.total_score.toFixed(0)}\n` +
                `Status: ${hasil.is_passed ? 'LULUS ✅' : 'TIDAK LULUS ❌'}\n` +
                `Jawaban benar: ${hasil.correct_count} dari ${hasil.total_question}`
            );
            goto('/dashboard');
        } else {
            showAppModal("Error", "Gagal: " + json.error);
        }
    } catch (err) { showAppModal("Error", "Terjadi kesalahan saat menyimpan hasil."); }
    finally { isSubmitting = false; }
}

    function resetVideoState() { time = 0; duration = 0; maxTimeWatched = 0; paused = true; }
    function handleMove(e: any) { clearTimeout(showControlsTimeout); showControlsTimeout = setTimeout(() => (showControls = false), 2500); showControls = true; }
    function handleMousedown() { lastMouseDown = new Date(); }
    function handleMouseup(e: any) { if (lastMouseDown && (new Date().getTime() - lastMouseDown.getTime() < 300)) { if (paused) e.currentTarget.play(); else e.currentTarget.pause(); } }
    function formatTime(seconds: number) { if (isNaN(seconds)) return '0:00'; const m = Math.floor(seconds / 60); let s: any = Math.floor(seconds % 60); if (s < 10) s = '0' + s; return `${m}:${s}`; }
</script>

<svelte:head>
    <title>{activeMateri?.title || 'Sesi Induksi Karyawan'} — K3 Tambang</title>
</svelte:head>

<div class="min-h-screen bg-base-200 flex flex-col pb-20 relative">
    
    <div class="bg-base-100 shadow-sm px-4 lg:px-8 py-4 flex justify-between items-center rounded-b-xl mb-4 relative z-10">
        <div class="flex items-center gap-2 font-mono text-lg font-bold {isTimerActive ? 'text-error bg-error/10 border border-error/20 shadow-sm' : 'text-secondary bg-secondary/10'} px-4 py-2 rounded-box">
            {#if isTimerActive}
                <div class="flex flex-col items-center">
                    <span class="countdown font-mono text-xl sm:text-2xl font-bold">
                        <span style="--value:{Math.floor(timeRemaining / 60)};" aria-live="polite"></span>
                    </span>
                    <span class="text-[10px] font-bold uppercase">Menit</span>
                </div>
                <div class="text-xl font-bold animate-pulse">:</div>
                <div class="flex flex-col items-center">
                    <span class="countdown font-mono text-xl sm:text-2xl font-bold">
                        <span style="--value:{timeRemaining % 60};" aria-live="polite"></span>
                    </span>
                    <span class="text-[10px] font-bold uppercase">Detik</span>
                </div>
            {:else}
                <span>Induksi Karyawan</span>
            {/if}
        </div>

        <div class="flex items-center gap-3 text-right">
            <div>
                <div class="font-bold text-lg leading-tight">{activeMateri?.title || 'Memuat...'}</div>
                <div class="text-xs opacity-70">Progress {currentSlide + 1} / {sequence.length || 0}</div>
            </div>
        </div>
    </div>

    <main class="flex-grow flex flex-col items-center justify-start p-4 sm:p-6 lg:p-8 mt-4 w-full max-w-5xl mx-auto gap-6 relative">
        
        {#if toastMessage}
            <div class="w-full flex justify-center mb-[-0.5rem] relative z-20">
                <div class="alert alert-info shadow-xl border border-info-content/20 flex gap-3 text-white animate-bounce rounded-full px-6 w-auto">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" /></svg>
                    <span class="font-bold text-sm sm:text-base whitespace-nowrap">{toastMessage}</span>
                </div>
            </div>
        {/if}

        {#if isLoadingContent}
            <div class="flex justify-center mt-20"><span class="loading loading-spinner loading-lg text-primary"></span></div>
        {:else if !activeMateri || sequence.length === 0}
            <div class="w-full max-w-2xl mt-20 mx-auto text-center bg-base-100 border border-base-300 rounded-box p-10 shadow-sm">
                <h2 class="text-2xl font-bold mb-3">Materi belum siap</h2>
                <p class="text-base-content/70 mb-6">
                    {activeMateri ? 'Admin belum menambahkan video atau soal pada modul ini.' : 'Materi tidak ditemukan atau Anda tidak memiliki akses.'}
                </p>
                <button class="btn btn-primary" onclick={() => goto('/dashboard')}>Kembali ke Dasbor</button>
            </div>
        {:else}

            <div class="card w-full max-w-4xl bg-base-100 shadow-xl border border-base-300">
                <progress class="progress progress-primary w-full h-1.5 rounded-t-2xl rounded-b-none" value={currentSlide + 1} max={sequence.length}></progress>
                
                <div class="card-body p-6 sm:p-10" id="tour-soal-area">
                    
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

                    {#if sequence[currentSlide].data.question_type === 'essay'}
                        <div class="w-full">
                            <textarea 
                                bind:value={jawabanPeserta[sequence[currentSlide].data.id]} 
                                oninput={saveProgress} 
                                class="textarea textarea-bordered w-full h-48 text-lg bg-base-200 focus:bg-base-100 transition-colors" 
                                placeholder="Ketik jawaban Anda di sini..."
                            ></textarea>
                        </div>
                    {:else}
                        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                            {#each ['A', 'B', 'C', 'D', 'E'] as opt}
                                {#if sequence[currentSlide].data[`choice_${opt.toLowerCase()}`]}
                                    <button 
                                        onclick={() => pilihJawaban(opt, sequence[currentSlide].data.id)} 
                                        class="card min-h-[70px] p-4 flex flex-row items-center gap-4 transition-all border-2 cursor-pointer
                                        {(jawabanPeserta[sequence[currentSlide].data.id] || '').includes(opt) 
                                            ? 'bg-primary border-primary text-primary-content shadow-lg scale-[1.02]' 
                                            : 'bg-base-200 border-base-300 hover:border-primary'}">
                                        
                                        <span class="btn btn-sm btn-circle {(jawabanPeserta[sequence[currentSlide].data.id] || '').includes(opt) ? 'btn-ghost text-white' : 'btn-primary'} font-black shrink-0">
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
                    {/if}

                    <div class="card-actions justify-between mt-8 items-center">
                        <button class="btn btn-ghost" disabled={currentSlide === 0} onclick={() => { currentSlide -= 1; if(sequence[currentSlide].type === 'video') resetVideoState(); }}>
                            Kembali
                        </button>
                        
                        <button id="tour-next-btn" class="btn btn-primary px-8 shadow-md" 
                            disabled={isSubmitting || (sequence[currentSlide].type === 'video' && (duration === 0 || maxTimeWatched < duration - 1)) || (sequence[currentSlide].type === 'question' && !jawabanPeserta[sequence[currentSlide].data.id])}
                            onclick={handleNext}>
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