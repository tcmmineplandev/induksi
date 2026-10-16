/**
 * Pengaman global untuk tur driver.js.
 *
 * driver.js mematikan pointer-events seluruh halaman selama tur aktif
 * (`.driver-active * { pointer-events: none }`). Fitur bawaannya "klik overlay
 * untuk menutup" justru ikut mati, karena handler-nya baru jalan kalau target
 * klik ada di dalam elemen overlay — padahal overlay itu sendiri sudah
 * pointer-events:none, jadi tidak pernah menjadi target.
 *
 * Akibatnya: begitu tur muncul, satu-satunya elemen yang bisa diklik adalah
 * elemen yang di-highlight dan tombol di popover. Kalau user mengeklik hal lain
 * (mis. membuka menu FAB "tambah materi" lalu memilih Pre-Test/Post-Test/
 * Induksi Karyawan), klik-nya hilang begitu saja dan halaman terasa mati sampai
 * ditekan F5.
 *
 * Guard di bawah mengembalikan perilaku yang diharapkan: sentuhan/klik pertama
 * di luar popover menutup tur. Penutupannya lewat event Escape sintetis supaya
 * `onDestroyStarted` milik masing-masing halaman tetap jalan (destroy + simpan
 * flag localStorage), sehingga tur tidak muncul lagi setelah refresh.
 */

const TOUR_CLASSES = ['driver-active', 'driver-fade', 'driver-simple', 'driver-no-scroll'];

export function isTourActive(): boolean {
	if (typeof document === 'undefined') return false;
	return document.body.classList.contains('driver-active');
}

/** Paksa bersih kalau instance driver-nya sudah hilang tapi kelas/overlay-nya tertinggal. */
function forceCleanupTourArtifacts(): void {
	document.body.classList.remove(...TOUR_CLASSES);
	document.body.style.removeProperty('--driver-animation-duration');
	document.querySelectorAll('.driver-overlay, .driver-popover').forEach((el) => el.remove());
	document
		.querySelectorAll('.driver-active-element, .driver-no-interaction')
		.forEach((el) => el.classList.remove('driver-active-element', 'driver-no-interaction'));
	document
		.querySelectorAll('.driver-active-element-parent, .driver-active-element-parent-no-scroll')
		.forEach((el) =>
			el.classList.remove('driver-active-element-parent', 'driver-active-element-parent-no-scroll')
		);
}

/**
 * Tutup tur yang sedang aktif (kalau ada). Aman dipanggil kapan saja.
 * driver.js meng-handle keyup Escape di window dan memetakannya ke alur destroy
 * yang sama dengan tombol "Selesai", jadi callback halaman tetap terpanggil.
 */
export function dismissActiveTour(): void {
	if (!isTourActive()) return;

	window.dispatchEvent(new KeyboardEvent('keyup', { key: 'Escape', bubbles: true }));

	// driver.js melepas kelas secara sinkron di dalam destroy(). Kalau setelah ini
	// masih menempel, berarti instance-nya sudah tidak ada (mis. komponennya sudah
	// di-unmount) dan halaman akan tetap terkunci — jadi bersihkan manual.
	if (isTourActive()) {
		forceCleanupTourArtifacts();
	}
}

/**
 * Pasang guard sekali saja di root layout. Mengembalikan fungsi cleanup.
 */
export function installTourGuard(): () => void {
	if (typeof document === 'undefined') return () => {};

	const onPointerDown = (event: Event) => {
		if (!isTourActive()) return;
		const target = event.target as Element | null;
		// Tombol Lanjut/Kembali/Selesai di popover harus tetap berfungsi normal.
		if (target?.closest?.('.driver-popover')) return;
		dismissActiveTour();
	};

	document.addEventListener('pointerdown', onPointerDown, true);

	return () => document.removeEventListener('pointerdown', onPointerDown, true);
}
