<script lang="ts">
    import { onMount } from 'svelte';
    import { goto } from '$app/navigation';
    import { page } from '$app/stores';
    import { authStore } from '$lib/stores/auth.svelte';

    const API_URL = 'http://172.26.200.91:8090/api/admin';
    const roomId = $page.params.id;

    let activeMateri = $state<any>(null);
    let isSaving = $state(false);
    
    let slides = $state<any[]>([]); 
    let activeSlide = $state(0);

    let time = $state(0);
    let duration = $state(0);
    let paused = $state(true);
    let showControls = $state(true);
    let showControlsTimeout: any;
    let lastMouseDown = $state<Date | null>(null);

    let isUploadingVideo = $state(false);
    let isDragging = $state(false);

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
                        loadedSlides[s.order_index] = { type: 'video', url: s.video_url };
                    });
                }
                if (json.data.questions) {
                    json.data.questions.forEach((q: any) => {
                        loadedSlides[q.order_index] = { type: 'question', data: q };
                    });
                }
                
                slides = loadedSlides.filter(s => s !== undefined);
            } else {
                alert("Gagal memuat materi."); goto('/materi');
            }
        } catch (err) { console.error(err); goto('/materi'); }
    }

    async function simpanKontenMateri() {
        isSaving = true;
        try {
            const res = await fetch(`${API_URL}/rooms/${roomId}/save-content`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json', 'Authorization': `Bearer ${authStore.token}` },
                body: JSON.stringify({ slides: slides })
            });
            const json = await res.json();
            if (json.success) alert("Berhasil! Semua sequence tersimpan.");
            else alert("Gagal menyimpan: " + json.error);
        } catch (err) { alert("Gagal terhubung ke server."); } 
        finally { isSaving = false; }
    }

    async function prosesFileVideo(file: File, slideIndex: number) {
        if (!file.type.startsWith('video/')) {
            alert("Harap unggah file berformat Video (MP4)."); return;
        }
        isUploadingVideo = true;
        try {
            const formData = new FormData();
            formData.append('video', file);

            const res = await fetch(`${API_URL}/upload-video`, {
                method: 'POST',
                headers: { 'Authorization': `Bearer ${authStore.token}` },
                body: formData 
            });

            const json = await res.json();
            if (json.success) slides[slideIndex].url = json.data.video_url;
            else alert("Gagal mengunggah video: " + json.error);
        } catch (err) { alert("Koneksi bermasalah saat mengunggah video."); } 
        finally { isUploadingVideo = false; }
    }

    function tambahSlideVideo() {
        slides = [...slides, { type: 'video', url: '' }];
        activeSlide = slides.length - 1;
        resetVideoState();
    }

    function tambahSlideSoal() {
        slides = [...slides, { 
            type: 'question', 
            data: { question_text: '', choice_a: '', choice_b: '', choice_c: '', choice_d: '', choice_e: '', correct_choice: '' } 
        }];
        activeSlide = slides.length - 1;
    }

    // FUNGSI HAPUS: Bisa menghapus semua slide sampai kosong (0)
    function hapusSlide() {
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

<div class="min-h-screen bg-base-200 pb-32">
    <div class="navbar bg-neutral text-neutral-content shadow-lg px-4 lg:px-8 sticky top-0 z-40">
        <div class="flex-1"><a class="btn btn-ghost text-xl font-bold">Sequence Editor TCM</a></div>
        <div class="flex-none gap-2">
            <button onclick={simpanKontenMateri} disabled={isSaving || isUploadingVideo} class="btn btn-sm btn-success text-white border-none shadow-md">
                {#if isSaving}<span class="loading loading-spinner loading-xs"></span>{:else}Simpan Sequence{/if}
            </button>
            <button onclick={() => goto('/materi')} class="btn btn-sm btn-outline text-white">Kembali</button>
        </div>
    </div>

    <main class="p-4 sm:p-6 lg:p-8 max-w-6xl mx-auto relative">
        <div class="mb-6">
            <h2 class="text-2xl font-bold">{activeMateri?.title || 'Memuat...'}</h2>
            <span class="badge badge-secondary mt-1 capitalize">Mode: Sequence Refreshment</span>
        </div>

        {#if slides.length > 0}
            <div class="flex flex-wrap gap-2 mb-8 bg-base-100 p-3 shadow-sm rounded-box border border-base-300">
                {#each slides as slide, index}
                    <button onclick={() => { activeSlide = index; if(slide.type === 'video') resetVideoState(); }} class="btn btn-sm {activeSlide === index ? 'btn-primary' : 'btn-ghost'} flex items-center gap-1 transition-all">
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

            <div class="card bg-base-100 shadow-xl border border-base-300 min-h-[400px] overflow-visible relative">
                
                <div class="absolute -top-3 -right-3 z-30">
                    <button onclick={hapusSlide} class="btn btn-error btn-sm shadow-md hover:scale-105 transition-transform text-white">
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" /></svg>
                        Hapus Slide
                    </button>
                </div>

                <div class="card-body p-6 sm:p-10 relative">

                    {#if slides[activeSlide].type === 'video'}
                        <h3 class="font-bold text-xl mb-4 text-center">Tayangan Video</h3>
                        
                        {#if isUploadingVideo}
                            <div class="w-full h-80 rounded-2xl flex flex-col items-center justify-center bg-base-200 border border-base-300 gap-2">
                                <span class="loading loading-spinner loading-lg text-primary"></span>
                                <p class="font-bold opacity-70">Mengunggah file video...</p>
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
                        <h3 class="font-bold text-xl mb-4 pr-10">Edit Pertanyaan</h3>
                        <textarea bind:value={slides[activeSlide].data.question_text} class="textarea textarea-bordered w-full text-lg mb-6 bg-base-200" rows="3" placeholder="Ketik pertanyaan di sini..."></textarea>
                        
                        <div class="flex flex-col w-full gap-4">
                            {#each ['A', 'B', 'C', 'D', 'E'] as opsi}
                                <div class="flex flex-col sm:flex-row items-center gap-3 w-full bg-base-200 p-2 rounded-xl border border-base-300">
                                    <span class="font-bold text-lg ml-2">{opsi}.</span>
                                    <input bind:value={slides[activeSlide].data[`choice_${opsi.toLowerCase()}`]} type="text" placeholder="Jawaban opsi {opsi}" class="input w-full bg-base-100" />
                                    
                                    <div class="inline-flex items-center gap-2 shrink-0 sm:mr-4 ml-auto sm:ml-0">
                                        <label class="text-base-content/60 text-xs font-bold">Salah</label>
                                        <div class="relative inline-block w-11 h-5">
                                            <input bind:group={slides[activeSlide].data.correct_choice} type="radio" name="kunci_{activeSlide}" value={opsi} class="peer appearance-none w-11 h-5 bg-base-300 rounded-full checked:bg-success cursor-pointer transition-colors" />
                                            <label class="absolute top-0 left-0 w-5 h-5 bg-base-100 rounded-full border border-base-300 shadow-sm transition-transform peer-checked:translate-x-6 peer-checked:border-success pointer-events-none"></label>
                                        </div>
                                        <label class="text-base-content/60 text-xs font-bold">Benar</label>
                                    </div>
                                </div>
                            {/each}
                        </div>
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

        <div class="fixed bottom-8 right-8 z-50 flex flex-col gap-3 items-end group">
            <button onclick={tambahSlideSoal} class="btn btn-circle btn-info text-white shadow-xl translate-y-10 opacity-0 group-hover:translate-y-0 group-hover:opacity-100 transition-all duration-300 tooltip tooltip-left" data-tip="Tambah Soal">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8.228 9c.549-1.165 2.03-2 3.772-2 2.21 0 4 1.343 4 3 0 1.4-1.278 2.575-3.006 2.907-.542.104-.994.54-.994 1.093m0 3h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" /></svg>
            </button>
            <button onclick={tambahSlideVideo} class="btn btn-circle btn-secondary text-white shadow-xl translate-y-5 opacity-0 group-hover:translate-y-0 group-hover:opacity-100 transition-all duration-200 tooltip tooltip-left" data-tip="Tambah Video">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 10l4.553-2.276A1 1 0 0121 8.618v6.764a1 1 0 01-1.447.894L15 14M5 18h8a2 2 0 002-2V8a2 2 0 00-2-2H5a2 2 0 00-2 2v8a2 2 0 002 2z" /></svg>
            </button>
            <button class="btn btn-lg btn-circle btn-primary shadow-2xl peer">
                <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" class="size-8 group-hover:rotate-45 transition-transform duration-300"><path stroke-linecap="round" stroke-linejoin="round" d="M12 4.5v15m7.5-7.5h-15" /></svg>
            </button>
        </div>
    </main>
</div>

<style>
    .custom-progress { display: block; width: 100%; height: 8px; -webkit-appearance: none; appearance: none; pointer-events: auto; cursor: pointer; }
    .custom-progress::-webkit-progress-bar { background-color: rgba(0, 0, 0, 0.4); }
    .custom-progress::-webkit-progress-value { background-color: var(--color-primary, #4f46e5); }
</style>