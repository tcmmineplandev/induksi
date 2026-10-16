<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { authStore } from '$lib/stores/auth.svelte';
	import { fade, scale, slide } from 'svelte/transition';
	import { magnetic } from '$lib/actions/magnetic';
	import { 
		Home, BookOpen, Activity, History, Award, Menu, 
		MonitorPlay, ShieldCheck, FileCheck
	} from 'lucide-svelte';

	// FAQ state controls
	let activeFaq = $state<number | null>(null);

	// FAQ data customized for SIB
	const faqs = [
		{
			q: "Apa itu SADAR (Safety Awareness & Digital Assessment Report)?",
			a: "SADAR adalah platform e-learning mandiri yang dirancang khusus untuk mengelola pelatihan keselamatan kerja (K3L) bagi karyawan baru dan induksi karyawan berkala bagi karyawan lama secara digital, teratur, dan terdokumentasi."
		},
		{
			q: "Bagaimana cara sistem memastikan peserta benar-benar menonton video?",
			a: "Sistem dilengkapi dengan fitur anti-skip video. Peserta tidak dapat mempercepat (fast-forward) atau melompati bagian video materi. Tombol lanjut hanya akan aktif setelah seluruh video selesai ditonton."
		},
		{
			q: "Bagaimana proses penerbitan sertifikat?",
			a: "Setelah peserta menyelesaikan seluruh materi dan lulus ujian evaluasi dengan skor di atas batas kelulusan (passing score), sistem akan otomatis menerbitkan sertifikat digital dengan kode verifikasi unik yang dapat diunduh kapan saja."
		},
		{
			q: "Apakah admin bisa memantau jalannya ujian secara real-time?",
			a: "Tentu! Melalui fitur Monitoring Room, Admin dapat melihat daftar peserta yang sedang mengerjakan secara langsung, melacak skor mereka, dan mengaktifkan/menonaktifkan kunci sesi ujian dengan satu klik."
		}
	];

	function toggleFaq(index: number) {
		activeFaq = activeFaq === index ? null : index;
	}

	onMount(() => {
		if (authStore.isLoggedIn) {
			goto(authStore.isAdmin ? '/materi' : '/dashboard');
		}
	});
</script>

<svelte:head>
	<title>SADAR - Safety Awareness & Digital Assessment Report</title>
	<link rel="preconnect" href="https://fonts.googleapis.com">
	<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin="">
	<link href="https://fonts.googleapis.com/css2?family=Outfit:wght@300;400;500;600;700;800&display=swap" rel="stylesheet">
</svelte:head>

<div class="min-h-screen bg-base-200 text-base-content selection:bg-primary selection:text-primary-content pb-24 overflow-x-hidden" style="font-family: 'Outfit', sans-serif;">
	
	<!-- ==================== NAVBAR ==================== -->
	<header class="w-full py-6 px-6 md:px-12 max-w-7xl mx-auto flex items-center justify-between">
		<!-- Logo -->
		<a href="/" class="text-2xl font-extrabold tracking-tight hover:opacity-90 transition-opacity">
			sadar<span class="text-primary">.</span>
		</a>

		<!-- Links (Desktop) -->
		<nav class="hidden md:flex items-center gap-8 text-sm font-semibold text-base-content/75">
			<a href="#features" class="hover:text-primary transition-colors">Fitur Utama</a>
			<a href="#mockup" class="hover:text-primary transition-colors">Lihat Dasbor</a>
			<a href="#faq" class="hover:text-primary transition-colors">FAQ</a>
		</nav>

		<!-- Right CTA -->
		<div>
			<a href="/login" class="btn btn-primary rounded-full px-6 font-bold shadow-md hover:scale-[1.03] transition-all">
				Masuk Sesi
			</a>
		</div>
	</header>

	<!-- ==================== HERO SECTION ==================== -->
	<section class="max-w-5xl mx-auto text-center px-6 mt-12 md:mt-20">
		<!-- Micro Badge -->
		<span class="inline-block text-xs font-bold tracking-widest text-primary bg-primary/10 px-4 py-1.5 rounded-full mb-6">
			SAFETY AWARENESS & DIGITAL ASSESSMENT REPORT
		</span>

		<!-- Main Heading -->
		<h1 class="text-4xl md:text-6xl font-extrabold tracking-tight leading-[1.15] mb-6">
			Standardisasi keselamatan kerja <br class="hidden md:block"/> dengan <span class="text-primary font-black">assesmen mandiri digital</span>
		</h1>

		<!-- Subtitle -->
		<p class="text-lg md:text-xl text-base-content/75 font-medium max-w-3xl mx-auto mb-10 leading-relaxed">
			Kelola orientasi K3L karyawan baru secara otomatis. Pastikan keselamatan kerja terjamin lewat video anti-skip, kuis terproteksi, dan penerbitan sertifikat digital instan.
		</p>

		<!-- Hero CTA Buttons -->
		<div class="flex flex-col sm:flex-row items-center justify-center gap-4 mb-16">
			<a href="/login" use:magnetic class="w-full sm:w-auto btn btn-primary rounded-full px-8 py-4 font-bold shadow-lg hover:scale-[1.03] transition-all">
				Mulai Pelatihan Sekarang
			</a>
			<a href="#faq" use:magnetic class="w-full sm:w-auto btn btn-outline rounded-full px-8 py-4 font-bold hover:scale-[1.03] transition-all">
				Pelajari Selengkapnya
			</a>
		</div>

		<!-- Pointer text -->
		<p class="text-xs font-bold tracking-wider text-base-content/50 uppercase mb-8 flex items-center justify-center gap-1.5">
			Eksplorasi Tampilan Dasbor Admin SADAR <span class="animate-bounce">👇</span>
		</p>

		<!-- ==================== HIGH FIDELITY MOCKUP (SIB Dasbor) ==================== -->
		<div id="mockup" class="w-full bg-base-100 shadow-2xl rounded-2xl border border-base-300 overflow-hidden text-left relative group">
			<!-- Window Bar -->
			<div class="mockup-window border border-base-300 bg-base-200">
				<!-- Window Inner Content -->
				<div class="bg-base-100 border-t border-base-300 min-h-[480px] flex text-base-content font-sans">
					
					<!-- Mockup Sidebar -->
					<aside class="w-[220px] border-r border-base-300 bg-base-100 p-4 hidden md:flex flex-col gap-6 text-xs flex-shrink-0">
						<div class="flex items-center gap-2">
							<span class="text-lg font-extrabold text-primary tracking-tight">SADAR Admin</span>
						</div>
						<nav class="flex-1 space-y-1.5 font-semibold text-base-content/85">
							<span class="flex items-center gap-2 px-3 py-2 rounded-lg bg-base-200 text-primary cursor-default">
								<Home class="size-4 shrink-0" />
								Dashboard
							</span>
							<span class="flex items-center gap-2 px-3 py-2 rounded-lg hover:bg-base-200 cursor-pointer">
								<BookOpen class="size-4 shrink-0" />
								Modul Pelatihan
							</span>
							<span class="flex items-center gap-2 px-3 py-2 rounded-lg hover:bg-base-200 cursor-pointer">
								<Activity class="size-4 shrink-0" />
								Monitoring Room
							</span>
							<span class="flex items-center gap-2 px-3 py-2 rounded-lg hover:bg-base-200 cursor-pointer">
								<History class="size-4 shrink-0" />
								Log History Room
							</span>
							<span class="flex items-center gap-2 px-3 py-2 rounded-lg hover:bg-base-200 cursor-pointer">
								<Award class="size-4 shrink-0" />
								Data Sertifikat
							</span>
						</nav>
					</aside>

					<!-- Mockup Content Area -->
					<div class="flex-grow bg-base-200 flex flex-col min-h-0">
						<!-- Mockup Header Nav -->
						<header class="h-14 border-b border-base-300 bg-base-100 px-4 flex items-center justify-between text-xs font-semibold">
							<div class="flex items-center gap-3">
								<button class="text-base-content/65">
									<Menu class="size-4" />
								</button>
								<div class="text-base-content/65 flex items-center gap-1.5 font-medium">
									<span class="text-primary font-semibold">Admin</span>
									<span>/</span>
									<span>Monitoring Sesi</span>
								</div>
							</div>
							<div class="flex items-center gap-2">
								<span class="size-8 rounded-full bg-primary text-primary-content font-extrabold flex items-center justify-center text-[10px] shadow-sm">
									AD
								</span>
							</div>
						</header>

						<!-- Mockup Dashboard Body -->
						<main class="p-4 flex flex-col gap-4 overflow-y-auto text-base-content">
							<!-- Title -->
							<div class="flex justify-between items-center">
								<div>
									<h3 class="font-extrabold text-sm leading-none">Monitoring Room</h3>
									<p class="text-[9px] text-base-content/65 mt-1 font-medium">Status ujian & keaktifan kunci room secara real-time</p>
								</div>
								<div class="badge badge-success badge-sm font-bold gap-1">
									<span class="size-1.5 rounded-full bg-white animate-ping"></span> Live
								</div>
							</div>

							<!-- Grid of Cards -->
							<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
								<!-- Sesi Aktif -->
								<div class="border border-base-300 bg-base-100 rounded-xl p-3 flex flex-col justify-between h-[110px]">
									<span class="text-[9px] font-bold text-base-content/50 uppercase tracking-wider">Kunci Room Aktif</span>
									<div>
										<span class="text-2xl font-extrabold text-primary">3 Sesi</span>
										<span class="text-[8px] text-base-content/50 block font-semibold">Tersedia untuk pendaftaran</span>
									</div>
								</div>

								<!-- Karyawan Lulus -->
								<div class="border border-base-300 bg-base-100 rounded-xl p-3 flex flex-col justify-between h-[110px]">
									<span class="text-[9px] font-bold text-base-content/50 uppercase tracking-wider">Karyawan Lulus</span>
									<div>
										<span class="text-2xl font-extrabold text-success">142 Orang</span>
										<span class="text-[8px] text-base-content/50 block font-semibold">Rasio kelulusan 94.2%</span>
									</div>
								</div>

								<!-- Sertifikat Diterbitkan -->
								<div class="border border-base-300 bg-base-100 rounded-xl p-3 flex flex-col justify-between h-[110px]">
									<span class="text-[9px] font-bold text-base-content/50 uppercase tracking-wider">Sertifikat Terbit</span>
									<div>
										<span class="text-2xl font-extrabold text-secondary">142 Lembar</span>
										<span class="text-[8px] text-base-content/50 block font-semibold">Verifikasi kode QR aktif</span>
									</div>
								</div>
							</div>

							<!-- Mockup Live Monitoring Sesi -->
							<div class="border border-base-300 bg-base-100 rounded-xl p-3 flex flex-col justify-between min-h-[160px]">
								<div class="flex justify-between items-center mb-3">
									<div>
										<h4 class="text-xs font-bold">Daftar Sesi Aktif di Lapangan</h4>
										<p class="text-[9px] text-base-content/65">Gunakan kode ini untuk masuk pelatihan</p>
									</div>
								</div>
								
								<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
									<!-- Sesi 1 -->
									<div class="p-3 border border-base-200 rounded-lg bg-base-200/50 flex flex-col gap-1 text-[11px]">
										<div class="flex justify-between items-center">
											<span class="font-bold font-mono tracking-wider text-primary">SQSXYY</span>
											<span class="badge badge-success badge-xs font-bold">ON</span>
										</div>
										<p class="text-[9px] font-bold truncate">Post-Test Tambang Utama</p>
										<p class="text-[8px] text-base-content/65">5 Peserta sedang belajar</p>
									</div>

									<!-- Sesi 2 -->
									<div class="p-3 border border-base-200 rounded-lg bg-base-200/50 flex flex-col gap-1 text-[11px]">
										<div class="flex justify-between items-center">
											<span class="font-bold font-mono tracking-wider text-base-content/60">DUMMY1</span>
											<span class="badge badge-error badge-xs font-bold text-white">SELESAI</span>
										</div>
										<p class="text-[9px] font-bold truncate">Induksi Karyawan K3L Tahunan</p>
										<p class="text-[8px] text-base-content/65">Sesi terkunci permanen</p>
									</div>
								</div>
							</div>
						</main>
					</div>

				</div>
			</div>
		</div>
	</section>

	<!-- ==================== FEATURES SECTION ==================== -->
	<section id="features" class="max-w-6xl mx-auto px-6 mt-32 md:mt-40">
		<div class="text-center mb-16">
			<span class="text-xs font-bold tracking-widest text-primary uppercase">Fitur Unggulan SADAR</span>
			<h2 class="text-3xl md:text-4xl font-extrabold mt-3">Segala kemudahan sertifikasi K3L dalam satu platform</h2>
		</div>

		<div class="grid grid-cols-1 md:grid-cols-3 gap-8">
			<!-- Feature 1 -->
			<div class="card bg-base-100 border border-base-300 hover:shadow-xl hover:scale-[1.02] transition-all duration-300 rounded-2xl p-8 flex flex-col gap-4">
				<div class="size-12 rounded-xl bg-primary/10 flex items-center justify-center text-primary font-extrabold">
					<MonitorPlay class="size-6" />
				</div>
				<h3 class="text-xl font-bold">Video Anti-Skip Mandiri</h3>
				<p class="text-base-content/70 text-sm leading-relaxed">
					Sistem memastikan kepatuhan penuh. Peserta tidak dapat mempercepat atau melompati materi video instruksional untuk memastikan pemahaman utuh.
				</p>
			</div>

			<!-- Feature 2 -->
			<div class="card bg-base-100 border border-base-300 hover:shadow-xl hover:scale-[1.02] transition-all duration-300 rounded-2xl p-8 flex flex-col gap-4">
				<div class="size-12 rounded-xl bg-primary/10 flex items-center justify-center text-primary font-extrabold">
					<ShieldCheck class="size-6" />
				</div>
				<h3 class="text-xl font-bold">Monitoring & Kontrol Kunci Sesi</h3>
				<p class="text-base-content/70 text-sm leading-relaxed">
					Kontrol penuh di tangan Anda. Mulai ujian kelas dengan Kunci Sesi (ON) dan lihat status keikutsertaan secara real-time. Sesi akan mengunci otomatis setelah semua selesai.
				</p>
			</div>

			<!-- Feature 3 -->
			<div class="card bg-base-100 border border-base-300 hover:shadow-xl hover:scale-[1.02] transition-all duration-300 rounded-2xl p-8 flex flex-col gap-4">
				<div class="size-12 rounded-xl bg-primary/10 flex items-center justify-center text-primary font-extrabold">
					<FileCheck class="size-6" />
				</div>
				<h3 class="text-xl font-bold">Sertifikat Digital instan</h3>
				<p class="text-base-content/70 text-sm leading-relaxed">
					Bukti kelulusan langsung diterbitkan seketika peserta dinyatakan Lulus. Sertifikat dilengkapi kode verifikasi unik dan aman sebagai track record permanen.
				</p>
			</div>
		</div>
	</section>

	<!-- ==================== FAQ SECTION ==================== -->
	<section id="faq" class="max-w-4xl mx-auto px-6 mt-32 md:mt-40">
		<div class="text-center mb-16">
			<span class="text-xs font-bold tracking-widest text-primary uppercase">Tanya Jawab</span>
			<h2 class="text-3xl md:text-4xl font-extrabold mt-3">FAQ Seputar SADAR</h2>
		</div>

		<!-- daisyUI Accordion Collapse -->
		<div class="join join-vertical w-full bg-base-100 border border-base-300 rounded-2xl overflow-hidden">
			{#each faqs as faq, i}
				<div class="collapse collapse-arrow join-item border-b border-base-300 last:border-b-0">
					<input type="radio" name="faq-accordion" checked={activeFaq === i} onclick={() => toggleFaq(i)} aria-label={faq.q} /> 
					<div class="collapse-title text-base font-bold py-5 px-6">
						{faq.q}
					</div>
					<div class="collapse-content px-6 pb-5 text-sm text-base-content/70 leading-relaxed">
						<p>{faq.a}</p>
					</div>
				</div>
			{/each}
		</div>
	</section>

	<!-- ==================== FOOTER ==================== -->
	<footer class="w-full border-t border-base-300 mt-40 pt-16 max-w-7xl mx-auto px-6 flex flex-col md:flex-row items-center justify-between gap-6">
		<p class="text-xs text-base-content/65 font-medium">
			© {new Date().getFullYear()} SADAR. All rights reserved. Safety Awareness & Digital Assessment Report.
		</p>
		<div class="flex items-center gap-8 text-xs font-bold text-base-content/65">
			<a href="#features" class="hover:text-primary transition-colors">Syarat & Ketentuan</a>
			<a href="#features" class="hover:text-primary transition-colors">Kebijakan Privasi</a>
		</div>
	</footer>

</div>
