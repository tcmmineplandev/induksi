<script lang="ts">
    import bwipjs from 'bwip-js/browser';
    import { goto } from '$app/navigation';
    import { Maximize2 } from 'lucide-svelte';

    let { value = '', size = 180, onclick } = $props<{
        value: string;
        size?: number;
        onclick?: (value: string) => void;
    }>();

    let canvasEl: HTMLCanvasElement | undefined;

    $effect(() => {
        if (canvasEl && value) {
            try {
                bwipjs.toCanvas(canvasEl, {
                    bcid: 'qrcode',
                    text: value,
                    scale: size >= 600 ? 6 : 4,
                    includetext: false,
                    paddingwidth: 10,
                    paddingheight: 10
                });
            } catch (err) {
                console.error('Gagal membuat QR code:', err);
            }
        }
    });

    function handleClick() {
        if (onclick) {
            onclick(value);
        } else {
            goto(`/qr/${encodeURIComponent(value)}`);
        }
    }
</script>

<button type="button" onclick={handleClick} title="Perbesar QR Code" class="group relative inline-block cursor-pointer bg-transparent border-none p-0">
    <canvas bind:this={canvasEl} style="width: {size}px; height: {size}px;" />
    <span class="absolute bottom-1 right-1 bg-base-100/95 rounded-full p-1.5 shadow-md border border-base-300 opacity-0 group-hover:opacity-100 group-focus-visible:opacity-100 transition-opacity duration-200">
        <Maximize2 class="size-4 text-primary" />
    </span>
</button>
