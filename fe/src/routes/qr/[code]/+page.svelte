<script lang="ts">
    import { page } from '$app/stores';
    import { goto } from '$app/navigation';
    import { QrCode as QrIcon, ChevronLeft, Copy, Check } from 'lucide-svelte';
    import QrCode from '$lib/components/QrCode.svelte';
    import { copyToClipboard } from '$lib/clipboard';

    const code = $page.params.code || '';
    let copied = $state(false);
    let step = $state(0);

    const qrSize = $derived(step % 2 === 0 ? 420 : 720);

    function copyCode() {
        copyToClipboard(code);
        copied = true;
        setTimeout(() => { copied = false; }, 2000);
    }

    function cycleQR() {
        step += 1;
        if (step > 1) {
            const raw = sessionStorage.getItem('qr_return');
            if (raw) {
                try {
                    const { route } = JSON.parse(raw);
                    goto(route || '/monitoring');
                    return;
                } catch (e) {
                    // abaikan, lanjut ke history.back
                }
            }
            history.back();
        }
    }
</script>

<svelte:head>
    <title>QR Code {code} | SADAR</title>
</svelte:head>

<div class={qrSize > 600 ? 'max-w-4xl mx-auto transition-all duration-300' : 'max-w-lg mx-auto transition-all duration-300'}>
    <div class="mb-6 flex items-center gap-4">
        <button onclick={() => history.back()} class="btn btn-circle btn-ghost bg-base-200">
            <ChevronLeft class="size-6" />
        </button>
        <div>
            <h1 class="text-3xl font-extrabold text-base-content">QR Code Sesi</h1>
            <p class="text-base-content/70 mt-1">Perbesar QR code untuk dibagikan atau discan peserta.</p>
        </div>
    </div>

    <div class="card bg-base-100 border border-base-300 shadow-xl">
        <div class="card-body items-center text-center p-8">
            <div class="badge badge-primary badge-lg gap-1 px-4 py-3 font-bold">
                <QrIcon class="size-4" />
                ROOM CODE
            </div>

            <div class="bg-white rounded-2xl p-5 mt-4 shadow-inner border border-base-200">
                <QrCode value={code} size={qrSize} onclick={cycleQR} />
            </div>

            <p class="text-sm text-base-content/60 mt-3">Klik QR code: 420px &#8594; 720px &#8594; kembali ke modal.</p>

            <div class="mt-6 flex items-center gap-3 bg-base-200 p-4 rounded-xl border border-base-300 w-full justify-center">
                <code class="text-3xl font-black text-primary tracking-[0.2em] font-mono">{code}</code>
                <button class="btn btn-ghost btn-circle" title="Salin" onclick={copyCode}>
                    {#if copied}
                        <Check class="size-6 text-success" />
                    {:else}
                        <Copy class="size-6 text-base-content/50 hover:text-primary transition-colors" />
                    {/if}
                </button>
            </div>
            {#if copied}
                <span class="text-sm text-success font-bold">Berhasil disalin!</span>
            {/if}

            <p class="text-sm text-base-content/60 mt-3 max-w-sm">Bagikan QR code ini kepada peserta, lalu peserta menekan "Tambah Materi" di dashboard dan memilih "Scan QR Code".</p>
        </div>
    </div>
</div>
