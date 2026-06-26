// Tambahkan file ini di src/lib/api/materi.ts
import { authStore } from '$lib/stores/auth.svelte';

const API_BASE = 'http://172.26.200.91:8090/api/admin';

export async function createTrainingSession(title: string, roomIds: number[]) {
    const res = await fetch(`${API_BASE}/sessions`, {
        method: 'POST',
        headers: { 
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${authStore.token}` 
        },
        body: JSON.stringify({ title, room_ids: roomIds })
    });
    return await res.json();
}