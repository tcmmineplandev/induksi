import { authStore } from '$lib/stores/auth.svelte';
import { sesiHabis } from '$lib/session';

// Sesuaikan dengan URL backend Anda, atau gunakan env variable jika ada
const API_BASE = 'http://172.26.200.91:7500/api';

async function fetchWithAuth(endpoint: string, options: RequestInit = {}) {
    const token = authStore.token;
    const headers = new Headers(options.headers);
    headers.set('Content-Type', 'application/json');
    if (token) {
        headers.set('Authorization', `Bearer ${token}`);
    }

    const response = await fetch(`${API_BASE}${endpoint}`, {
        ...options,
        headers
    });

    if (sesiHabis(response.status)) {
        throw new Error('Sesi Anda sudah berakhir. Silakan masuk kembali.');
    }

    const result = await response.json();
    if (!response.ok) {
        throw new Error(result.error || 'Terjadi kesalahan pada server');
    }
    return result;
}

export async function getQuestions() {
    const res = await fetchWithAuth('/admin/questions');
    return res.data; // Sesuai dengan gin.H{"data": questions} di backend
}

export async function createQuestion(data: any) {
    const res = await fetchWithAuth('/admin/questions', {
        method: 'POST',
        body: JSON.stringify(data)
    });
    return res.data;
}

export async function deleteQuestion(id: number) {
    const res = await fetchWithAuth(`/admin/questions/${id}`, {
        method: 'DELETE'
    });
    return res.message;
}