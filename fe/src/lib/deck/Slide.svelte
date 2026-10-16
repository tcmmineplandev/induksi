<script lang="ts">
    /**
     * Satu slide. reveal.js mensyaratkan anak langsung `.slides` berupa <section>,
     * jadi komponen ini sengaja tidak menambah elemen pembungkus apa pun.
     */
    import type { Snippet } from 'svelte';

    let { children }: { children: Snippet } = $props();
</script>

<section>
    {@render children()}
</section>
