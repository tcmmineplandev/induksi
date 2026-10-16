/**
 * Satu sumber kebenaran untuk jenis modul pelatihan.
 *
 * Slug-nya (`value`) adalah nilai yang benar-benar tersimpan di kolom
 * `rooms.type` dan dipakai sebagai segmen URL (/materi/<slug>/<id>,
 * /room/<slug>/<id>). Jangan diubah tanpa migrasi data — khususnya
 * `refreshment`, yang label tampilannya sudah menjadi "Induksi Karyawan"
 * sementara slug-nya sengaja dibiarkan apa adanya supaya modul lama tetap
 * bisa dibuka.
 */

export type RoomTypeSlug = 'pre-test' | 'post-test' | 'refreshment' | 'training-ddt';

export interface RoomTypeMeta {
	value: RoomTypeSlug;
	/** Nama yang dilihat pengguna. */
	label: string;
	/** Singkatan untuk tombol FAB. */
	short: string;
	/** Kelas badge daisyUI. */
	badge: string;
	/** Kelas tombol daisyUI saat filter aktif. */
	btn: string;
}

export const ROOM_TYPES: RoomTypeMeta[] = [
	{ value: 'pre-test', label: 'Pre-Test', short: 'PRE', badge: 'badge-accent', btn: 'btn-accent' },
	{ value: 'post-test', label: 'Post-Test', short: 'PO', badge: 'badge-primary', btn: 'btn-primary' },
	{ value: 'refreshment', label: 'Induksi Karyawan', short: 'IK', badge: 'badge-secondary', btn: 'btn-secondary' },
	{ value: 'training-ddt', label: 'Training DDT', short: 'DDT', badge: 'badge-info', btn: 'btn-info' }
];

const BY_VALUE = new Map(ROOM_TYPES.map((t) => [t.value, t]));

export function roomTypeMeta(type: string | undefined | null): RoomTypeMeta | undefined {
	return BY_VALUE.get(String(type ?? '').toLowerCase() as RoomTypeSlug);
}

/** Label tampilan; jatuh balik ke nilai mentah agar tipe tak dikenal tetap terbaca. */
export function roomTypeLabel(type: string | undefined | null): string {
	return roomTypeMeta(type)?.label ?? (type || '-');
}

export function roomTypeBadge(type: string | undefined | null): string {
	return roomTypeMeta(type)?.badge ?? 'badge-ghost';
}

/** Judul sertifikat per jenis modul. */
export function certificateTitle(type: string | undefined | null): string {
	return `Sertifikat ${roomTypeLabel(type)} Induksi`;
}
