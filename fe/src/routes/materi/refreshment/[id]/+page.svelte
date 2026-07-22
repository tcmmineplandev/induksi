<script lang="ts">
    import { onMount } from 'svelte';
    import { goto } from '$app/navigation';
    import { page } from '$app/stores';
    import { authStore } from '$lib/stores/auth.svelte';
    import { PUBLIC_API_URL } from '$env/static/public';
    import { showAppModal, showAppConfirm } from '$lib/stores/modal.svelte';

    const API_URL = PUBLIC_API_URL + '/admin';
    const roomId = $page.params.id;

    let activeMateri = $state<any>({});
    let activeTab = $state(1);
    let isSaving = $state(false);
    
    let slides = $state<any[]>([]); 
    let activeSlide = $state(0);

    let time = $state(0);
    let duration = $state(0);
    let paused = $state(true);
    let showControls = $state(true);
    let showControlsTimeout: any;
    let lastMouseDown = $state<Date | null>(null);
    let fabOpen = $state(false);

    let isUploadingVideo = $state(false);
    let isDragging = $state(false);
    let uploadProgress = $state(0);
    let cancelUploadTrigger = $state(false);
    let currentUploadFileId = $state('');

    $effect(() => {
        if (slides[activeSlide] && slides[activeSlide].type === 'video' && duration > 0) {
            slides[activeSlide].duration = Math.round(duration);
        }
    });

    onMount(() => {
        if (!authStore.isLoggedIn || authStore.user?.role !== 'admin') {
            goto('/login');
        } else {
            loadEditorContent(); 
        }
    });

    async function loadEditorContent() {
        try {
            const res = await fetch(`${API_URL}/rooms/${roomId}/content`, { headers: { 'Authorization': `Bearer ${authStore.token}` } });
            const json = await res.json();
            if (json.success) {
                activeMateri = json.data.room;
                
                let loadedSlides: any[] = [];
                if (json.data.segments) {
                    json.data.segments.forEach((s: any) => {
                        loadedSlides[s.order_index] = { type: 'video', url: s.video_url, duration: s.duration || 0 };
                    });
                }
                if (json.data.questions) {
                    json.data.questions.forEach((q: any) => {
                        // Ensure correct_choice is an array for multiple select
                        if (typeof q.correct_choice === 'string') {
                            try { q.correct_choice = JSON.parse(q.correct_choice); }
                            catch (e) { q.correct_choice = [q.correct_choice].filter(Boolean); }
                        }
                        if (!Array.isArray(q.correct_choice)) q.correct_choice = [];
                        
                        // Default to multiple_choice if empty
                        q.question_type = q.question_type || 'multiple_choice';
                        
                        loadedSlides[q.order_index] = { type: 'question', data: q };
                    });
                }
                
                slides = loadedSlides.filter(s => s !== undefined);
            } else {
                showAppModal("Error", "Gagal memuat materi."); goto('/materi');
            }
        } catch (err) { console.error(err); goto('/materi'); }
    }

    async function simpanKontenMateri() {
        isSaving = true;
        try {
            const res = await fetch(`${API_URL}/rooms/${roomId}/save-content`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json', 'Authorization': `Bearer ${authStore.token}` },
                body: JSON.stringify({ 
                    settings: { question_limit: parseInt(activeMateri.question_limit) || 0 },
                    slides: slides 
                })
            });
            const json = await res.json();
            if (json.success) {
                showAppModal("Sukses", "Berhasil! Semua sequence tersimpan.");
                goto('/materi');
            } else {
                showAppModal("Error", "Gagal menyimpan: " + json.error);
            }
        } catch (err) { showAppModal("Error", "Gagal terhubung ke server."); } 
        finally { isSaving = false; }
    }

    async function prosesFileVideo(file: File, slideIndex: number) {
        if (!file.type.startsWith('video/')) {
            showAppModal("Error", "Harap unggah file berformat Video (MP4)."); return;
        }
        isUploadingVideo = true;
        uploadProgress = 0;
        cancelUploadTrigger = false;
        
        // Generate unique ID based on timestamp and random
        currentUploadFileId = Date.now().toString() + Math.floor(Math.random() * 1000).toString();
        
        const chunkSize = 5 * 1024 * 1024; // 5MB per potongan
        const totalChunks = Math.ceil(file.size / chunkSize);
        
        try {
            let finalUrl = '';
            
            for (let i = 0; i < totalChunks; i++) {
                if (cancelUploadTrigger) {
                    await fetch(`${API_URL}/upload-video/cancel`, {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json', 'Authorization': `Bearer ${authStore.token}` },
                        body: JSON.stringify({ file_id: currentUploadFileId })
                    });
                    showAppModal("Batal", "Unggahan dibatalkan oleh pengguna.");
                    isUploadingVideo = false;
                    return;
                }
                
                const start = i * chunkSize;
                const end = Math.min(start + chunkSize, file.size);
                const chunk = file.slice(start, end);
                
                const formData = new FormData();
                formData.append('file_id', currentUploadFileId);
                formData.append('chunk_index', i.toString());
                formData.append('total_chunks', totalChunks.toString());
                formData.append('filename', file.name);
                formData.append('video', chunk);
                
                const res = await fetch(`${API_URL}/upload-video/chunk`, {
                    method: 'POST',
                    headers: { 'Authorization': `Bearer ${authStore.token}` },
                    body: formData 
                });
                
                const json = await res.json();
                if (!json.success) {
                    throw new Error(json.error || "Gagal mengunggah potongan video");
                }
                
                if (json.data.status === 'completed') {
                    finalUrl = json.data.video_url;
                }
                
                uploadProgress = Math.round(((i + 1) / totalChunks) * 100);
            }
            
            slides[slideIndex].url = finalUrl;
        } catch (err: any) { 
            showAppModal("Error", err.message || "Koneksi bermasalah saat mengunggah video."); 
        } finally { 
            isUploadingVideo = false; 
        }
    }

    function tambahSlideVideo() {
        slides = [...slides, { type: 'video', url: '' }];
        activeSlide = slides.length - 1;
        resetVideoState();
    }

    function tambahSlideSoal() {
        slides = [...slides, { 
            type: 'question', 
            data: { question_type: 'multiple_choice', question_text: '', choice_a: '', choice_b: '', choice_c: '', choice_d: '', choice_e: '', correct_choice: [], expected_answer: '', time_limit: 1 } 
        }];
        activeSlide = slides.length - 1;
    }

    function tambahSlideSoalEssay() {
        slides = [...slides, { 
            type: 'question', 
            data: { question_type: 'essay', question_text: '', choice_a: '', choice_b: '', choice_c: '', choice_d: '', choice_e: '', correct_choice: [], expected_answer: '', time_limit: 1 } 
        }];
        activeSlide = slides.length - 1;
    }

    // FUNGSI HAPUS: Bisa menghapus semua slide sampai kosong (0)
    async function hapusSlide() {
        if (slides.length === 0) return;
        const isOk = await showAppConfirm("Konfirmasi Hapus", "Yakin ingin menghapus slide ini?");
        if (!isOk) return;

        slides = slides.filter((_, i) => i !== activeSlide);
        if (slides.length > 0) {
            activeSlide = Math.max(0, activeSlide - 1);
            if(slides[activeSlide].type === 'video') resetVideoState();
        } else {
            activeSlide = 0; // Reset state
        }
    }

    function getLabelTab(index: number) {
        let count = 0;
        for (let i = 0; i <= index; i++) {
            if (slides[i].type === slides[index].type) count++;
        }
        return slides[index].type === 'video' ? `Video ${count}` : `Soal ${count}`;
    }

    function resetVideoState() { time = 0; duration = 0; paused = true; }
    function handleMove(e: any) { clearTimeout(showControlsTimeout); showControlsTimeout = setTimeout(() => (showControls = false), 2500); showControls = true; if (!duration) return; if (e.type !== 'touchmove' && !(e.buttons & 1)) return; const clientX = e.type === 'touchmove' ? e.touches[0].clientX : e.clientX; const { left, right } = e.currentTarget.getBoundingClientRect(); time = (duration * (clientX - left)) / (right - left); }
    function handleMousedown() { lastMouseDown = new Date(); }
    function handleMouseup(e: any) { if (lastMouseDown && (new Date().getTime() - lastMouseDown.getTime() < 300)) { if (paused) e.currentTarget.play(); else e.currentTarget.pause(); } }
    function formatTime(seconds: number) { if (isNaN(seconds)) return '0:00'; const m = Math.floor(seconds / 60); let s: any = Math.floor(seconds % 60); if (s < 10) s = '0' + s; return `${m}:${s}`; }
    function handleDrop(e: DragEvent, index: number) { e.preventDefault(); isDragging = false; if (e.dataTransfer?.files && e.dataTransfer.files.length > 0) prosesFileVideo(e.dataTransfer.files[0], index); }
</script>

<svelte:head>
    <title>Sequence Editor - {activeMateri?.title || 'Loading...'}</title>
</svelte:head>

<div class="min-h-screen bg-base-200 pb-32 pt-4 sm:pt-8">
    <main class="max-w-6xl mx-auto relative px-2 sm:px-6 lg:px-8">
        
        <!-- UNIFIED CARD CONTAINER -->
        <div class="bg-base-100 rounded-2xl shadow-xl border border-base-300 overflow-hidden">
            
            <!-- HEADER -->
            <div class="navbar bg-base-100 border-b border-base-200 px-4 sm:px-8">
                <div class="flex-1">
                    <div>
                        <h1 class="text-xl font-extrabold text-primary">Sequence Editor TCM</h1>
                    </div>
                </div>
                <div class="flex-none gap-2">
                    <button onclick={() => goto('/materi')} class="btn btn-sm btn-ghost text-base-content/70">Batal</button>
                    <button onclick={simpanKontenMateri} disabled={isSaving || isUploadingVideo} class="btn btn-sm btn-success text-white shadow-sm px-6">
                        {#if isSaving}<span class="loading loading-spinner loading-xs"></span>{:else}Simpan{/if}
                    </button>
                </div>
            </div>

            <!-- EDITOR BODY -->
            <div class="p-4 sm:p-8">
                
                <div class="mb-8 flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4">
                    <div>
                        <h2 class="text-2xl font-bold">{activeMateri?.title || 'Memuat...'}</h2>
                        <p class="text-sm text-base-content/60 mt-1">Sesuaikan urutan materi, video, soal, dan batas soal acak untuk pelatihan ini.</p>
                    </div>
                    <div class="flex flex-col sm:flex-row items-end sm:items-center gap-3">
                        <label class="input input-sm input-bordered flex items-center gap-2">
                            <span class="text-xs font-bold text-base-content/70">Limit Soal Acak:</span>
                            <input type="number" class="w-16 text-center bg-transparent" min="0" bind:value={activeMateri.question_limit} placeholder="0 (Semua)" />
                        </label>
                        <span class="badge badge-secondary badge-lg shadow-sm capitalize font-semibold whitespace-nowrap">Mode: Refreshment</span>
                    </div>
                </div>

                {#if slides.length > 0}
                    <div class="flex flex-col sm:flex-row gap-3 mb-6 items-start sm:items-center">
                    <div class="tabs tabs-box flex-1 bg-base-200/50 p-2 sm:p-3 shadow-sm rounded-xl border border-base-300 overflow-x-auto w-full sm:w-auto">
                        {#each slides as slide, index}
                            <button onclick={() => { activeSlide = index; if(slide.type === 'video') resetVideoState(); }} class="tab font-bold text-lg px-6 {activeSlide === index ? 'tab-active' : ''} flex items-center gap-2 transition-all">
                                {#if slide.type === 'video'}
                                    <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 10l4.553-2.276A1 1 0 0121 8.618v6.764a1 1 0 01-1.447.894L15 14M5 18h8a2 2 0 002-2V8a2 2 0 00-2-2H5a2 2 0 00-2 2v8a2 2 0 002 2z" /></svg>
                                    {getLabelTab(index)}
                                {:else}
                                    <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8.228 9c.549-1.165 2.03-2 3.772-2 2.21 0 4 1.343 4 3 0 1.4-1.278 2.575-3.006 2.907-.542.104-.994.54-.994 1.093m0 3h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" /></svg>
                                    {getLabelTab(index)}
                                {/if}
                            </button>
                        {/each}
                    </div>
                    
                    <button onclick={hapusSlide} class="btn btn-outline btn-error bg-base-100 hover:bg-error hover:text-white shadow-sm hover:shadow-md hover:-translate-y-0.5 transition-all whitespace-nowrap">
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" /></svg>
                        Hapus Slide
                    </button>
                </div>

            <div class="card bg-base-100 shadow-md border border-base-300 min-h-[400px] relative overflow-hidden">

                <div class="card-body p-6 sm:p-10 relative">

                    {#if slides[activeSlide].type === 'video'}
                        <h3 class="font-bold text-xl mb-4 text-center">Tayangan Video</h3>
                        
                        {#if isUploadingVideo}
                            <div class="w-full h-80 rounded-2xl flex flex-col items-center justify-center bg-base-200 border border-base-300 gap-2 p-6 shadow-inner">
                                <span class="loading loading-spinner loading-lg text-primary mb-2"></span>
                                <p class="font-bold text-lg">Mengunggah file video...</p>
                                <div class="w-full max-w-md mt-4 flex flex-col gap-2">
                                    <progress class="progress progress-primary w-full h-4" value={uploadProgress} max="100"></progress>
                                    <div class="flex justify-between text-xs font-bold text-base-content/70 px-1">
                                        <span>{uploadProgress}% Selesai</span>
                                        <span>Jangan tutup halaman ini</span>
                                    </div>
                                </div>
                                <button class="btn btn-sm btn-error mt-4" onclick={() => cancelUploadTrigger = true}>Batalkan</button>
                            </div>
                        {:else if !slides[activeSlide].url}
                            <div role="region" class="w-full h-80 border-4 border-dashed rounded-2xl flex flex-col items-center justify-center p-6 gap-3 transition-colors {isDragging ? 'border-primary bg-primary/10' : 'border-base-300 bg-base-200'}" ondragover={(e) => { e.preventDefault(); isDragging = true; }} ondragleave={() => isDragging = false} ondrop={(e) => handleDrop(e, activeSlide)}>
                                <div class="text-center">
                                    <p class="font-bold text-lg">Tarik & Lepas Video ke sini</p>
                                    <p class="text-sm opacity-60 mt-1">Format MP4 (H.264)</p>
                                </div>
                                <input type="file" accept="video/mp4,video/x-m4v,video/*" class="file-input file-input-bordered file-input-primary w-full max-w-xs mt-2" onchange={(e) => { const t = e.target as HTMLInputElement; if(t.files?.length) prosesFileVideo(t.files[0], activeSlide); }} />
                            </div>
                        {:else}
                            <div class="relative flex flex-col items-center justify-center w-full bg-black rounded-xl overflow-hidden shadow-2xl aspect-video">
                                <video src={slides[activeSlide].url} onmousemove={handleMove} ontouchmove={e => { e.preventDefault(); handleMove(e); }} onmousedown={handleMousedown} onmouseup={handleMouseup} bind:currentTime={time} bind:duration bind:paused class="w-full h-full object-contain cursor-pointer"></video>
                                <div class="absolute top-0 left-0 w-full transition-opacity duration-700 bg-gradient-to-b from-black/80 to-transparent pointer-events-none" style="opacity: {duration && showControls ? 1 : 0}">
                                    <progress class="custom-progress" value={time / duration || 0}></progress>
                                    <div class="flex w-full justify-between px-4 py-3">
                                        <span class="font-mono text-white text-lg drop-shadow-md w-16">{formatTime(time)}</span>
                                        <span class="text-white/80 text-sm drop-shadow-md pt-1">Klik layar untuk {paused ? 'putar' : 'jeda'} / Geser navigasi</span>
                                        <span class="font-mono text-white text-lg drop-shadow-md text-right w-16">{formatTime(duration)}</span>
                                    </div>
                                </div>
                            </div>
                            <div class="flex justify-center mt-6">
                                <button onclick={() => slides[activeSlide].url = ''} class="btn btn-sm btn-error btn-outline">Ganti Video Ini</button>
                            </div>
                        {/if}

                    {:else if slides[activeSlide].type === 'question'}
                        <div class="flex justify-between items-center mb-4 pr-10">
                            <h3 class="font-bold text-xl">Edit Pertanyaan</h3>
                            <div class="flex items-center gap-2">
                                <label class="flex items-center gap-2 text-xs font-bold text-base-content/70">
                                    Durasi (Menit):
                                    <input type="number" bind:value={slides[activeSlide].data.time_limit} class="input input-sm input-bordered w-16 text-center" min="1" />
                                </label>
                                <span class="badge {slides[activeSlide].data.question_type === 'essay' ? 'badge-accent' : 'badge-primary'} badge-sm font-bold">{slides[activeSlide].data.question_type === 'essay' ? 'ESSAY' : 'PILIHAN GANDA'}</span>
                            </div>
                        </div>
                        <textarea bind:value={slides[activeSlide].data.question_text} class="w-full text-lg font-medium resize-y bg-transparent outline-none focus:ring-0 border-none p-4 placeholder-base-content/40 rounded-xl bg-base-200 mb-6" rows="3" placeholder="Ketik pertanyaan di sini..."></textarea>
                        
                        {#if slides[activeSlide].data.question_type === 'essay'}
                            <div class="alert alert-info bg-info/10 text-info border-info/20 mb-4">
                                <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" class="stroke-current shrink-0 w-6 h-6"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
                                <span>Soal essay tidak memiliki pilihan ganda. Sistem akan menyimpan teks jawaban peserta saat ujian.</span>
                            </div>
                            
                            <div class="card bg-base-200 border border-base-300">
                                <div class="card-body p-4 sm:p-6">
                                    <span class="text-sm font-bold text-base-content/70 mb-2">Kunci Jawaban / Referensi (Opsional)</span>
                                    <textarea bind:value={slides[activeSlide].data.expected_answer} class="w-full text-base resize-y bg-transparent outline-none focus:ring-0 border-none p-2 placeholder-base-content/40" rows="4" placeholder="Ketik referensi jawaban yang benar di sini..."></textarea>
                                </div>
                            </div>
                        {:else}
                            <div class="flex flex-col w-full gap-4">
                                {#each ['A', 'B', 'C', 'D', 'E'] as opsi}
                                    <div class="flex flex-col sm:flex-row items-center gap-3 w-full bg-base-200 p-2 rounded-xl border border-base-300 focus-within:border-primary transition-colors">
                                        <span class="font-bold text-lg ml-2">{opsi}.</span>
                                        <input bind:value={slides[activeSlide].data[`choice_${opsi.toLowerCase()}`]} type="text" placeholder="Jawaban opsi {opsi}" class="input input-ghost w-full focus:bg-transparent" />
                                        <div class="divider divider-horizontal m-0 hidden sm:flex"></div>
                                        <div class="inline-flex items-center gap-2 shrink-0 sm:mr-4">
                                            <label for="switch_{activeSlide}_{opsi}" class="text-base-content/60 text-xs font-bold cursor-pointer">Salah</label>
                                            <div class="relative inline-block w-11 h-5">
                                                <input bind:group={slides[activeSlide].data.correct_choice} id="switch_{activeSlide}_{opsi}" type="checkbox" name="kunci_{activeSlide}_{opsi}" value={opsi} class="peer appearance-none w-11 h-5 bg-base-300 rounded-full checked:bg-success cursor-pointer transition-colors duration-300" />
                                                <label for="switch_{activeSlide}_{opsi}" class="absolute top-0 left-0 w-5 h-5 bg-base-100 rounded-full border border-base-300 shadow-sm transition-transform duration-300 peer-checked:translate-x-6 peer-checked:border-success cursor-pointer"></label>
                                            </div>
                                            <label for="switch_{activeSlide}_{opsi}" class="text-base-content/60 text-xs font-bold cursor-pointer">Benar</label>
                                        </div>
                                    </div>
                                {/each}
                            </div>
                        {/if}
                    {/if}

                    <div class="divider mt-12 mb-6">Navigasi Slide</div>
                    <div class="flex justify-between w-full">
                        <button class="btn btn-outline" disabled={activeSlide === 0} onclick={() => { activeSlide -= 1; if(slides[activeSlide].type === 'video') resetVideoState(); }}>Sebelumnya</button>
                        <button class="btn btn-outline" disabled={activeSlide === slides.length - 1} onclick={() => { activeSlide += 1; if(slides[activeSlide].type === 'video') resetVideoState(); }}>Selanjutnya</button>
                    </div>
                </div>
            </div>
        {:else}
            <div class="flex flex-col items-center justify-center h-80 border-2 border-dashed border-base-300 rounded-box text-base-content/50 bg-base-100 mt-8 shadow-sm">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-16 w-16 mb-4 text-base-300" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10" /></svg>
                <p class="font-bold text-xl text-center px-4">Modul Masih Kosong</p>
                <p class="text-sm mt-2 text-center max-w-md">Gunakan menu di sudut kanan bawah untuk mulai menyusun materi (Video atau Soal).</p>
            </div>
        {/if}

        <div class="fixed bottom-28 right-8 z-50 flex flex-col-reverse items-center gap-4"
             onmouseenter={() => fabOpen = true} 
             onmouseleave={() => fabOpen = false}>
            
            <button onclick={() => fabOpen = !fabOpen} class="btn btn-lg btn-circle btn-primary shadow-2xl z-50 transition-transform duration-300 {fabOpen ? 'rotate-45 bg-error border-error text-error-content' : ''}">
                <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" class="size-8"><path stroke-linecap="round" stroke-linejoin="round" d="M12 4.5v15m7.5-7.5h-15" /></svg>
            </button>

            <div class="flex flex-col-reverse items-center gap-3 transition-all duration-300 origin-bottom {fabOpen ? 'scale-100 opacity-100 translate-y-0' : 'scale-50 opacity-0 pointer-events-none translate-y-10'}">
                <button onclick={tambahSlideSoalEssay} class="btn btn-circle btn-accent text-white shadow-xl tooltip tooltip-left" data-tip="Tambah Soal Essay">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" /></svg>
                </button>
                <button onclick={tambahSlideSoal} class="btn btn-circle btn-info text-white shadow-xl tooltip tooltip-left" data-tip="Tambah Soal PG">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8.228 9c.549-1.165 2.03-2 3.772-2 2.21 0 4 1.343 4 3 0 1.4-1.278 2.575-3.006 2.907-.542.104-.994.54-.994 1.093m0 3h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" /></svg>
                </button>
                <button onclick={tambahSlideVideo} class="btn btn-circle btn-secondary text-white shadow-xl tooltip tooltip-left" data-tip="Tambah Video">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 10l4.553-2.276A1 1 0 0121 8.618v6.764a1 1 0 01-1.447.894L15 14M5 18h8a2 2 0 002-2V8a2 2 0 00-2-2H5a2 2 0 00-2 2v8a2 2 0 002 2z" /></svg>
                </button>
            </div>
        </div>
        
            </div> <!-- End Editor Body -->
        </div> <!-- End Unified Card Container -->
    </main>
</div>

<style>
    .custom-progress { display: block; width: 100%; height: 8px; -webkit-appearance: none; appearance: none; pointer-events: auto; cursor: pointer; }
    .custom-progress::-webkit-progress-bar { background-color: rgba(0, 0, 0, 0.4); }
    .custom-progress::-webkit-progress-value { background-color: var(--color-primary, #4f46e5); }
</style>