<script lang="ts">
    import { onMount, onDestroy } from 'svelte';
    import { goto } from '$app/navigation';
    import { page } from '$app/stores';
    import { authStore } from '$lib/stores/auth.svelte';
    import { PUBLIC_API_URL } from '$env/static/public';
    import { showAppModal, showAppConfirm } from '$lib/stores/modal.svelte';
    import { driver } from 'driver.js';
    import 'driver.js/dist/driver.css';
    import { gsap } from 'gsap';
    import { ScrollTrigger } from 'gsap/dist/ScrollTrigger';

    if (typeof window !== 'undefined') {
        gsap.registerPlugin(ScrollTrigger);
    }

    const API_URL = PUBLIC_API_URL;
    const roomId = $page.params.id; 

    let activeMateri = $state<any>(null);
    let totalSoal = $state<any[]>([]);

    let currentQuestion = $state(1); 
    let jawabanPeserta = $state<Record<number, string>>({}); 
    let isSubmitting = $state(false);
    
    let toastMessage = $state('');
    let toastTimeout: any;

    let timeRemaining = $state(0);
    let timerInterval: any;

    function startTimer(minutes: number) {
        clearInterval(timerInterval);
        timeRemaining = (minutes || 1) * 60;
        timerInterval = setInterval(() => {
            if (timeRemaining > 0) {
                timeRemaining--;
            } else {
                clearInterval(timerInterval);
                saveProgress();
                handleNext();
            }
        }, 1000);
    }

    onDestroy(() => {
        clearInterval(timerInterval);
        if (typeof window !== 'undefined') {
            ScrollTrigger.getAll().forEach(t => t.kill());
        }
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

    let lastQuestionIndex = $state(-1);
    $effect(() => {
        if (totalSoal.length > 0 && currentQuestion !== lastQuestionIndex) {
            lastQuestionIndex = currentQuestion;
            const currentQ = totalSoal[currentQuestion - 1];
            showQuestionToast(currentQ);
            startTimer(currentQ.time_limit || 1);
        }

        if (totalSoal.length > 0) {
            const hasSeenRoomTour = localStorage.getItem('hasSeenRoomTour');
            if (!hasSeenRoomTour) {
                setTimeout(() => {
                    const driverObj = driver({
                        showProgress: true,
                        nextBtnText: 'Lanjut &rarr;',
                        prevBtnText: '&larr; Kembali',
                        doneBtnText: 'Mengerti',
                        steps: [
                            {
                                element: '#tour-soal-area',
                                popover: { title: 'Mengerjakan Soal', description: 'Silakan baca soal dan pilih jawaban yang paling benar dengan mengklik opsinya.', side: 'top', align: 'start' }
                            },
                            {
                                element: '#tour-next-btn',
                                popover: { title: 'Lanjut & Selesai', description: 'Klik tombol ini untuk melanjutkan ke soal berikutnya, atau mengumpulkan seluruh jawaban jika sudah berada di soal terakhir.', side: 'top', align: 'end' }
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

    // GSAP ScrollTrigger to coordinate scale-down under-stacking and active index updates
    $effect(() => {
        if (totalSoal.length > 0) {
            // Kill existing ScrollTriggers first to avoid duplicates
            ScrollTrigger.getAll().forEach(t => t.kill());

            const cards = document.querySelectorAll('.exam-card');
            cards.forEach((card, idx) => {
                // Pinning / scaling animation
                if (idx < cards.length - 1) {
                    gsap.to(card, {
                        scale: 0.92,
                        opacity: 0.45,
                        scrollTrigger: {
                            trigger: cards[idx + 1],
                            start: "top 260px",
                            end: "top 120px",
                            scrub: true
                        }
                    });
                }
                
                // Track active question index on scroll
                ScrollTrigger.create({
                    trigger: card,
                    start: "top 180px",
                    end: "bottom 180px",
                    onToggle: (self) => {
                        if (self.isActive) {
                            currentQuestion = idx + 1;
                        }
                    }
                });
            });
        }
    });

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
                showAppModal("Error", json.error);
                goto('/dashboard');
            }
        } catch (err) {
            showAppModal("Error", "Koneksi gagal saat memuat materi.");
            goto('/dashboard');
        }
    }

    function pilihJawaban(question: any, pilihan: string) {
        if (!question) return;

        let existing = jawabanPeserta[question.id] || '';
        const maxAllowed = getMaxAllowed(question);
        
        if (question.question_type === 'essay') {
            jawabanPeserta[question.id] = pilihan;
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
            jawabanPeserta[question.id] = arr.join(',');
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
        }).catch(err => console.error('Failed to autosave progress:', err));
    }

    function handleNext() {
        if (currentQuestion < totalSoal.length) {
            currentQuestion += 1;
            const nextEl = document.getElementById(`question-${currentQuestion}`);
            if (nextEl) {
                const headerOffset = 140;
                const elementPosition = nextEl.getBoundingClientRect().top;
                const offsetPosition = elementPosition + window.pageYOffset - headerOffset;
                window.scrollTo({
                    top: offsetPosition,
                    behavior: 'smooth'
                });
            }
        } else {
            selesaikanUjian();
        }
    }

    function handlePrev() {
        if (currentQuestion > 1) {
            currentQuestion -= 1;
            const prevEl = document.getElementById(`question-${currentQuestion}`);
            if (prevEl) {
                const headerOffset = 140;
                const elementPosition = prevEl.getBoundingClientRect().top;
                const offsetPosition = elementPosition + window.pageYOffset - headerOffset;
                window.scrollTo({
                    top: offsetPosition,
                    behavior: 'smooth'
                });
            }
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
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${authStore.token}`
                },
                body: JSON.stringify({ answers: jawabanPeserta })
            });
            
            const json = await res.json();
            if (json.success) {
                const hasil = json.data;
                showAppModal("Hasil Ujian",
                    `Ujian selesai!\n\n` +
                    `Skor Anda: ${hasil.total_score.toFixed(0)}\n` +
                    `Status: ${hasil.is_passed ? 'LULUS ✅' : 'TIDAK LULUS ❌'}\n` +
                    `Jawaban benar: ${hasil.correct_count} dari ${hasil.total_question}`
                );
                goto('/dashboard');
            } else {
                showAppModal("Error", "Gagal: " + json.error);
            }
        } catch (err) {
            showAppModal("Error", "Terjadi kesalahan saat menyimpan hasil.");
        } finally {
            isSubmitting = false;
        }
    }
</script>

<svelte:head>
    <title>{activeMateri?.title || 'Sesi Ujian'} — Induksi K3</title>
</svelte:head>

<div class="min-h-screen bg-base-200 flex flex-col pb-20 relative">
    
    <div class="bg-base-100/90 backdrop-blur-md shadow-md px-4 lg:px-8 py-4 flex justify-between items-center rounded-b-xl mb-4 sticky top-0 z-30 border-b border-base-300/50">
        <div class="flex items-center gap-3">
            <button onclick={() => goto('/dashboard')} class="btn btn-ghost btn-circle btn-sm">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 19l-7-7m0 0l7-7m-7 7h18" /></svg>
            </button>
            <div>
                <div class="font-bold text-lg leading-tight">{activeMateri?.title || 'Memuat...'}</div>
                <div class="text-xs opacity-70">Soal {currentQuestion} dari {totalSoal.length || 0}</div>
            </div>
        </div>
        
        <div class="flex gap-4 items-center bg-error/10 text-error px-4 py-2 rounded-box border border-error/20 shadow-sm">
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
        </div>
    </div>

    <main class="flex-grow flex flex-col items-center justify-start p-4 sm:p-6 lg:p-8 mt-4 w-full max-w-5xl mx-auto gap-6 relative">
        
        {#if toastMessage}
            <div class="fixed top-24 left-0 right-0 flex justify-center z-50 pointer-events-none">
                <div class="alert alert-info shadow-xl border border-info-content/20 flex gap-3 text-white animate-bounce rounded-full px-6 w-auto pointer-events-auto">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" /></svg>
                    <span class="font-bold text-sm sm:text-base whitespace-nowrap">{toastMessage}</span>
                </div>
            </div>
        {/if}

        {#if !activeMateri || totalSoal.length === 0}
            <div class="flex justify-center mt-20"><span class="loading loading-spinner loading-lg text-primary"></span></div>
        {:else}
            <div class="w-full max-w-4xl flex flex-col gap-[35vh] pb-[40vh]" id="tour-soal-area">
                {#each totalSoal as question, idx}
                    <div id="question-{idx + 1}" 
                         class="exam-card card w-full bg-base-100 shadow-2xl border border-base-300 sticky top-[130px] z-10 transition-shadow duration-300"
                         style="transform-origin: top center;">
                        
                        <progress class="progress progress-primary w-full h-1.5 rounded-t-2xl rounded-b-none" value={idx + 1} max={totalSoal.length}></progress>
                        
                        <div class="card-body p-6 sm:p-10">
                            
                            {#if question.image_url}
                                <div class="w-full flex justify-center mb-8">
                                    <img 
                                        src={question.image_url} 
                                        alt="Gambar Pendukung Soal" 
                                        class="max-w-full max-h-80 object-contain rounded-xl border border-base-300 shadow-sm bg-base-200" 
                                    />
                                </div>
                            {/if}

                            <h2 class="text-xl sm:text-2xl font-bold mb-10 leading-relaxed text-center sm:text-left">
                                {question.question_text}
                            </h2>

                            {#if question.question_type === 'essay'}
                                <div class="w-full">
                                    <textarea 
                                        bind:value={jawabanPeserta[question.id]} 
                                        oninput={saveProgress} 
                                        class="textarea textarea-bordered w-full h-48 text-lg bg-base-200 focus:bg-base-100 transition-colors" 
                                        placeholder="Ketik jawaban Anda di sini..."
                                    ></textarea>
                                </div>
                            {:else}
                                <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                                    {#each ['A', 'B', 'C', 'D', 'E'] as opt}
                                        {#if question[`choice_${opt.toLowerCase()}`]}
                                            <button 
                                                onclick={() => pilihJawaban(question, opt)} 
                                                class="card min-h-[70px] p-4 flex flex-row items-center gap-4 transition-all border-2 cursor-pointer
                                                {(jawabanPeserta[question.id] || '').includes(opt) 
                                                    ? 'bg-primary border-primary text-primary-content shadow-lg scale-[1.02]' 
                                                    : 'bg-base-200 border-base-300 hover:border-primary'}">
                                                
                                                <span class="btn btn-sm btn-circle {(jawabanPeserta[question.id] || '').includes(opt) ? 'btn-ghost text-white' : 'btn-primary'} font-black shrink-0">
                                                    {opt}
                                                </span>
                                                <span class="text-left font-medium leading-tight">
                                                    {question[`choice_${opt.toLowerCase()}`]}
                                                </span>
                                            </button>
                                        {/if}
                                    {/each}
                                </div>
                            {/if}

                            <div class="divider mt-10 mb-6"></div>

                            <div class="flex justify-between items-center">
                                <button class="btn btn-outline" disabled={idx === 0} onclick={handlePrev}>Sebelumnya</button>
                                <button id="tour-next-btn" class="btn btn-primary shadow-lg" disabled={!jawabanPeserta[question.id] || isSubmitting} onclick={handleNext}>
                                    {#if isSubmitting}
                                        <span class="loading loading-spinner"></span>
                                    {:else}
                                        {idx + 1 === totalSoal.length ? 'Selesai & Kumpulkan' : 'Selanjutnya'}
                                    {/if}
                                </button>
                            </div>
                        </div>
                    </div>
                {/each}
            </div>
        {/if}
    </main>
</div>