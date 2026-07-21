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
    let fabOpen = $state(false);
    let isUploadingImg = $state(false); // State loading saat upload gambar
    let selectedDate = $state('Pilih Tenggat Waktu');
    
    let totalSoal = $state<any[]>([
        { question_type: 'multiple_choice', question_text: '', choice_a: '', choice_b: '', choice_c: '', choice_d: '', choice_e: '', correct_choice: [], expected_answer: '', image_url: '', time_limit: 1 }
    ]); 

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
                if (json.data.questions && json.data.questions.length > 0) {
                    totalSoal = json.data.questions.map((q: any) => ({
                        ...q,
                        question_type: q.question_type || 'multiple_choice',
                        correct_choice: q.correct_choice ? q.correct_choice.split(',') : [],
                        expected_answer: q.expected_answer || '',
                        time_limit: q.time_limit || 1
                    }));
                }
             } else {
                showAppModal("Error", "Gagal memuat materi."); goto('/materi');
             }
        } catch (err) { console.error(err); goto('/materi'); }
    }

    async function simpanKontenMateri() {
    if (!totalSoal[0].question_text) { showAppModal("Peringatan", "Harap isi pertanyaan minimal untuk Soal 1."); return; }
    isSaving = true;
    try {
        // Konversi totalSoal (format lama) jadi slides[] (format yang dipakai backend sekarang)
        const slides = totalSoal
            .filter(s => s.question_text) // skip soal yang masih kosong
            .map(s => ({
                type: 'question',
                data: {
                    question_text: s.question_text,
                    question_type: s.question_type || 'multiple_choice',
                    choice_a: s.choice_a,
                    choice_b: s.choice_b,
                    choice_c: s.choice_c,
                    choice_d: s.choice_d,
                    choice_e: s.choice_e,
                    correct_choice: Array.isArray(s.correct_choice) ? s.correct_choice.join(',') : s.correct_choice,
                    expected_answer: s.expected_answer || '',
                    image_url: s.image_url,
                    time_limit: parseInt(s.time_limit) || 1
                }
            }));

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
            showAppModal("Sukses", "Berhasil! Semua soal tersimpan.");
            goto('/materi');
        } else {
            showAppModal("Error", "Gagal menyimpan: " + json.error);
        }
    } catch (err) { showAppModal("Error", "Gagal terhubung ke server."); } 
    finally { isSaving = false; }
}

    // FUNGSI BARU: Mengirim gambar ke backend Golang
    async function prosesFileGambar(event: Event, indexSoal: number) {
        const input = event.target as HTMLInputElement;
        if (!input.files || input.files.length === 0) return;
        
        const file = input.files[0];
        if (!file.type.startsWith('image/')) {
            showAppModal("Error", "Harap unggah file berformat gambar (JPG/PNG).");
            return;
        }

        isUploadingImg = true;
        try {
            const formData = new FormData();
            formData.append('image', file);

            const res = await fetch(`${API_URL}/upload-image`, {
                method: 'POST',
                headers: { 'Authorization': `Bearer ${authStore.token}` },
                body: formData 
            });

            const json = await res.json();
            if (json.success) {
                // Kunci URL permanen dari server ke array soal saat ini
                totalSoal[indexSoal].image_url = json.data.image_url;
            } else {
                showAppModal("Error", "Gagal mengunggah gambar: " + json.error);
            }
        } catch (err) {
            showAppModal("Error", "Koneksi internet bermasalah saat mengunggah gambar.");
        } finally {
            isUploadingImg = false;
            input.value = ''; // Reset input
        }
    }

    async function hapusGambar(indexSoal: number) {
        const isOk = await showAppConfirm("Konfirmasi", "Yakin ingin menghapus gambar ini?");
        if (isOk) totalSoal[indexSoal].image_url = '';
    }

    function tambahSoal() {
        totalSoal = [...totalSoal, { question_type: 'multiple_choice', question_text: '', choice_a: '', choice_b: '', choice_c: '', choice_d: '', choice_e: '', correct_choice: [], expected_answer: '', image_url: '', time_limit: 1 }];
        activeTab = totalSoal.length;
        (document.activeElement as HTMLElement)?.blur();
    }

    function tambahSoalEssay() {
        totalSoal = [...totalSoal, { question_type: 'essay', question_text: '', choice_a: '', choice_b: '', choice_c: '', choice_d: '', choice_e: '', correct_choice: [], expected_answer: '', image_url: '', time_limit: 1 }];
        activeTab = totalSoal.length;
        (document.activeElement as HTMLElement)?.blur();
    }

    async function hapusSoal() {
        if (totalSoal.length === 0) return;
        const isOk = await showAppConfirm("Konfirmasi Hapus", "Yakin ingin menghapus soal ini?");
        if (!isOk) return;

        totalSoal = totalSoal.filter((_, i) => i !== (activeTab - 1));
        if (totalSoal.length > 0) {
            activeTab = Math.max(1, activeTab - 1);
        } else {
            activeTab = 1;
        }
    }
</script>

<svelte:head>
    <title>Editor Induksi - {activeMateri?.title || 'Loading...'}</title>
    <script type="module" src="https://unpkg.com/cally"></script>
</svelte:head>

<div class="min-h-screen bg-base-200 pb-32 pt-4 sm:pt-8">
    <main class="max-w-6xl mx-auto relative px-2 sm:px-6 lg:px-8">
        
        <!-- UNIFIED CARD CONTAINER -->
        <div class="bg-base-100 rounded-2xl shadow-xl border border-base-300 overflow-hidden">
            
            <!-- HEADER -->
            <div class="navbar bg-base-100 border-b border-base-200 px-4 sm:px-8">
                <div class="flex-1">
                    <div>
                        <h1 class="text-xl font-extrabold text-primary">Editor Admin TCM</h1>
                    </div>
                </div>
                <div class="flex-none gap-2">
                    <button onclick={() => goto('/materi')} class="btn btn-sm btn-ghost text-base-content/70">Batal</button>
                    <button onclick={simpanKontenMateri} disabled={isSaving || isUploadingImg} class="btn btn-sm btn-success text-white shadow-sm px-6">
                        {#if isSaving}<span class="loading loading-spinner loading-xs"></span>{:else}Simpan{/if}
                    </button>
                </div>
            </div>

            <!-- EDITOR BODY -->
            <div class="p-4 sm:p-8">
                {#if !activeMateri.id}
                    <div class="flex flex-col items-center justify-center h-64"><span class="loading loading-spinner loading-lg text-primary"></span></div>
                {:else}
                    <div class="mb-8 flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4">
                        <div>
                            <h2 class="text-2xl font-bold">{activeMateri.title}</h2>
                            <p class="text-sm text-base-content/60 mt-1">Sesuaikan soal induksi dan kelola batas soal acak.</p>
                        </div>
                        <div class="flex flex-col sm:flex-row items-end sm:items-center gap-3">
                            <label class="input input-sm input-bordered flex items-center gap-2">
                                <span class="text-xs font-bold text-base-content/70">Limit Soal Acak:</span>
                                <input type="number" class="w-16 text-center bg-transparent" min="0" bind:value={activeMateri.question_limit} placeholder="0 (Semua)" />
                            </label>
                            <span class="badge badge-primary badge-lg shadow-sm capitalize font-semibold whitespace-nowrap">Mode: {activeMateri.type}</span>
                        </div>
                    </div>

                    <div class="flex flex-col sm:flex-row gap-3 mb-6 items-start sm:items-center">
                        <div class="tabs tabs-box flex-1 bg-base-200/50 p-2 sm:p-3 shadow-sm rounded-xl border border-base-300 overflow-x-auto w-full sm:w-auto">
                            {#each totalSoal as s, index}
                                <input type="radio" name="my_tabs_1" class="tab font-bold text-lg px-6" aria-label="Soal {index + 1}" checked={activeTab === (index + 1)} onchange={() => activeTab = (index + 1)} />
                            {/each}
                        </div>
                        <button onclick={hapusSoal} class="btn btn-outline btn-error bg-base-100 hover:bg-error hover:text-white shadow-sm hover:shadow-md hover:-translate-y-0.5 transition-all whitespace-nowrap">
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" /></svg>
                            Hapus Soal
                        </button>
                    </div>

            <div class="w-full flex flex-col items-center mb-8 relative group">
                {#if isUploadingImg}
                    <div class="carousel rounded-box w-full max-w-2xl h-64 bg-base-200 border border-base-300 flex flex-col items-center justify-center shadow-inner">
                        <span class="loading loading-spinner text-primary loading-lg"></span>
                        <p class="mt-4 text-sm font-bold opacity-70">Mengunggah gambar ke server...</p>
                    </div>
                {:else if totalSoal[activeTab - 1].image_url}
                    <div class="carousel rounded-box w-full max-w-2xl h-80 bg-base-300 border border-base-300 relative overflow-hidden shadow-md">
                        <img src={totalSoal[activeTab - 1].image_url} class="w-full h-full object-contain bg-black/10" alt="Pendukung Soal" />
                        
                        <div class="absolute top-4 right-4 flex gap-2">
                            <label class="btn btn-sm btn-circle btn-primary shadow-lg cursor-pointer tooltip tooltip-left" data-tip="Ganti Gambar">
                                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z" /></svg>
                                <input type="file" accept="image/*" class="hidden" onchange={(e) => prosesFileGambar(e, activeTab - 1)} />
                            </label>
                            <button onclick={() => hapusGambar(activeTab - 1)} class="btn btn-sm btn-circle btn-error shadow-lg tooltip tooltip-left" data-tip="Hapus Gambar">
                                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" /></svg>
                            </button>
                        </div>
                    </div>
                {:else}
                    <label class="carousel rounded-box w-full max-w-2xl h-64 bg-base-100 border-2 border-dashed border-base-300 flex flex-col items-center justify-center cursor-pointer hover:border-primary hover:bg-base-200 transition-all shadow-sm">
                        <div class="p-4 bg-base-200 rounded-full mb-3 text-base-content/50">
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-8 w-8" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z" /></svg>
                        </div>
                        <span class="opacity-70 font-bold text-lg">Unggah Gambar Soal {activeTab}</span>
                        <span class="opacity-50 text-sm mt-1">Format JPG, PNG, atau WEBP</span>
                        <input type="file" accept="image/*" class="hidden" onchange={(e) => prosesFileGambar(e, activeTab - 1)} />
                    </label>
                {/if}
            </div>

            <div class="bg-base-100 border border-base-300 p-4 sm:p-8 rounded-box shadow-sm mb-8">
                <div class="card bg-base-200 border border-base-300 mb-8">
                    <div class="card-body p-4 sm:p-6">
                        <div class="flex justify-between items-center mb-2">
                            <span class="text-xs font-bold uppercase tracking-widest text-primary">Pertanyaan {activeTab}</span>
                            <div class="flex items-center gap-2">
                                <label class="flex items-center gap-2 text-xs font-bold text-base-content/70">
                                    Durasi (Menit):
                                    <input type="number" bind:value={totalSoal[activeTab - 1].time_limit} class="input input-sm input-bordered w-16 text-center" min="1" />
                                </label>
                                <span class="badge {totalSoal[activeTab - 1].question_type === 'essay' ? 'badge-accent' : 'badge-primary'} badge-sm font-bold">{totalSoal[activeTab - 1].question_type === 'essay' ? 'ESSAY' : 'PILIHAN GANDA'}</span>
                            </div>
                        </div>
                        <textarea bind:value={totalSoal[activeTab - 1].question_text} class="w-full text-lg font-medium resize-y bg-transparent outline-none focus:ring-0 border-none p-2 placeholder-base-content/40" rows="2" placeholder="Ketik pertanyaan Soal {activeTab} di sini..."></textarea>
                    </div>
                </div>
                
                {#if totalSoal[activeTab - 1].question_type === 'essay'}
                    <div class="alert alert-info bg-info/10 text-info border-info/20 mb-4">
                        <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" class="stroke-current shrink-0 w-6 h-6"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
                        <span>Soal essay tidak memiliki pilihan ganda. Sistem akan menyimpan teks jawaban peserta saat ujian.</span>
                    </div>
                    
                    <div class="card bg-base-200 border border-base-300">
                        <div class="card-body p-4 sm:p-6">
                            <span class="text-sm font-bold text-base-content/70 mb-2">Kunci Jawaban / Referensi (Opsional)</span>
                            <textarea bind:value={totalSoal[activeTab - 1].expected_answer} class="w-full text-base resize-y bg-transparent outline-none focus:ring-0 border-none p-2 placeholder-base-content/40" rows="4" placeholder="Ketik referensi jawaban yang benar di sini..."></textarea>
                        </div>
                    </div>
                {:else}
                    <div class="flex flex-col w-full gap-4">
                        {#each ['A', 'B', 'C', 'D', 'E'] as opsi}
                            <div class="flex flex-col sm:flex-row items-center gap-3 w-full bg-base-200 p-2 rounded-xl border border-base-300 focus-within:border-primary transition-colors">
                                <span class="font-bold text-lg ml-2">{opsi}.</span>
                                <input bind:value={totalSoal[activeTab - 1][`choice_${opsi.toLowerCase()}`]} type="text" placeholder="Teks jawaban opsi {opsi}" class="input input-ghost w-full focus:bg-transparent" />
                                <div class="divider divider-horizontal m-0 hidden sm:flex"></div>
                                <div class="inline-flex items-center gap-2 shrink-0 sm:mr-4">
                                    <label for="switch_{activeTab}_{opsi}" class="text-base-content/60 text-xs font-bold cursor-pointer">Salah</label>
                                    <div class="relative inline-block w-11 h-5">
                                        <input bind:group={totalSoal[activeTab - 1].correct_choice} id="switch_{activeTab}_{opsi}" type="checkbox" name="kunci_{activeTab}_{opsi}" value={opsi} class="peer appearance-none w-11 h-5 bg-base-300 rounded-full checked:bg-success cursor-pointer transition-colors duration-300" />
                                        <label for="switch_{activeTab}_{opsi}" class="absolute top-0 left-0 w-5 h-5 bg-base-100 rounded-full border border-base-300 shadow-sm transition-transform duration-300 peer-checked:translate-x-6 peer-checked:border-success cursor-pointer"></label>
                                    </div>
                                    <label for="switch_{activeTab}_{opsi}" class="text-base-content/60 text-xs font-bold cursor-pointer">Benar</label>
                                </div>
                            </div>
                        {/each}
                    </div>
                {/if}
                <div class="divider mt-12 mb-6">Navigasi</div>
                <div class="flex justify-center w-full">
                    <div class="join grid grid-cols-2 w-64 shadow-sm">
                        <button class="join-item btn btn-outline" disabled={activeTab === 1} onclick={() => activeTab -= 1}>Sebelumnya</button>
                        <button class="join-item btn btn-outline" disabled={activeTab === totalSoal.length} onclick={() => activeTab += 1}>Selanjutnya</button>
                    </div>
                </div>
            </div>

            <div class="fixed bottom-28 right-8 z-50 flex flex-col-reverse items-center gap-4"
                 onmouseenter={() => fabOpen = true} 
                 onmouseleave={() => fabOpen = false}>
                <button onclick={() => fabOpen = !fabOpen} class="btn btn-lg btn-circle btn-accent shadow-2xl z-50 transition-transform duration-300 {fabOpen ? 'rotate-45 bg-error border-error text-error-content' : ''}">
                    <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" class="size-8"><path stroke-linecap="round" stroke-linejoin="round" d="M12 4.5v15m7.5-7.5h-15" /></svg>
                </button>
                <div class="flex flex-col-reverse items-center gap-3 transition-all duration-300 origin-bottom {fabOpen ? 'scale-100 opacity-100 translate-y-0' : 'scale-50 opacity-0 pointer-events-none translate-y-10'}">
                    <button onclick={tambahSoal} class="btn btn-circle btn-primary tooltip tooltip-left shadow-xl" data-tip="Tambah Soal Pilihan Ganda">
                        <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" class="size-6"><path stroke-linecap="round" stroke-linejoin="round" d="M8.25 6.75h12M8.25 12h12m-12 5.25h12M3.75 6.75h.007v.008H3.75V6.75Zm.375 0a.375.375 0 1 1-.75 0 .375.375 0 0 1 .75 0ZM3.75 12h.007v.008H3.75V12Zm.375 0a.375.375 0 1 1-.75 0 .375.375 0 0 1 .75 0Zm-.375 5.25h.007v.008H3.75v-.008Zm.375 0a.375.375 0 1 1-.75 0 .375.375 0 0 1 .75 0Z" /></svg>
                    </button>
                    <button onclick={tambahSoalEssay} class="btn btn-circle btn-secondary tooltip tooltip-left shadow-xl" data-tip="Tambah Soal Essay">
                        <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" class="size-6"><path stroke-linecap="round" stroke-linejoin="round" d="m16.862 4.487 1.687-1.688a1.875 1.875 0 1 1 2.652 2.652L6.832 19.82a4.5 4.5 0 0 1-1.897 1.13l-2.685.8.8-2.685a4.5 4.5 0 0 1 1.13-1.897L16.863 4.487Zm0 0L19.5 7.125" /></svg>
                    </button>
                </div>
            </div>
        {/if}
            </div> <!-- End Editor Body -->
        </div> <!-- End Unified Card Container -->
    </main>
</div>