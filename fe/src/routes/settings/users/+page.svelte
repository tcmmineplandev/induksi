<script lang="ts">
    import { onMount } from 'svelte';
    import { goto } from '$app/navigation';
    import { PUBLIC_API_URL } from '$env/static/public';
    import { authStore } from '$lib/stores/auth.svelte';
    import { showAppModal, showAppConfirm } from '$lib/stores/modal.svelte';
    import { ArrowLeft, Search, XCircle, Check, Trash2 } from 'lucide-svelte';
    import { sesiHabis } from '$lib/session';

    type User = {
        id: number;
        name: string;
        email: string;
        role: string;
        is_profile_complete: boolean;
        is_verified: boolean;
        created_at: string;
    };

    let users: User[] = $state([]);
    let isLoading = $state(true);
    let errorMsg = $state("");

    // Pagination & Search state
    let searchQuery = $state("");
    let currentPage = $state(1);
    let pageSize = $state(10);

    let filteredUsers = $derived(
        users.filter(u => 
            u.name.toLowerCase().includes(searchQuery.toLowerCase()) || 
            u.email.toLowerCase().includes(searchQuery.toLowerCase())
        )
    );

    let totalPages = $derived(Math.max(1, Math.ceil(filteredUsers.length / pageSize)));
    
    let paginatedUsers = $derived(
        filteredUsers.slice((currentPage - 1) * pageSize, currentPage * pageSize)
    );

    // Reset page to 1 when search changes
    $effect(() => {
        if (searchQuery) {
            currentPage = 1;
        }
    });

    onMount(async () => {
        // Hanya izinkan admin
        if (!authStore.user || authStore.user.role !== 'admin') {
            goto('/settings');
            return;
        }
        await loadUsers();
    });

    async function loadUsers() {
        isLoading = true;
        errorMsg = "";
        try {
            const res = await fetch(`${PUBLIC_API_URL}/admin/users`, {
                headers: {
                    'Authorization': `Bearer ${authStore.token}`
                }
            });
            if (sesiHabis(res.status)) return;
            const data = await res.json();
            if (res.ok) {
                users = data.data || [];
            } else {
                errorMsg = data.message || "Gagal memuat data pengguna.";
            }
        } catch (error) {
            errorMsg = "Terjadi kesalahan jaringan.";
        } finally {
            isLoading = false;
        }
    }

    function formatDate(dateStr: string) {
        if (!dateStr) return "-";
        return new Date(dateStr).toLocaleDateString('id-ID', {
            year: 'numeric', month: 'long', day: 'numeric',
            hour: '2-digit', minute: '2-digit'
        });
    }

    async function toggleRole(user: User) {
        if (user.id === authStore.user?.id) {
            showAppModal("Error", "Anda tidak dapat mengubah role diri sendiri.");
            return;
        }

        const newRole = user.role === 'admin' ? 'user' : 'admin';
        const actionText = newRole === 'admin' ? 'menjadikan akun ini sebagai Admin' : 'mencabut akses Admin dan mengubahnya menjadi User biasa';

        const confirmed = await showAppConfirm(
            "Ubah Hak Akses",
            `Apakah Anda yakin ingin ${actionText}?`
        );
        
        if (confirmed) {
            try {
                const res = await fetch(`${PUBLIC_API_URL}/admin/users/${user.id}/role`, {
                    method: 'PUT',
                    headers: {
                        'Content-Type': 'application/json',
                        'Authorization': `Bearer ${authStore.token}`
                    },
                    body: JSON.stringify({ role: newRole })
                });
                if (sesiHabis(res.status)) return;
                const data = await res.json();
                
                if (res.ok) {
                    user.role = newRole; // Update local state
                    showAppModal("Berhasil", "Hak akses berhasil diperbarui.");
                } else {
                    showAppModal("Gagal", data.message || "Gagal mengubah hak akses.");
                }
            } catch (error) {
                showAppModal("Error", "Terjadi kesalahan jaringan.");
            }
        }
    }

    async function deleteUser(user: User) {
        if (user.id === authStore.user?.id) {
            showAppModal("Error", "Anda tidak dapat menghapus akun diri sendiri.");
            return;
        }

        const confirmed = await showAppConfirm(
            "Hapus Pengguna",
            `Apakah Anda yakin ingin menghapus pengguna "${user.name}" secara permanen? Aksi ini tidak dapat dibatalkan.`
        );
        
        if (confirmed) {
            try {
                const res = await fetch(`${PUBLIC_API_URL}/admin/users/${user.id}`, {
                    method: 'DELETE',
                    headers: {
                        'Authorization': `Bearer ${authStore.token}`
                    }
                });
                if (sesiHabis(res.status)) return;
                const data = await res.json();
                
                if (res.ok) {
                    // Hapus dari state
                    users = users.filter(u => u.id !== user.id);
                    // Panggil ulang paginated state jika perlu, svelte 5 $derived akan terupdate otomatis karena users berubah
                    showAppModal("Berhasil", "Pengguna berhasil dihapus.");
                } else {
                    showAppModal("Gagal", data.message || "Gagal menghapus pengguna.");
                }
            } catch (error) {
                showAppModal("Error", "Terjadi kesalahan jaringan.");
            }
        }
    }
</script>

<svelte:head>
    <title>Kelola Pengguna | SADAR</title>
</svelte:head>

<div class="mb-6 flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4">
    <div class="flex items-center gap-4">
        <button onclick={() => goto('/settings')} class="btn btn-circle btn-ghost btn-sm">
            <ArrowLeft class="h-6 w-6" />
        </button>
        <div>
            <h1 class="text-3xl font-extrabold text-base-content tracking-tight">Kelola Pengguna</h1>
            <p class="text-base-content/70 mt-1">Daftar pengguna dan manajemen hak akses administrator.</p>
        </div>
    </div>
    
    <div class="form-control w-full sm:w-64">
        <label class="input input-bordered flex items-center gap-2">
            <input type="text" bind:value={searchQuery} class="grow" placeholder="Cari nama atau email..." />
            <Search class="h-5 w-5 opacity-50" />
        </label>
    </div>
</div>

{#if isLoading}
    <div class="flex justify-center my-10">
        <span class="loading loading-spinner loading-lg text-primary"></span>
    </div>
{:else if errorMsg}
    <div class="alert alert-error my-4">
        <XCircle class="shrink-0 h-6 w-6" />
        <span>{errorMsg}</span>
        <button class="btn btn-sm" onclick={loadUsers}>Coba Lagi</button>
    </div>
{:else}
    <div class="card bg-base-100 shadow-md border border-base-200">
        <div class="card-body p-0">
            <div class="overflow-x-auto">
                <table class="table table-zebra w-full">
                    <thead class="bg-base-200 text-base-content">
                        <tr>
                            <th>Nama & Email</th>
                            <th>Status Profil</th>
                            <th>Tgl Terdaftar</th>
                            <th>Role</th>
                            <th class="text-right">Aksi</th>
                        </tr>
                    </thead>
                    <tbody>
                        {#each paginatedUsers as u}
                            <tr>
                                <td>
                                    <div class="font-bold">{u.name}</div>
                                    <div class="text-xs text-base-content/70">{u.email}</div>
                                </td>
                                <td>
                                    {#if u.is_profile_complete}
                                        <div class="badge badge-success badge-sm gap-1"><Check class="h-3 w-3" /> Lengkap</div>
                                    {:else}
                                        <div class="badge badge-warning badge-sm">Belum Lengkap</div>
                                    {/if}
                                </td>
                                <td class="text-sm">{formatDate(u.created_at)}</td>
                                <td>
                                    {#if u.role === 'admin'}
                                        <div class="badge badge-primary font-bold">Admin</div>
                                    {:else}
                                        <div class="badge badge-ghost">User</div>
                                    {/if}
                                </td>
                                <td class="text-right">
                                    {#if u.id !== authStore.user?.id}
                                        <div class="flex gap-2 justify-end">
                                            <button 
                                                class="btn btn-xs {u.role === 'admin' ? 'btn-outline btn-error' : 'btn-outline btn-primary'}"
                                                onclick={() => toggleRole(u)}
                                            >
                                                {#if u.role === 'admin'}
                                                    Cabut Admin
                                                {:else}
                                                    Jadikan Admin
                                                {/if}
                                            </button>
                                            <button 
                                                class="btn btn-xs btn-error btn-square"
                                                onclick={() => deleteUser(u)}
                                                title="Hapus Akun"
                                            >
                                                <Trash2 class="h-4 w-4" />
                                            </button>
                                        </div>
                                    {:else}
                                        <span class="text-xs text-base-content/50 italic mr-2">Anda</span>
                                    {/if}
                                </td>
                            </tr>
                        {/each}
                        {#if paginatedUsers.length === 0}
                            <tr>
                                <td colspan="5" class="text-center py-6 text-base-content/50">
                                    {#if searchQuery}
                                        Pencarian "{searchQuery}" tidak ditemukan.
                                    {:else}
                                        Belum ada pengguna terdaftar.
                                    {/if}
                                </td>
                            </tr>
                        {/if}
                    </tbody>
                </table>
            </div>
            
            <!-- Pagination Section -->
            <div class="flex flex-col sm:flex-row justify-between items-center p-4 border-t border-base-200 bg-base-100 gap-4">
                <div class="text-sm text-base-content/70">
                    Menampilkan 
                    <span class="font-bold">
                        {filteredUsers.length === 0 ? 0 : (currentPage - 1) * pageSize + 1}
                    </span> 
                    sampai 
                    <span class="font-bold">
                        {Math.min(currentPage * pageSize, filteredUsers.length)}
                    </span> 
                    dari 
                    <span class="font-bold">{filteredUsers.length}</span> pengguna
                </div>
                
                <div class="flex items-center gap-4">
                    <div class="flex items-center gap-2">
                        <span class="text-sm text-base-content/70">Per halaman:</span>
                        <select bind:value={pageSize} onchange={() => currentPage = 1} class="select select-bordered select-sm w-full max-w-xs">
                            <option value={10}>10</option>
                            <option value={25}>25</option>
                            <option value={50}>50</option>
                        </select>
                    </div>
                    
                    <div class="join">
                        <button 
                            class="join-item btn btn-sm" 
                            disabled={currentPage === 1}
                            onclick={() => currentPage--}
                        >«</button>
                        <button class="join-item btn btn-sm no-animation">Hal {currentPage} / {totalPages}</button>
                        <button 
                            class="join-item btn btn-sm" 
                            disabled={currentPage === totalPages || totalPages === 0}
                            onclick={() => currentPage++}
                        >»</button>
                    </div>
                </div>
            </div>
        </div>
    </div>
{/if}
