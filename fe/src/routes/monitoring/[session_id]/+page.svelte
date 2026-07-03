<script lang="ts">
    import { page } from '$app/stores';
    import { goto } from '$app/navigation';

    import { onMount, onDestroy } from 'svelte';
    import { authStore } from '$lib/stores/auth.svelte';
    import { PUBLIC_API_URL } from '$env/static/public';

    const API_URL = PUBLIC_API_URL + '/admin';

    // Retrieve session_id from URL
    const sessionId = $page.params.session_id;

    // Real participant data state
    let participants = $state<any[]>([]);
    let sessionDetail = $state<any>(null);
    let sessionRooms = $state<any[]>([]);
    let isLoading = $state(true);
    let intervalId: ReturnType<typeof setInterval>;

    let currentPage = $state(1);
    let itemsPerPage = $state(10);
    
    let totalPages = $derived(Math.ceil(participants.length / itemsPerPage) || 1);
    let paginatedParticipants = $derived(participants.slice((currentPage - 1) * itemsPerPage, currentPage * itemsPerPage));

    async function loadData() {
        try {
            const res = await fetch(`${API_URL}/sessions/${sessionId}/detail`, {
                headers: { 'Authorization': `Bearer ${authStore.token}` }
            });
            const data = await res.json();
            if (data.success) {
                sessionDetail = data.data.session;
                sessionRooms = data.data.rooms || [];
                
                const rawParticipants = data.data.participants || [];
                participants = rawParticipants.map((p: any) => {
                    const avatarImg = p.avatar ? (p.avatar.startsWith('http') ? p.avatar : `${PUBLIC_API_URL.replace('/api', '')}/${p.avatar}`) : '';
                    
                    const roomsArray = [];
                    for (const sr of sessionRooms) {
                        const roomProgress = p.rooms[sr.id];
                        if (roomProgress) {
                            roomsArray.push(roomProgress);
                        } else {
                            roomsArray.push({
                                room_id: sr.id,
                                title: sr.title,
                                progress: 0,
                                total: 5,
                                score: 0,
                                status: 'Belum Mulai'
                            });
                        }
                    }

                    return {
                        id: p.id,
                        name: p.name,
                        department: p.department,
                        avatar: avatarImg,
                        initials: p.initials,
                        is_online: p.is_online,
                        rooms: roomsArray
                    };
                });
            }
        } catch (error) {
            console.error("Failed to load session detail:", error);
        } finally {
            isLoading = false;
        }
    }

    onMount(() => {
        loadData();
        intervalId = setInterval(loadData, 3000);
    });

    onDestroy(() => {
        if (intervalId) clearInterval(intervalId);
    });

</script>

<svelte:head>
    <title>Sesi {sessionId} | Monitoring Room</title>
</svelte:head>

<!-- HEADER & BACK BUTTON -->
<div class="mb-8 flex items-center gap-4">
    <button onclick={() => goto('/monitoring')} class="btn btn-circle btn-ghost bg-base-200">
        <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" class="size-6">
            <path stroke-linecap="round" stroke-linejoin="round" d="M15.75 19.5L8.25 12l7.5-7.5" />
        </svg>
    </button>
    <div>
        <div class="flex items-center gap-3">
            <h1 class="text-3xl font-extrabold text-base-content">Detail Sesi</h1>
            <div class="badge badge-primary font-mono">{sessionId}</div>
        </div>
        <p class="text-base-content/70 mt-1">Pantau progress pengerjaan setiap peserta secara langsung.</p>
    </div>
</div>

<!-- PARTICIPANTS LIST -->
<ul class="list bg-base-100 rounded-box shadow-md p-4">
    
    <div class="flex flex-col sm:flex-row justify-between items-start sm:items-center px-4 pb-4 gap-4 border-b border-base-200">
        <div class="text-xs opacity-60 tracking-wide font-semibold uppercase">Peserta Terdaftar ({participants.length})</div>
        <div class="flex items-center gap-2">
            <span class="text-xs font-semibold opacity-70">Tampilkan</span>
            <select class="select select-bordered select-xs" bind:value={itemsPerPage} onchange={() => currentPage = 1}>
                <option value={10}>10</option>
                <option value={30}>30</option>
                <option value={50}>50</option>
                <option value={70}>70</option>
                <option value={100}>100</option>
            </select>
        </div>
    </div>
    
    {#if isLoading}
        <div class="p-8 flex justify-center"><span class="loading loading-spinner text-primary"></span></div>
    {:else if participants.length === 0}
        <div class="p-8 text-center text-base-content/50">Belum ada peserta yang mendaftar di sesi ini.</div>
    {:else}
        {#each paginatedParticipants as p, i}
            <li class="list-row flex flex-col md:flex-row items-start md:items-center py-4 border-b border-base-200 last:border-0 relative">
                
                <!-- Left side: Index, Avatar, Name -->
                <div class="flex items-center w-full md:w-1/3">
                    <div class="text-4xl font-thin opacity-30 tabular-nums hidden sm:block w-12">{String((currentPage - 1) * itemsPerPage + i + 1).padStart(2, '0')}</div>
                    
                    <div class="relative ml-2">
                        {#if p.avatar}
                            <img class="size-12 rounded-box object-cover" src={p.avatar} alt={p.name}/>
                        {:else}
                            <div class="avatar avatar-placeholder">
                                <div class="bg-neutral text-neutral-content size-12 rounded-box">
                                    <span class="text-lg font-bold">{p.initials}</span>
                                </div>
                            </div>
                        {/if}
                        <!-- Online ping badge -->
                        {#if p.is_online}
                            <div class="absolute -top-2 -right-2">
                                <div class="inline-grid *:[grid-area:1/1]">
                                    <div class="status status-success animate-ping opacity-75 size-3"></div>
                                    <div class="status status-success size-3"></div>
                                </div>
                            </div>
                        {/if}
                    </div>

                    <div class="list-col-grow ml-4">
                        <div class="font-bold text-lg">{p.name}</div>
                        <div class="text-xs uppercase font-semibold opacity-60">
                            {p.department}
                        </div>
                    </div>
                </div>

                <!-- Right side: Vertically stacked rooms -->
                <div class="w-full md:w-2/3 flex flex-col gap-4 mt-4 md:mt-0">
                    {#each p.rooms as roomProgress}
                        <div class="flex flex-col md:flex-row items-center border border-base-200 rounded-lg p-3 bg-base-100 shadow-sm relative">
                            <!-- Room Title and Status Badge inside the card -->
                            <div class="w-full md:w-1/4 flex flex-col mb-2 md:mb-0">
                                <span class="text-[0.65rem] font-extrabold uppercase text-primary truncate w-full" title={roomProgress.title}>{roomProgress.title}</span>
                                <span class="badge badge-xs badge-ghost mt-1 font-semibold truncate max-w-[100px]">{roomProgress.status || 'Belum Mulai'}</span>
                            </div>

                            <!-- Progress Steps -->
                            <div class="w-full md:w-1/2 flex justify-center items-center px-2">
                                <ul class="steps steps-horizontal w-full">
                                    <li class="step {roomProgress.progress >= 1 ? 'step-primary' : ''} text-[0.65rem]">Mulai</li>
                                    <li class="step {roomProgress.progress >= 2 ? 'step-primary' : ''} text-[0.65rem]">25%</li>
                                    <li class="step {roomProgress.progress >= 3 ? 'step-primary' : ''} text-[0.65rem]">50%</li>
                                    <li class="step {roomProgress.progress >= 4 ? 'step-primary' : ''} text-[0.65rem]">75%</li>
                                    <li class="step {roomProgress.progress >= 5 ? 'step-primary' : ''} text-[0.65rem]">100%</li>
                                </ul>
                            </div>

                            <!-- Final Score -->
                            <div class="w-full md:w-1/4 flex justify-end mt-2 md:mt-0">
                                {#if roomProgress.progress >= (roomProgress.total || 5)}
                                    <div class="flex flex-col items-center">
                                        <span class="text-[0.55rem] uppercase font-bold opacity-50 mb-1">Skor</span>
                                        <div class="badge {roomProgress.score >= 70 ? 'badge-success' : 'badge-error'} badge-md h-auto py-1 px-3 shadow-sm">
                                            <span class="text-sm font-extrabold text-white">{Math.round(roomProgress.score)}</span>
                                        </div>
                                    </div>
                                {:else}
                                    <div class="flex flex-col items-center opacity-40">
                                        <span class="text-[0.55rem] uppercase font-bold mb-1">Skor</span>
                                        <div class="badge badge-ghost badge-md h-auto py-1 px-3">
                                            <span class="text-sm font-extrabold">-</span>
                                        </div>
                                    </div>
                                {/if}
                            </div>
                        </div>
                    {/each}
                </div>
                
            </li>
        {/each}
        
        {#if totalPages > 1}
            <div class="flex justify-center p-6 border-t border-base-200">
                <div class="join">
                    <button class="join-item btn btn-sm" disabled={currentPage === 1} onclick={() => currentPage--}>«</button>
                    <button class="join-item btn btn-sm pointer-events-none">Halaman {currentPage} dari {totalPages}</button>
                    <button class="join-item btn btn-sm" disabled={currentPage === totalPages} onclick={() => currentPage++}>»</button>
                </div>
            </div>
        {/if}
    {/if}
</ul>
