<script lang="ts">
    /**
     * Pembungkus reveal.js. Polanya mencontoh sveltekit-presentation-template,
     * tapi ditulis ulang untuk Svelte 5 (runes + snippet) dengan dua perbedaan
     * yang disengaja:
     *
     * 1. Deck-nya di-`destroy()` saat komponen dilepas. Template aslinya tidak,
     *    karena di sana presentasi cuma satu halaman. Di aplikasi ini instruktur
     *    keluar-masuk daftar deck, jadi tanpa destroy() instance Reveal beserta
     *    listener keyboard globalnya menumpuk dan slide jadi meloncat sendiri.
     *
     * 2. Tema bawaan reveal TIDAK diimpor. Berkas tema (mis. black.css) berukuran
     *    575KB karena menyematkan font base64 untuk tipografi slide -- percuma di
     *    sini, sebab isi slide kita gambar hasil render PDF, bukan teks.
     */
    import { onMount, type Snippet } from 'svelte';
    import Reveal from 'reveal.js';
    // Jalurnya `reveal.js/reveal.css`, BUKAN `reveal.js/dist/reveal.css` seperti
    // pada template lama: exports map di reveal.js v6 hanya membuka nama pendek,
    // jadi jalur `dist/...` gagal di-resolve saat build.
    import 'reveal.js/reveal.css';

    let {
        children,
        onready,
        // Ukuran panggung mengikuti ukuran asli halaman PDF. Kalau dipatok 16:9,
        // deck 4:3 (masih umum pada materi lama) akan terpotong bagian bawahnya.
        width = 1600,
        height = 900
    }: {
        children: Snippet;
        onready?: (deck: any) => void;
        width?: number;
        height?: number;
    } = $props();

    let container: HTMLDivElement;

    onMount(() => {
        const deck = new Reveal(container, {
            width,
            height,
            margin: 0,
            minScale: 0.2,
            maxScale: 2.0,

            controls: true,
            progress: true,
            slideNumber: 'c/t',
            // Perataan tengah diserahkan ke flexbox di blok CSS bawah. Kalau reveal
            // ikut menghitung posisi vertikal sendiri, hasilnya bentrok dengan
            // gambar yang tingginya mengikuti rasio halaman.
            center: false,
            // `hash: false` supaya URL tidak dipenuhi #/3 saat instruktur menggeser
            // slide -- tombol kembali browser tetap membawa pulang ke daftar deck.
            hash: false,
            keyboard: true,
            touch: true,
            transition: 'slide'
        });

        deck.initialize().then(() => onready?.(deck));

        return () => {
            try {
                deck.destroy();
            } catch {
                // Sudah terlepas duluan -- tidak perlu diributkan.
            }
        };
    });
</script>

<div class="reveal" bind:this={container}>
    <div class="slides">
        {@render children()}
    </div>
</div>

<style>
    /* Latar gelap ala tema bawaan, tapi belasan baris alih-alih 575KB. */
    .reveal {
        width: 100%;
        height: 100%;
        background: #111;
    }

    /* Tiap slide mengisi penuh tinggi panggung dan menaruh gambarnya di tengah.
       Tanpa ini tinggi elemen section mengikuti isinya, sehingga halaman yang
       lebih tinggi dari panggung terpotong alih-alih dikecilkan. */
    .reveal :global(.slides section) {
        height: 100%;
        display: flex;
        align-items: center;
        justify-content: center;
        padding: 0;
    }

    /* Pengaman untuk deck yang ukuran halamannya tidak seragam: gambar boleh
       mengecil agar muat, tapi tidak pernah melar melewati panggung. */
    .reveal :global(.slides section img) {
        max-width: 100%;
        max-height: 100%;
        width: auto;
        height: auto;
        object-fit: contain;
    }
</style>
