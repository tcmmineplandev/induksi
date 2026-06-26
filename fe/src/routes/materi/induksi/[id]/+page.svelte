<script lang="ts">
    import { onMount } from 'svelte';
    import { goto } from '$app/navigation';
    import { page } from '$app/stores';
    import { authStore } from '$lib/stores/auth.svelte';

    const API_URL = 'http://172.26.200.91:8090/api/admin';
    const roomId = $page.params.id;

    let activeMateri = $state<any>(null);
    let activeTab = $state(1);
    let isSaving = $state(false);
    let isUploadingImg = $state(false); // State loading saat upload gambar
    let selectedDate = $state('Pilih Tenggat Waktu');
    
    // PERBAIKAN: Default array kita sesuaikan dengan choice_e dan image_url
    let totalSoal = $state<any[]>([
        { question_text: '', choice_a: '', choice_b: '', choice_c: '', choice_d: '', choice_e: '', correct_choice: '', image_url: '' }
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
                    totalSoal = json.data.questions;
                }
             } else {
                alert("Gagal memuat materi."); goto('/materi');
             }
        } catch (err) { console.error(err); goto('/materi'); }
    }

    async function simpanKontenMateri() {
    if (!totalSoal[0].question_text) { alert("Harap isi pertanyaan minimal untuk Soal 1."); return; }
    isSaving = true;
    try {
        // Konversi totalSoal (format lama) jadi slides[] (format yang dipakai backend sekarang)
        const slides = totalSoal
            .filter(s => s.question_text) // skip soal yang masih kosong
            .map(s => ({
                type: 'question',
                data: {
                    question_text: s.question_text,
                    choice_a: s.choice_a,
                    choice_b: s.choice_b,
                    choice_c: s.choice_c,
                    choice_d: s.choice_d,
                    choice_e: s.choice_e,
                    correct_choice: s.correct_choice,
                    image_url: s.image_url
                }
            }));

        const res = await fetch(`${API_URL}/rooms/${roomId}/save-content`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json', 'Authorization': `Bearer ${authStore.token}` },
            body: JSON.stringify({ slides: slides })
        });
        const json = await res.json();
        if (json.success) alert("Berhasil! Semua soal tersimpan.");
        else alert("Gagal menyimpan: " + json.error);
    } catch (err) { alert("Gagal terhubung ke server."); } 
    finally { isSaving = false; }
}

    // FUNGSI BARU: Mengirim gambar ke backend Golang
    async function prosesFileGambar(event: Event, indexSoal: number) {
        const input = event.target as HTMLInputElement;
        if (!input.files || input.files.length === 0) return;
        
        const file = input.files[0];
        if (!file.type.startsWith('image/')) {
            alert("Harap unggah file berformat gambar (JPG/PNG).");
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
                alert("Gagal mengunggah gambar: " + json.error);
            }
        } catch (err) {
            alert("Koneksi internet bermasalah saat mengunggah gambar.");
        } finally {
            isUploadingImg = false;
            input.value = ''; // Reset input
        }
    }

    function hapusGambar(indexSoal: number) {
        totalSoal[indexSoal].image_url = '';
    }

    function tambahSoal() {
        totalSoal = [...totalSoal, { question_text: '', choice_a: '', choice_b: '', choice_c: '', choice_d: '', choice_e: '', correct_choice: '', image_url: '' }];
        activeTab = totalSoal.length;
        (document.activeElement as HTMLElement)?.blur();
    }
</script>

<svelte:head>
    <title>Editor Induksi - {activeMateri?.title || 'Loading...'}</title>
    <script type="module" src="https://unpkg.com/cally"></script>
</svelte:head>

<div class="min-h-screen bg-base-200 pb-32">
    <div class="navbar bg-neutral text-neutral-content shadow-lg px-4 lg:px-8 sticky top-0 z-40">
        <div class="flex-1"><a class="btn btn-ghost text-xl font-bold">Editor Admin TCM</a></div>
        <div class="flex-none gap-2">
            <button onclick={simpanKontenMateri} disabled={isSaving || isUploadingImg} class="btn btn-sm btn-success text-white border-none shadow-md">
                {#if isSaving}<span class="loading loading-spinner loading-xs"></span>{:else}Simpan{/if}
            </button>
            <button onclick={() => goto('/materi')} class="btn btn-sm btn-outline text-white">Kembali</button>
        </div>
    </div>

    <main class="p-4 sm:p-6 lg:p-8 max-w-6xl mx-auto relative">
        {#if !activeMateri}
            <div class="flex flex-col items-center justify-center h-64"><span class="loading loading-spinner loading-lg text-primary"></span></div>
        {:else}
            <div class="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4 mb-6">
                <div>
                    <h2 class="text-2xl font-bold">{activeMateri.title}</h2>
                    <span class="badge badge-primary mt-1 capitalize">Mode: {activeMateri.type}</span>
                </div>
                <div class="relative z-30">
                    <button popovertarget="cally-popover1" class="btn btn-outline bg-base-100" id="cally1" style="anchor-name:--cally1">📅 {selectedDate}</button>
                    <div popover id="cally-popover1" class="dropdown bg-base-100 rounded-box shadow-lg p-2" style="position-anchor:--cally1">
                        <calendar-date class="cally" onchange={(e) => selectedDate = e.target.value}><calendar-month></calendar-month></calendar-date>
                    </div>
                </div>
            </div>

            <div class="tabs tabs-box w-full mb-8 bg-base-100 p-2 shadow-sm rounded-box overflow-x-auto">
                {#each totalSoal as s, index}
                    <input type="radio" name="my_tabs_1" class="tab font-bold text-lg px-6" aria-label="Soal {index + 1}" checked={activeTab === (index + 1)} onchange={() => activeTab = (index + 1)} />
                {/each}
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
                        <textarea bind:value={totalSoal[activeTab - 1].question_text} class="textarea textarea-ghost w-full text-lg font-medium resize-y p-0 focus:bg-transparent" rows="2" placeholder="Ketik pertanyaan Soal {activeTab} di sini..."></textarea>
                    </div>
                </div>
                <div class="flex flex-col w-full gap-4">
                    {#each ['A', 'B', 'C', 'D', 'E'] as opsi}
                        <div class="flex flex-col sm:flex-row items-center gap-3 w-full bg-base-200 p-2 rounded-xl border border-base-300 focus-within:border-primary transition-colors">
                            <span class="font-bold text-lg ml-2">{opsi}.</span>
                            <input bind:value={totalSoal[activeTab - 1][`choice_${opsi.toLowerCase()}`]} type="text" placeholder="Teks jawaban opsi {opsi}" class="input input-ghost w-full focus:bg-transparent" />
                            <div class="divider divider-horizontal m-0 hidden sm:flex"></div>
                            <div class="inline-flex items-center gap-2 shrink-0 sm:mr-4">
                                <label for="switch_{activeTab}_{opsi}" class="text-base-content/60 text-xs font-bold cursor-pointer">Salah</label>
                                <div class="relative inline-block w-11 h-5">
                                    <input bind:group={totalSoal[activeTab - 1].correct_choice} id="switch_{activeTab}_{opsi}" type="radio" name="kunci_{activeTab}" value={opsi} class="peer appearance-none w-11 h-5 bg-base-300 rounded-full checked:bg-success cursor-pointer transition-colors duration-300" />
                                    <label for="switch_{activeTab}_{opsi}" class="absolute top-0 left-0 w-5 h-5 bg-base-100 rounded-full border border-base-300 shadow-sm transition-transform duration-300 peer-checked:translate-x-6 peer-checked:border-success cursor-pointer"></label>
                                </div>
                                <label for="switch_{activeTab}_{opsi}" class="text-base-content/60 text-xs font-bold cursor-pointer">Benar</label>
                            </div>
                        </div>
                    {/each}
                </div>
                <div class="divider mt-12 mb-6">Navigasi</div>
                <div class="flex justify-center w-full">
                    <div class="join grid grid-cols-2 w-64 shadow-sm">
                        <button class="join-item btn btn-outline" disabled={activeTab === 1} onclick={() => activeTab -= 1}>Sebelumnya</button>
                        <button class="join-item btn btn-outline" disabled={activeTab === totalSoal.length} onclick={() => activeTab += 1}>Selanjutnya</button>
                    </div>
                </div>
            </div>

            <div class="fab fab-bottom fab-end fixed bottom-8 right-8 z-50">
                <div tabindex="0" role="button" class="btn btn-lg btn-circle btn-accent shadow-2xl"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" class="size-8"><path stroke-linecap="round" stroke-linejoin="round" d="M12 4.5v15m7.5-7.5h-15" /></svg></div>
                <button onclick={tambahSoal} class="btn btn-circle tooltip tooltip-left" data-tip="Tambah Soal Baru"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" class="size-6"><path stroke-linecap="round" stroke-linejoin="round" d="M19.5 14.25v-2.625a3.375 3.375 0 0 0-3.375-3.375h-1.5A1.125 1.125 0 0 1 13.5 7.125v-1.5a3.375 3.375 0 0 0-3.375-3.375H8.25m0 12.75h7.5m-7.5 3H12M10.5 2.25H5.625c-.621 0-1.125.504-1.125 1.125v17.25c0 .621.504 1.125 1.125 1.125h12.75c.621 0 1.125-.504 1.125-1.125V11.25a9 9 0 0 0-9-9Z" /></svg></button>
            </div>
        {/if}
    </main>
</div>