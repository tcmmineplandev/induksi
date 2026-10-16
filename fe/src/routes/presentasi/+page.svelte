<script lang="ts">
    import { onMount } from 'svelte';
    import { goto } from '$app/navigation';
    import { authStore } from '$lib/stores/auth.svelte';
    import { showAppModal, showAppConfirm, showAppPrompt } from '$lib/stores/modal.svelte';
    import { sesiHabis } from '$lib/session';
    import { PUBLIC_API_URL } from '$env/static/public';
    import { Trash2, Plus, Play, FileText, Upload } from 'lucide-svelte';

    const API_URL = PUBLIC_API_URL + '/admin';

    let daftarDeck = $state<any[]>([]);
    let sudahMemuat = $state(false);
    let fileInput = $state<HTMLInputElement | null>(null);

    // Unggah punya dua tahap yang lamanya beda jauh: kirim berkas (terukur) lalu
    // konversi di server (tidak terukur, bisa sampai menit untuk deck tebal).
    // Keduanya dibedakan supaya instruktur tidak mengira aplikasinya menggantung.
    let tahapUnggah = $state<'idle' | 'mengirim' | 'mengonversi'>('idle');
    let persenUnggah = $state(0);

    // Drag-drop dipasang di tingkat jendela supaya PDF bisa dijatuhkan di mana saja,
    // bukan cuma tepat di atas satu kotak kecil.
    let sedangDiseret = $state(false);
    // dragenter/dragleave ikut menyala saat kursor melintasi elemen anak, jadi
    // kedalamannya dihitung -- kalau tidak, overlay berkedip saat kursor bergerak.
    let kedalamanSeret = 0;

    function bawaBerkas(e: DragEvent) {
        return Array.from(e.dataTransfer?.types ?? []).includes('Files');
    }

    function seretMasuk(e: DragEvent) {
        if (!bawaBerkas(e) || tahapUnggah !== 'idle') return;
        kedalamanSeret += 1;
        sedangDiseret = true;
    }

    function seretKeluar(e: DragEvent) {
        if (!bawaBerkas(e)) return;
        kedalamanSeret = Math.max(0, kedalamanSeret - 1);
        if (kedalamanSeret === 0) sedangDiseret = false;
    }

    // Wajib preventDefault: tanpa ini browser menolak drop, dan PDF-nya malah
    // dibuka menggantikan halaman aplikasi.
    function seretDiAtas(e: DragEvent) {
        if (!bawaBerkas(e)) return;
        e.preventDefault();
        if (e.dataTransfer) e.dataTransfer.dropEffect = 'copy';
    }

    function jatuhkan(e: DragEvent) {
        if (!bawaBerkas(e)) return;
        e.preventDefault();
        kedalamanSeret = 0;
        sedangDiseret = false;

        if (tahapUnggah !== 'idle') {
            showAppModal('Sedang Sibuk', 'Tunggu unggahan yang sedang berjalan selesai dulu.');
            return;
        }

        const berkas = e.dataTransfer?.files;
        if (!berkas || berkas.length === 0) return;
        if (berkas.length > 1) {
            showAppModal('Satu Berkas Saja', 'Jatuhkan satu PDF dalam satu waktu.');
            return;
        }
        prosesBerkas(berkas[0]);
    }

    onMount(() => {
        if (!authStore.isLoggedIn) {
            goto('/login');
        } else if (authStore.user?.role !== 'admin') {
            goto('/dashboard');
        } else {
            ambilDaftarDeck();
        }
    });

    async function ambilDaftarDeck() {
        try {
            const res = await fetch(`${API_URL}/presentations`, {
                headers: { Authorization: `Bearer ${authStore.token}` }
            });
            if (sesiHabis(res.status)) return;

            const json = await res.json();
            if (json.success) daftarDeck = json.data || [];
            else showAppModal('Error', json.error || 'Gagal memuat daftar presentasi.');
        } catch (err) {
            console.error(err);
            showAppModal('Error', 'Koneksi ke server gagal.');
        } finally {
            sudahMemuat = true;
        }
    }

    async function pilihBerkas(e: Event) {
        const input = e.target as HTMLInputElement;
        const berkas = input.files?.[0];
        // Input direset lebih dulu supaya memilih berkas yang sama dua kali
        // berturut-turut tetap memicu event change.
        input.value = '';
        if (berkas) prosesBerkas(berkas);
    }

    // Jalur bersama tombol (+) dan drag-drop, supaya keduanya memakai validasi
    // dan alur penamaan yang sama persis.
    async function prosesBerkas(berkas: File) {
        // Dialog berkas sudah disaring lewat `accept`, tapi drag-drop tidak menyaring
        // apa pun -- pemeriksaan di sini yang menahan .pptx/.docx sebelum terkirim.
        const namanyaPdf = berkas.name.toLowerCase().endsWith('.pdf');
        if (!namanyaPdf && berkas.type !== 'application/pdf') {
            showAppModal(
                'Format Tidak Didukung',
                `"${berkas.name}" bukan PDF.\n\nKalau materi Anda berupa PowerPoint, simpan dulu sebagai PDF lewat File → Save As → PDF, lalu unggah hasilnya.`
            );
            return;
        }

        const usulanJudul = berkas.name.replace(/\.pdf$/i, '');
        const judul = await showAppPrompt('Beri nama presentasi ini:', usulanJudul);

        // Hanya `null` (dialog dibatalkan) yang membatalkan unggahan. Judul yang
        // dikosongkan sendiri oleh instruktur jatuh kembali ke nama berkas, bukan
        // membatalkan diam-diam.
        if (judul === null) return;

        unggahDeck(berkas, judul.trim() || usulanJudul);
    }

    // Memakai XMLHttpRequest, bukan fetch, semata karena fetch tidak memberi
    // progres unggah -- padahal berkas PDF di sini bisa puluhan MB.
    function unggahDeck(berkas: File, judul: string) {
        const data = new FormData();
        data.append('title', judul);
        data.append('pdf', berkas);

        tahapUnggah = 'mengirim';
        persenUnggah = 0;

        const xhr = new XMLHttpRequest();
        xhr.open('POST', `${API_URL}/presentations`);
        xhr.setRequestHeader('Authorization', `Bearer ${authStore.token}`);

        xhr.upload.onprogress = (ev) => {
            if (!ev.lengthComputable) return;
            persenUnggah = Math.round((ev.loaded / ev.total) * 100);
            // Berkas sudah sampai seluruhnya; sisanya server yang bekerja.
            if (persenUnggah >= 100) tahapUnggah = 'mengonversi';
        };

        xhr.onload = () => {
            tahapUnggah = 'idle';
            if (sesiHabis(xhr.status)) return;

            let json: any = {};
            try {
                json = JSON.parse(xhr.responseText);
            } catch {
                showAppModal('Error', 'Respons server tidak terbaca.');
                return;
            }
            if (xhr.status >= 200 && xhr.status < 300 && json.success) {
                showAppModal('Sukses', `Presentasi "${judul}" berhasil diunggah (${json.data.slides.length} halaman).`);
                ambilDaftarDeck();
            } else {
                showAppModal('Error', json.error || 'Gagal mengunggah presentasi.');
            }
        };

        xhr.onerror = () => {
            tahapUnggah = 'idle';
            showAppModal('Error', 'Koneksi ke server gagal saat mengunggah.');
        };

        xhr.send(data);
    }

    async function hapusDeck(deck: any, event: Event) {
        event.stopPropagation();
        const isOk = await showAppConfirm(
            'Konfirmasi Hapus',
            `Hapus presentasi "${deck.title}" beserta seluruh halamannya?`
        );
        if (!isOk) return;

        try {
            const res = await fetch(`${API_URL}/presentations/${deck.id}`, {
                method: 'DELETE',
                headers: { Authorization: `Bearer ${authStore.token}` }
            });
            if (sesiHabis(res.status)) return;

            const json = await res.json();
            if (json.success) {
                showAppModal('Sukses', 'Presentasi berhasil dihapus.');
                ambilDaftarDeck();
            } else {
                showAppModal('Error', 'Gagal menghapus: ' + json.error);
            }
        } catch {
            showAppModal('Error', 'Koneksi gagal.');
        }
    }
</script>

<svelte:head>
    <title>Presentasi Instruktur</title>
</svelte:head>

<svelte:window
    ondragenter={seretMasuk}
    ondragleave={seretKeluar}
    ondragover={seretDiAtas}
    ondrop={jatuhkan}
/>

{#if sedangDiseret}
    <!-- pointer-events-none supaya overlay tidak mencuri event drop dari window -->
    <div class="fixed inset-0 z-50 pointer-events-none flex items-center justify-center bg-base-100/80 backdrop-blur-sm">
        <div class="border-4 border-dashed border-primary rounded-box px-12 py-10 text-center bg-base-100 shadow-2xl">
            <Upload class="size-14 text-primary mx-auto mb-3" />
            <p class="text-2xl font-extrabold text-base-content">Lepaskan PDF di sini</p>
            <p class="text-base-content/60 mt-1">Satu berkas PDF untuk dijadikan presentasi</p>
        </div>
    </div>
{/if}

<div class="mb-8 flex flex-col md:flex-row md:items-center justify-between gap-4">
    <div>
        <h1 class="text-3xl font-extrabold text-base-content">Presentasi</h1>
        <p class="text-base-content/70 mt-1 max-w-lg">
            Seret berkas PDF ke halaman ini atau pakai tombol (+), lalu tayangkan saat menjelaskan
            ke peserta. Menu ini hanya terlihat oleh admin/instruktur.
        </p>
    </div>
</div>

{#if tahapUnggah !== 'idle'}
    <div class="alert alert-info mb-6 shadow-lg">
        <span class="loading loading-spinner"></span>
        <div class="flex-1">
            {#if tahapUnggah === 'mengirim'}
                <p class="font-bold">Mengunggah berkas... {persenUnggah}%</p>
                <progress class="progress progress-primary w-full mt-2" value={persenUnggah} max="100"></progress>
            {:else}
                <p class="font-bold">Mengonversi halaman PDF menjadi slide...</p>
                <p class="text-sm opacity-70">Deck yang tebal bisa memakan waktu hingga beberapa menit.</p>
            {/if}
        </div>
    </div>
{/if}

{#if !sudahMemuat}
    <div class="flex items-center justify-center h-64">
        <span class="loading loading-spinner loading-lg text-primary"></span>
    </div>
{:else if daftarDeck.length === 0}
    <button
        onclick={() => fileInput?.click()}
        disabled={tahapUnggah !== 'idle'}
        class="w-full flex flex-col items-center justify-center h-64 border-2 border-dashed border-base-300 rounded-box text-base-content/50 gap-2 transition-colors hover:border-primary hover:text-primary cursor-pointer"
    >
        <FileText class="size-10" />
        <p class="text-lg font-medium">Belum ada presentasi</p>
        <p class="text-sm">Seret berkas PDF ke halaman ini, atau klik di sini untuk memilihnya.</p>
    </button>
{:else}
    <div class="flex flex-wrap gap-6">
        {#each daftarDeck as deck}
            <div class="card card-dash bg-base-100 w-80 shadow-md transition-all relative card-hover hover:border-primary">
                <div class="absolute top-4 right-4 z-20 tooltip tooltip-left" data-tip="Hapus Presentasi">
                    <button class="btn btn-ghost btn-sm btn-square text-error" onclick={(e) => hapusDeck(deck, e)}>
                        <Trash2 class="h-5 w-5" />
                    </button>
                </div>
                <button
                    onclick={() => goto(`/presentasi/${deck.id}`)}
                    class="card-body p-5 text-left group w-full cursor-pointer"
                >
                    <div class="badge badge-secondary mb-2">{deck.slide_count} halaman</div>
                    <h2 class="card-title text-xl group-hover:text-primary transition-colors pr-12 leading-tight">
                        {deck.title}
                    </h2>
                    <div class="flex justify-between items-end mt-4 w-full">
                        <span class="inline-flex items-center gap-1 text-xs font-bold text-primary">
                            <Play class="size-4" /> Tayangkan
                        </span>
                        <p class="text-xs opacity-50">
                            {deck.created_at ? deck.created_at.split('T')[0] : '-'}
                        </p>
                    </div>
                </button>
            </div>
        {/each}
    </div>
{/if}

<input
    type="file"
    accept="application/pdf,.pdf"
    class="hidden"
    bind:this={fileInput}
    onchange={pilihBerkas}
/>

<div class="fixed bottom-28 right-8 z-40">
    <button
        class="btn btn-lg btn-circle btn-accent shadow-2xl"
        disabled={tahapUnggah !== 'idle'}
        onclick={() => fileInput?.click()}
        aria-label="Unggah presentasi baru"
    >
        <Plus class="size-8" />
    </button>
</div>
