<script lang="ts">
    import { onMount } from 'svelte';
    import { goto } from '$app/navigation';
    import { page } from '$app/stores';
    import { authStore } from '$lib/stores/auth.svelte';
    import { showAppModal } from '$lib/stores/modal.svelte';
    import { sesiHabis } from '$lib/session';
    import { PUBLIC_API_URL } from '$env/static/public';
    import { ArrowLeft, Maximize, Presentation as PresentationIcon } from 'lucide-svelte';
    import Presentation from '$lib/deck/Presentation.svelte';
    import Slide from '$lib/deck/Slide.svelte';

    const API_URL = PUBLIC_API_URL + '/admin';
    const deckId = $page.params.id;

    let judul = $state('');
    let slides = $state<any[]>([]);
    let sudahMemuat = $state(false);
    let panggung = $state<HTMLDivElement | null>(null);

    // Ukuran panggung diambil dari ukuran asli PNG hasil render, bukan dipatok
    // 16:9 -- materi 4:3 masih banyak, dan kalau dipaksa 16:9 bagian bawahnya
    // terpotong. Nilai di bawah hanya cadangan kalau pengukuran gagal.
    let lebarSlide = $state(1600);
    let tinggiSlide = $state(900);
    let ukuranSiap = $state(false);

    function ukurSlidePertama(url: string) {
        const gambar = new Image();
        gambar.onload = () => {
            if (gambar.naturalWidth > 0 && gambar.naturalHeight > 0) {
                lebarSlide = gambar.naturalWidth;
                tinggiSlide = gambar.naturalHeight;
            }
            ukuranSiap = true;
        };
        // Gagal memuat bukan alasan menahan tayangan -- pakai rasio cadangan.
        gambar.onerror = () => (ukuranSiap = true);
        gambar.src = url;
    }

    onMount(() => {
        if (!authStore.isLoggedIn) {
            goto('/login');
        } else if (authStore.user?.role !== 'admin') {
            goto('/dashboard');
        } else {
            ambilDeck();
        }
    });

    async function ambilDeck() {
        try {
            const res = await fetch(`${API_URL}/presentations/${deckId}`, {
                headers: { Authorization: `Bearer ${authStore.token}` }
            });
            if (sesiHabis(res.status)) return;

            const json = await res.json();
            if (json.success) {
                judul = json.data.presentation.title;
                slides = json.data.slides || [];
                if (slides.length > 0) ukurSlidePertama(slides[0].image_url);
                else ukuranSiap = true;
            } else {
                showAppModal('Error', json.error || 'Presentasi tidak ditemukan.');
            }
        } catch {
            showAppModal('Error', 'Koneksi ke server gagal.');
        } finally {
            sudahMemuat = true;
        }
    }

    function layarPenuh() {
        panggung?.requestFullscreen?.();
    }
</script>

<svelte:head>
    <title>{judul || 'Presentasi'}</title>
</svelte:head>

<div class="mb-6 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
    <div class="flex items-center gap-3">
        <button class="btn btn-ghost btn-square" onclick={() => goto('/presentasi')} aria-label="Kembali">
            <ArrowLeft class="size-5" />
        </button>
        <div>
            <h1 class="text-2xl font-extrabold text-base-content leading-tight">{judul || 'Memuat...'}</h1>
            {#if slides.length > 0}
                <p class="text-sm text-base-content/60">{slides.length} halaman</p>
            {/if}
        </div>
    </div>

    {#if slides.length > 0}
        <button class="btn btn-primary shadow-lg" onclick={layarPenuh}>
            <Maximize class="size-5" />
            Tayangkan Layar Penuh
        </button>
    {/if}
</div>

{#if !sudahMemuat || (slides.length > 0 && !ukuranSiap)}
    <div class="flex items-center justify-center h-96">
        <span class="loading loading-spinner loading-lg text-primary"></span>
    </div>
{:else if slides.length === 0}
    <div class="flex flex-col items-center justify-center h-96 border-2 border-dashed border-base-300 rounded-box text-base-content/50 gap-2">
        <PresentationIcon class="size-10" />
        <p class="text-lg font-medium">Presentasi ini tidak memiliki halaman</p>
    </div>
{:else}
    <!-- Panggung tayang. Rasionya mengikuti ukuran asli halaman PDF, dan elemen ini
         pula yang dikirim ke mode layar penuh saat diproyeksikan.

         Tingginya dibatasi supaya deck potret (mis. A4 tegak) tidak menjulang
         melewati layar dan memaksa instruktur menggulir saat menjelaskan. Kalau
         batas itu yang menang, reveal mengecilkan slide sendiri dan menyisakan
         bidang hitam di kiri-kanan -- halamannya tetap utuh. -->
    <div
        bind:this={panggung}
        class="panggung w-full rounded-box overflow-hidden shadow-2xl border border-base-300 bg-black"
        style="aspect-ratio: {lebarSlide} / {tinggiSlide}; max-height: 78vh;"
    >
        <Presentation width={lebarSlide} height={tinggiSlide}>
            {#each slides as slide (slide.id)}
                <Slide>
                    <!-- Ukuran diatur CSS di Presentation.svelte; w-full/h-full sengaja
                         tidak dipakai supaya gambar tidak dipaksa melar. -->
                    <img src={slide.image_url} alt="Halaman {slide.order_index + 1}" />
                </Slide>
            {/each}
        </Presentation>
    </div>

    <p class="text-sm text-base-content/60 mt-4 text-center">
        Gunakan tombol panah &larr; &rarr; atau spasi untuk berpindah halaman. Tekan
        <kbd class="kbd kbd-sm">Esc</kbd> untuk melihat semua halaman sekaligus.
    </p>
{/if}

<style>
    /* Saat diproyeksikan, seluruh layar harus terpakai. Batas tinggi 78vh dan
       rasio tetap di atribut style hanya masuk akal selama panggungnya menumpang
       di dalam halaman; kalau ikut berlaku di layar penuh, slide menyusut jadi
       78% tinggi layar dan tulisannya mengecil tanpa alasan.

       !important diperlukan karena aturan di sini harus mengalahkan atribut style
       inline, yang nilainya dihitung dari ukuran halaman PDF. */
    .panggung:fullscreen {
        max-height: none !important;
        aspect-ratio: auto !important;
        width: 100%;
        height: 100%;
        border: none;
        border-radius: 0;
        box-shadow: none;
    }
</style>
