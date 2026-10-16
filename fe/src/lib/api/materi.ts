// Tambahkan file ini di src/lib/api/materi.ts
import { authStore } from '$lib/stores/auth.svelte';
import { sesiHabis } from '$lib/session';
import { PUBLIC_API_URL } from '$env/static/public';

const API_BASE = PUBLIC_API_URL + '/admin';

export async function createTrainingSession(title: string, roomIds: number[]) {
    const res = await fetch(`${API_BASE}/sessions`, {
        method: 'POST',
        headers: { 
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${authStore.token}` 
        },
        body: JSON.stringify({ title, room_ids: roomIds })
    });
    if (sesiHabis(res.status)) {
        // Pemanggil memeriksa `success`; sesi sudah dibersihkan dan navigasi ke
        // /login sedang berjalan, jadi cukup laporkan gagal tanpa pesan baru.
        return { success: false, error: '' };
    }
    return await res.json();
}