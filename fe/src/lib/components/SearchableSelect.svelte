<script lang="ts">
    import { ChevronDown, Search } from 'lucide-svelte';
    let { 
        options = [], 
        value = $bindable(), 
        placeholder = "Pilih...",
        direction = "down"
    } = $props<{
        options: string[];
        value: string;
        placeholder?: string;
        direction?: "down" | "up";
    }>();
    
    let searchQuery = $state('');
    let isOpen = $state(false);
    
    let filteredOptions = $derived(
        options.filter((opt: string) => opt.toLowerCase().includes(searchQuery.toLowerCase()))
    );

    function selectOption(opt: string) {
        value = opt;
        isOpen = false;
        searchQuery = '';
    }

    function toggleDropdown() {
        isOpen = !isOpen;
        if (isOpen) {
            searchQuery = '';
        }
    }
</script>

<div class="relative w-full">
   <button type="button" onclick={toggleDropdown} aria-haspopup="true" aria-expanded={isOpen}
      class="px-3.5 py-2 w-full text-base-content text-sm font-semibold rounded-md flex items-center justify-between gap-2 cursor-pointer bg-base-100 border border-base-300 transition-colors hover:bg-base-200 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary">
      <span class={value ? 'truncate' : 'text-base-content/60 truncate font-normal'}>{value || placeholder}</span>
      <ChevronDown class="size-4 text-slate-500 shrink-0" />
   </button>

   {#if isOpen}
   <div 
      class="absolute left-0 right-0 {direction === 'up' ? 'bottom-full mb-2' : 'top-full mt-2'} p-2 w-full bg-base-100 border border-base-300 rounded-md shadow-lg z-[100] overflow-hidden">
      
      <form class="mb-2" role="search" onsubmit={(e) => e.preventDefault()}>
         <div
            class="flex items-center gap-2.5 px-3 py-2 rounded-md bg-base-100 border border-base-300 focus-within:border-primary focus-within:ring-1 focus-within:ring-primary">
            <label for="search" class="sr-only">Search</label>
            <input type="search" bind:value={searchQuery} placeholder="Search..." 
               class="text-sm text-base-content w-full outline-none bg-transparent" />
            <Search class="size-4 text-slate-400 ml-auto shrink-0" />
         </div>
      </form>

      <ul class="text-base-content text-sm font-medium max-h-60 overflow-y-auto pr-1">
         {#each filteredOptions as opt}
         <li>
            <button type="button" onclick={() => selectOption(opt)}
               class="dropdown-item w-full p-2 text-left flex items-center gap-2 rounded-md cursor-pointer transition-colors hover:text-base-content hover:bg-base-200 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary {value === opt ? 'bg-base-200 text-base-content' : ''}">
               {opt}
            </button>
         </li>
         {:else}
         <li>
            <div class="w-full p-2 text-center text-base-content/60 italic">Tidak ditemukan</div>
         </li>
         {/each}
      </ul>
   </div>
   {/if}
</div>

{#if isOpen}
    <!-- svelte-ignore a11y_click_events_have_key_events -->
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="fixed inset-0 z-[90]" onclick={() => isOpen = false}></div>
{/if}
