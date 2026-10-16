import { goto } from '$app/navigation';
import { authStore } from '$lib/stores/auth.svelte';
import { showAppModal } from '$lib/stores/modal.svelte';

/**
 * Token JWT berumur 24 jam (lihat be/utils/jwt.go). Setelah lewat, semua endpoint
 * membalas 401 -- dan halaman yang cuma memeriksa `json.success` akan terlihat
 * seperti kosong biasa, bukan seperti sesi yang habis. Instruktur lalu mengira
 * fiturnya rusak padahal cukup masuk ulang.
 *
 * Helper ini membersihkan sesi basi dari storage, memberi tahu apa yang terjadi,
 * lalu memulangkan user ke halaman login. Modal global dirender di luar cabang
 * layout privat, jadi pesannya tetap terlihat setelah pindah halaman.
 *
 * Mengembalikan true kalau statusnya memang 401, supaya pemanggil bisa langsung
 * berhenti memproses respons.
 */
export function sesiHabis(status: number): boolean {
    if (status !== 401) return false;

    authStore.logout();
    showAppModal('Sesi Berakhir', 'Sesi Anda sudah berakhir. Silakan masuk kembali.');
    goto('/login');
    return true;
}
