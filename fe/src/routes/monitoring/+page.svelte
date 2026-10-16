<script lang="ts">
    import { goto } from '$app/navigation';
    import { onMount, onDestroy } from 'svelte';
    import { authStore } from '$lib/stores/auth.svelte';
    import { showAppModal, showAppConfirm } from '$lib/stores/modal.svelte';
    import { PUBLIC_API_URL } from '$env/static/public';
    import { driver } from 'driver.js';
    import 'driver.js/dist/driver.css';
    import { Trash2, Inbox, Check, Copy } from 'lucide-svelte';
    import QrCode from '$lib/components/QrCode.svelte';
    import { copyToClipboard } from '$lib/clipboard';
    import { sesiHabis } from '$lib/session';

    const API_URL = PUBLIC_API_URL + '/admin';

    // State for Sessions (Rooms) fetched from backend
    let activeSessions = $state<any[]>([]);
    let selectedSessions = $state<number[]>([]); // To store selected session real_ids for deletion
    let intervalId: any;

    async function loadSessions() {
        try {
            const res = await fetch(`${API_URL}/sessions`, {
                headers: { 'Authorization': `Bearer ${authStore.token}` }
            });
            if (sesiHabis(res.status)) return;
            const data = await res.json();
            
            if (data.success) {
                // Map backend data to UI format
                activeSessions = data.data.map((session: any) => {
                    const mappedAvatars = (session.avatars || []).map((a: any) => ({
                        img: a.img ? (a.img.startsWith('http') ? a.img : `${PUBLIC_API_URL.replace('/api', '')}/${a.img}`) : '',
                        initials: a.initials || ''
                    }));
                    
                    return {
                        id: session.code, // The real 6-digit alphanumeric code
                        real_id: session.id,
                        title: session.title,
                        type: 'pelatihan', // Placeholder default
                        is_active: session.is_active !== undefined ? session.is_active : true,
                        is_finished: session.is_finished || false,
                        participants_count: session.participants_count || 0,
                        avatars: mappedAvatars,
                        extra_count: session.extra_count || 0
                    };
                });
                restoreModal();
            }
        } catch (error) {
            console.error("Gagal mengambil data monitoring:", error);
        }
    }

    onMount(() => {
        loadSessions();
        intervalId = setInterval(loadSessions, 5000);
    });

    onDestroy(() => {
        clearInterval(intervalId);
    });

    function openQrLarge(code: string) {
        sessionStorage.setItem('qr_return', JSON.stringify({ route: '/monitoring', modalId: `modal_code_${code}` }));
        goto(`/qr/${encodeURIComponent(code)}`);
    }

    function restoreModal() {
        const raw = sessionStorage.getItem('qr_return');
        if (!raw) return;
        sessionStorage.removeItem('qr_return');
        try {
            const { modalId } = JSON.parse(raw);
            setTimeout(() => {
                (document.getElementById(modalId) as HTMLDialogElement)?.showModal();
            }, 0);
        } catch (e) {
            console.error('Gagal memulihkan modal:', e);
        }
    }

    let isTourInitialized = false;

    $effect(() => {
        if (authStore.user?.role === 'admin' && !isTourInitialized) {
            const hasSeenMonitoringEmptyTour = localStorage.getItem('hasSeenAdminMonitoringEmptyTour');
            const hasSeenMonitoringPopulatedTour = localStorage.getItem('hasSeenAdminMonitoringPopulatedTour');

            if (activeSessions.length === 0 && !hasSeenMonitoringEmptyTour) {
                isTourInitialized = true;
                setTimeout(() => {
                    const driverObj = driver({
                        showProgress: true,
                        nextBtnText: 'Mengerti',
                        prevBtnText: '&larr; Kembali',
                        doneBtnText: 'Selesai',
                        steps: [
                            {
                                element: '#tour-monitoring-empty',
                                popover: { title: 'Belum Ada Sesi', description: 'Saat ini belum ada sesi ujian yang berjalan. Silakan ke menu Modul Pelatihan terlebih dahulu dan klik "Buat Kunci Room" untuk memulai kelas.', side: 'top', align: 'center' }
                            }
                        ],
                        onDestroyStarted: () => {
                            driverObj.destroy();
                            localStorage.setItem('hasSeenAdminMonitoringEmptyTour', 'true');
                        }
                    });
                    driverObj.drive();
                }, 1000);
            } else if (activeSessions.length > 0 && !hasSeenMonitoringPopulatedTour) {
                isTourInitialized = true;
                setTimeout(() => {
                    const driverObj = driver({
                        showProgress: true,
                        nextBtnText: 'Mengerti',
                        prevBtnText: '&larr; Kembali',
                        doneBtnText: 'Selesai',
                        steps: [
                            {
                                element: '#tour-tabel-monitoring',
                                popover: { title: 'Daftar Sesi Aktif', description: 'Ini adalah daftar sesi ruang ujian Anda. Klik salah satu kartu ini untuk melihat progres peserta ujian secara Real-time.', side: 'top', align: 'start' }
                            }
                        ],
                        onDestroyStarted: () => {
                            driverObj.destroy();
                            localStorage.setItem('hasSeenAdminMonitoringPopulatedTour', 'true');
                        }
                    });
                    driverObj.drive();
                }, 1000);
            }
        }
    });

    async function deleteSelectedSessions() {
        if (selectedSessions.length === 0) return;
        const confirmDelete = await showAppConfirm("Tutup & Arsipkan Sesi", `Apakah Anda yakin ingin menutup dan mengarsipkan ${selectedSessions.length} sesi ini ke Log History?`);
        if (!confirmDelete) return;

        try {
            const res = await fetch(`${API_URL}/sessions`, {
                method: 'DELETE',
                headers: { 
                    'Authorization': `Bearer ${authStore.token}`,
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify({ session_ids: selectedSessions })
            });
            if (sesiHabis(res.status)) return;
            const data = await res.json();
            
            if (data.success) {
                // Remove deleted sessions from UI
                activeSessions = activeSessions.filter(s => !selectedSessions.includes(s.real_id));
                selectedSessions = [];
            } else {
                showAppModal("Error", data.message || 'Gagal menghapus sesi');
            }
        } catch (error) {
            console.error("Gagal menghapus sesi:", error);
            showAppModal("Error", 'Terjadi kesalahan saat menghapus sesi');
        }
    }

    async function toggleSession(sessionId: number, currentStatus: boolean) {
        try {
            const res = await fetch(`${API_URL}/sessions/${sessionId}/toggle`, {
                method: 'PUT',
                headers: { 
                    'Authorization': `Bearer ${authStore.token}`,
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify({ is_active: currentStatus })
            });
            if (sesiHabis(res.status)) return;
            const data = await res.json();
            if (!data.success) {
                alert(data.message || 'Gagal mengubah status sesi');
                // Revert state if failed
                const sessionIndex = activeSessions.findIndex(s => s.real_id === sessionId);
                if (sessionIndex !== -1) {
                    activeSessions[sessionIndex].is_active = !currentStatus;
                }
            }
        } catch (error) {
            console.error("Gagal mengubah status sesi:", error);
            // Revert state if failed
            const sessionIndex = activeSessions.findIndex(s => s.real_id === sessionId);
            if (sessionIndex !== -1) {
                activeSessions[sessionIndex].is_active = !currentStatus;
            }
        }
    }

    let copiedCode = $state('');
    function handleCopy(code: string) {
        copyToClipboard(code).then(() => {
            copiedCode = code;
            setTimeout(() => { copiedCode = ''; }, 2000);
        });
    }</script>

<svelte:head>
    <title>Monitoring Room | SADAR</title>
</svelte:head>

<div class="mb-8 flex justify-between items-start">
    <div>
        <h1 class="text-3xl font-extrabold text-base-content tracking-tight">Monitoring Room</h1>
        <p class="text-base-content/70 mt-1 max-w-lg">Pantau status kelas pelatihan secara real-time dan lihat progress peserta ujian.</p>
    </div>
    <div class="flex gap-2">
        <button class="btn btn-outline btn-error btn-sm px-6" disabled={selectedSessions.length === 0} onclick={deleteSelectedSessions}>
            <Trash2 class="h-4 w-4 mr-1" />
            Tutup & Arsipkan
        </button>
    </div>
</div>

{#if activeSessions.length === 0}
    <div id="tour-monitoring-empty" class="flex flex-col items-center justify-center h-64 border-2 border-dashed border-base-300 rounded-box text-base-content/50 bg-base-100/50">
        <Inbox class="h-12 w-12 mb-4 text-base-content/30" />
        <p class="text-lg font-medium text-base-content/70">Belum ada Sesi Pelatihan aktif</p>
        <p class="text-sm mt-1">Masuk ke halaman <span class="font-bold">Modul Pelatihan</span> lalu klik "Buat Kunci Room" untuk memulai.</p>
    </div>
{:else}
    <div class="flex flex-wrap gap-6" id="tour-tabel-monitoring">
    {#each activeSessions as session}
        <div class="card card-border bg-base-100 w-80 shadow-md hover:shadow-xl hover:border-primary transition-all relative">
            <div class="absolute top-4 right-4 z-10">
                <input type="checkbox" class="checkbox checkbox-primary checkbox-sm rounded-md" value={session.real_id} bind:group={selectedSessions} />
            </div>
            <div class="card-body p-5">
                <!-- Header Card -->
                <div class="flex justify-between items-center mb-3 pr-6 gap-2">
                    <div class="flex-1 min-w-0">
                        <div class="badge badge-primary badge-sm px-3 py-3 font-semibold shadow-sm max-w-full" title={session.title}>
                            <span class="truncate block w-full text-left">{session.title}</span>
                        </div>
                    </div>
                    <div class="flex items-center gap-2 shrink-0">
                        <span class="text-xs font-bold {session.is_finished ? 'text-error' : (session.is_active ? 'text-success animate-pulse' : 'text-base-content/40')} uppercase tracking-wider">
                            {session.is_finished ? 'SELESAI' : (session.is_active ? 'ON' : 'OFF')}
                        </span>
                        <input type="checkbox" class="toggle toggle-success toggle-sm" disabled={session.is_finished} title={session.is_finished ? 'Sesi ini telah dikunci permanen karena semua peserta sudah selesai.' : ''} bind:checked={session.is_active} onchange={() => toggleSession(session.real_id, session.is_active)} />
                    </div>
                </div>
                
                <!-- Body Card: Avatars where title used to be -->
                <div class="mt-2 mb-1 min-h-[40px]">
                    <div class="avatar-group -space-x-4 flex">
                        {#each session.avatars as avatar}
                            {#if avatar.img}
                                <div class="avatar border-2 border-base-100" style="width: 2.5rem; height: 2.5rem; border-radius: 9999px; overflow: hidden;">
                                    <div class="w-full h-full">
                                        <img src={avatar.img} alt="Avatar" class="w-full h-full object-cover" />
                                    </div>
                                </div>
                            {:else}
                                <div class="avatar avatar-placeholder border-2 border-base-100" style="width: 2.5rem; height: 2.5rem; border-radius: 9999px; overflow: hidden;">
                                    <div class="bg-neutral text-neutral-content w-full h-full flex items-center justify-center text-xs font-semibold">
                                        <span>{avatar.initials}</span>
                                    </div>
                                </div>
                            {/if}
                        {/each}
                        {#if session.extra_count > 0}
                            <div class="avatar placeholder border-2 border-base-100" style="width: 2.5rem; height: 2.5rem; border-radius: 9999px; overflow: hidden;">
                                <div class="bg-neutral text-neutral-content w-full h-full flex items-center justify-center text-xs font-bold">
                                    <span>+{session.extra_count}</span>
                                </div>
                            </div>
                        {/if}
                    </div>
                </div>
                
                <div class="flex items-center gap-2 mb-4 mt-2">
                    <p class="text-sm text-base-content/60 font-mono">ID: {session.id}</p>
                    <button class="btn btn-ghost btn-xs btn-square" onclick={() => handleCopy(session.id)} title="Copy Code">
                        {#if copiedCode === session.id}
                            <Check class="h-4 w-4 text-success" />
                        {:else}
                            <Copy class="h-4 w-4 text-base-content/50" />
                        {/if}
                    </button>
                    {#if copiedCode === session.id}
                        <span class="text-xs text-success font-bold">Disalin!</span>
                    {/if}
                </div>

                <div class="card-actions flex-nowrap justify-between items-center mt-5">
                    <button onclick={() => (document.getElementById(`modal_code_${session.id}`) as HTMLDialogElement)?.showModal()} class="btn btn-outline btn-sm">Detail Code</button>
                    <button onclick={() => goto(`/monitoring/${session.id}`)} class="btn btn-primary btn-sm">Pantau Sesi</button>
                </div>
            </div>
        </div>

        <!-- Modal Detail Code for each session -->
        <dialog id="modal_code_{session.id}" class="modal modal-bottom sm:modal-middle">
            <div class="modal-box">
                <h3 class="text-lg font-bold text-base-content">{session.title}</h3>
                <p class="text-sm text-base-content/70 mt-1">Bagikan kode akses ini kepada peserta pelatihan.</p>
                
                <div class="bg-base-200/50 rounded-xl p-6 mt-6 border border-base-200 flex flex-col items-center justify-center relative">
                    <p class="text-xs uppercase font-bold text-base-content/50 tracking-widest mb-2">Room Code</p>
                    <div class="flex items-center gap-3">
                        <p class="text-4xl font-black text-primary tracking-[0.2em] font-mono">{session.id}</p>
                        <button class="btn btn-ghost btn-circle" onclick={() => handleCopy(session.id)} title="Copy Code">
                            {#if copiedCode === session.id}
                                <Check class="h-6 w-6 text-success" />
                            {:else}
                                <Copy class="h-6 w-6 text-base-content/50 hover:text-primary transition-colors" />
                            {/if}
                        </button>
                    </div>
                    {#if copiedCode === session.id}
                        <span class="text-sm text-success font-bold mt-2 absolute bottom-2">Berhasil disalin!</span>
                    {/if}
                    <div class="mt-4 flex flex-col items-center gap-1">
                        <QrCode value={session.id} size={160} onclick={openQrLarge} />
                        <p class="text-[0.6rem] uppercase font-bold text-base-content/50 tracking-widest mt-1">Scan QR Code</p>
                    </div>
                </div>
                
                <!-- Moved Avatars into the modal -->
                <div>
                    <p class="text-xs font-semibold uppercase opacity-50 mb-3">Peserta Tergabung ({session.participants_count})</p>
                    <div class="avatar-group -space-x-3">
                        {#each session.avatars as avatar}
                            {#if avatar.img}
                                <div class="avatar border-[2px] border-base-100 rounded-full overflow-hidden shadow-sm" style="width: 2.5rem; height: 2.5rem;">
                                    <img src={avatar.img} alt="Avatar" class="w-full h-full object-cover" />
                                </div>
                            {:else}
                                <div class="avatar avatar-placeholder border-[2px] border-base-100 rounded-full overflow-hidden shadow-sm" style="width: 2.5rem; height: 2.5rem;">
                                    <div class="bg-neutral text-neutral-content w-full h-full flex items-center justify-center">
                                        <span class="text-xs font-semibold">{avatar.initials}</span>
                                    </div>
                                </div>
                            {/if}
                        {/each}
                        
                        {#if session.extra_count > 0}
                            <div class="avatar avatar-placeholder border-[2px] border-base-100 rounded-full overflow-hidden shadow-sm" style="width: 2.5rem; height: 2.5rem;">
                                <div class="bg-base-300 text-base-content w-full h-full flex items-center justify-center">
                                    <span class="text-[0.65rem] font-bold">+{session.extra_count}</span>
                                </div>
                            </div>
                        {/if}
                    </div>
                </div>

                <div class="modal-action">
                    <form method="dialog">
                        <button class="btn">Tutup</button>
                    </form>
                </div>
            </div>
            <form method="dialog" class="modal-backdrop">
                <button>close</button>
            </form>
        </dialog>
    {/each}
    </div>
{/if}