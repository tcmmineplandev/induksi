<script lang="ts">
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
      <svg xmlns="http://www.w3.org/2000/svg" class="size-3 fill-slate-500 shrink-0" viewBox="0 0 512 512"
         aria-hidden="true">
         <path
            d="M511 138.2c-3-13.8-11.2-23.1-25.2-27-15.3-4.3-28 .4-38.8 11.3-41.9 42-83.7 84.1-125.5 126.2-21 21-42.2 41.9-65.4 65L64.7 122.3c-16-16-38.8-16.9-53.6-2.8s-15 38 .6 53.7C83.9 245.8 156.4 318.3 229 390.5c15.8 15.7 38 16.1 53.5.6 73-72.5 145.7-145.2 218.2-218.1 9.5-9.6 13.3-21.4 10.3-34.8"
            data-original="#000000" />
      </svg>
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
            <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 192.904 192.904" class="size-4 fill-slate-400 ml-auto shrink-0"
               aria-hidden="true">
               <path
                  d="m190.707 180.101-47.078-47.077c11.702-14.072 18.752-32.142 18.752-51.831C162.381 36.423 125.959 0 81.191 0 36.422 0 0 36.423 0 81.193c0 44.767 36.422 81.187 81.191 81.187 19.688 0 37.759-7.049 51.831-18.751l47.079 47.078a7.474 7.474 0 0 0 5.303 2.197 7.498 7.498 0 0 0 5.303-12.803zM15 81.193C15 44.694 44.693 15 81.191 15c36.497 0 66.189 29.694 66.189 66.193 0 36.496-29.692 66.187-66.189 66.187C44.693 147.38 15 117.689 15 81.193z">
               </path>
            </svg>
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
