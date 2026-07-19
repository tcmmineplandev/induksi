<script lang="ts">
    import { onMount } from 'svelte';
    import { page } from '$app/stores';
    import { goto } from '$app/navigation';
    import { authStore } from '$lib/stores/auth.svelte';
    import { PUBLIC_API_URL } from '$env/static/public';
    import { showAppModal } from '$lib/stores/modal.svelte';

    const API_URL = PUBLIC_API_URL;
    const roomId = $page.params.id;
    const roomType = $page.params.type;
    
    let isLoading = $state(true);
    let certificateData = $state<any>(null);

    // Hardcode Title based on type as requested
    const certTitle = roomType === 'induksi' ? "Sertifikat Pelatihan Induksi Baru" : "Sertifikat Refreshment Induksi";

    async function loadData() {
        try {
            // Fetch participant rooms to find completion date
            const res = await fetch(`${API_URL}/participant/rooms`, {
                headers: { 'Authorization': `Bearer ${authStore.token}` }
            });
            const json = await res.json();
            if (json.success) {
                const riwayat = json.data.find((m: any) => m.room_id == roomId);
                if (riwayat && riwayat.status === 'selesai') {
                    certificateData = riwayat;
                } else {
                    showAppModal("Akses Ditolak", "Anda belum lulus pelatihan ini atau data tidak ditemukan.");
                    goto('/sertifikat');
                }
            }
        } catch (err) {
            console.error(err);
            showAppModal("Error", "Gagal memuat data sertifikat.");
            goto('/sertifikat');
        } finally {
            isLoading = false;
        }
    }

    onMount(() => {
        if (!authStore.isLoggedIn) {
            goto('/login');
        } else {
            loadData();
        }
    });

    function getFormattedDate(dateString: string) {
        if (!dateString) return '';
        const d = new Date(dateString);
        return `${d.getDate().toString().padStart(2, '0')}.${(d.getMonth() + 1).toString().padStart(2, '0')}.${d.getFullYear().toString().slice(-2)}`;
    }

    function handlePrint() {
        const certElement = document.querySelector('.print-container');
        if (!certElement) return;
        
        const clone = certElement.cloneNode(true) as HTMLElement;
        clone.classList.remove('scale-[0.4]', 'sm:scale-[0.6]', 'lg:scale-[0.9]', 'origin-top', 'shadow-2xl');
        clone.style.transform = 'none';
        clone.style.boxShadow = 'none';

        const printContent = clone.outerHTML;
        const styles = Array.from(document.querySelectorAll('style, link[rel="stylesheet"]'))
            .map(el => el.outerHTML)
            .join('\n');
            
        const printWindow = window.open('', '_blank');
        if (!printWindow) {
            alert("Popup diblokir oleh browser. Harap izinkan pop-up untuk mencetak sertifikat.");
            return;
        }

        printWindow.document.write(`
            <!DOCTYPE html>
            <html>
                <head>
                    <title>Sertifikat - ${certTitle}</title>
                    ${styles}
                    <style>
                        /* PDF Viewer style for the new tab */
                        body {
                            margin: 0;
                            padding: 20px;
                            display: flex;
                            justify-content: center;
                            min-height: 100vh;
                            background-color: #525659;
                        }
                        @media screen {
                            .print-container {
                                /* Override tailwind responsive scales for the viewer */
                                transform: scale(min(1, calc((100vw - 40px) / 1123))) !important;
                                transform-origin: top center !important;
                                box-shadow: 0 10px 30px rgba(0,0,0,0.5) !important;
                            }
                        }
                        @media print {
                            body {
                                background-color: white !important;
                                padding: 0 !important;
                            }
                            * {
                                -webkit-print-color-adjust: exact !important;
                                print-color-adjust: exact !important;
                                color-adjust: exact !important;
                            }
                            .print-container {
                                position: absolute !important;
                                top: 0 !important;
                                left: 0 !important;
                                margin: 0 !important;
                                box-shadow: none !important;
                                transform: scale(1) !important;
                                transform-origin: top left !important;
                            }
                            @page {
                                size: A4 landscape;
                                margin: 0;
                            }
                        }
                    </style>
                </head>
                <body>
                    ${printContent}
                    <script>
                        // Wait for styles to apply before opening print dialog
                        setTimeout(() => {
                            window.print();
                        }, 500);
                    </scr` + `ipt>
                </body>
            </html>
        `);
        printWindow.document.close();
    }
</script>

<svelte:head>
    <title>Sertifikat - {certTitle}</title>
    <style>
        @media print {
            :global(*) {
                -webkit-print-color-adjust: exact !important;
                print-color-adjust: exact !important;
                color-adjust: exact !important;
            }
            :global(body) {
                background: white !important;
                margin: 0 !important;
                padding: 0 !important;
            }
            /* Completely hide all app UI elements */
            :global(.drawer-side), :global(.navbar), :global(footer), :global(.toast), :global(.no-print) {
                display: none !important;
            }
            /* Strip padding and positioning from layout wrappers to prevent offset */
            :global(.drawer-content), :global(main) {
                padding: 0 !important;
                margin: 0 !important;
                min-height: 0 !important;
                background: white !important;
                display: block !important;
                position: static !important;
                max-width: none !important;
                width: auto !important;
            }
            /* Anchor the certificate to top-left with exact A4 dimensions */
            :global(.print-container) {
                position: absolute !important;
                top: 0 !important;
                left: 0 !important;
                margin: 0 !important;
                padding: 0 !important;
                box-shadow: none !important;
                border: none !important;
                transform: scale(1) !important;
                width: 1123px !important;
                height: 794px !important;
            }
            @page {
                size: A4 landscape;
                margin: 0mm;
            }
        }
    </style>
</svelte:head>

<div class="min-h-screen bg-base-200 flex flex-col items-center py-10 px-4">
    
    <!-- Action Bar -->
    <div class="no-print w-full max-w-[1123px] flex justify-between items-center mb-6 bg-base-100 p-4 rounded-xl shadow-sm border border-base-300">
        <button onclick={() => goto('/sertifikat')} class="btn btn-ghost btn-sm">
            <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5 mr-1" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 19l-7-7m0 0l7-7m-7 7h18" /></svg>
            Kembali
        </button>
        <button onclick={handlePrint} class="btn btn-primary btn-sm px-6">
            <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5 mr-1" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 17h2a2 2 0 002-2v-4a2 2 0 00-2-2H5a2 2 0 00-2 2v4a2 2 0 002 2h2m2 4h6a2 2 0 002-2v-4a2 2 0 00-2-2H9a2 2 0 00-2 2v4a2 2 0 002 2zm8-12V5a2 2 0 00-2-2H9a2 2 0 00-2 2v4h10z" /></svg>
            Cetak / Simpan PDF
        </button>
    </div>

    {#if isLoading}
        <div class="flex justify-center items-center h-64">
            <span class="loading loading-spinner loading-lg text-primary"></span>
        </div>
    {:else if certificateData}
        <!-- A4 Landscape Container (approx 1123px x 794px at 96dpi) -->
        <div class="print-container shadow-2xl relative overflow-hidden flex flex-col scale-[0.4] sm:scale-[0.6] lg:scale-[0.9] origin-top" style="width: 1123px; height: 794px; background-color: #ffffff; color: #1f2937; box-sizing: border-box;">
            
            <!-- Outer Thin Border -->
            <div style="position: absolute; top: 24px; left: 24px; right: 24px; bottom: 24px; border: 2px solid #4a555c; pointer-events: none; z-index: 1;"></div>
            
            <!-- Middle Thick Border -->
            <div style="position: absolute; top: 36px; left: 36px; right: 36px; bottom: 36px; border: 12px solid #4a555c; pointer-events: none; z-index: 1;"></div>
            
            <!-- Inner Thin Border -->
            <div style="position: absolute; top: 56px; left: 56px; right: 56px; bottom: 56px; border: 2px solid #4a555c; pointer-events: none; z-index: 1;"></div>

            <!-- Header Banner (Fits exactly INSIDE the thick border!) -->
            <div style="position: absolute; top: 48px; left: 48px; right: 48px; height: 110px; background-color: #4a555c; z-index: 2; display: flex; align-items: center; justify-content: center; position: absolute;">
                <!-- Inner White Line to connect with Inner Thin Border (48 + 8 = 56px symmetrically!) -->
                <div style="position: absolute; top: 8px; left: 8px; right: 8px; bottom: 0; border-top: 2px solid rgba(255,255,255,0.7); border-left: 2px solid rgba(255,255,255,0.7); border-right: 2px solid rgba(255,255,255,0.7); pointer-events: none;"></div>
                <h1 style="color: #ffffff; font-size: 42px; font-family: serif; letter-spacing: 2px; margin: 0; z-index: 3;">{certTitle}</h1>
            </div>

            <!-- Content Area -->
            <div style="position: absolute; top: 156px; left: 70px; right: 70px; bottom: 110px; z-index: 3; display: flex; flex-direction: column; align-items: center; justify-content: flex-start; padding-top: 5px; text-align: center;">
                
                <div style="display: flex; align-items: center; justify-content: center; margin-bottom: 15px;">
                    <!-- PT Bharinto Ekatama (BEK) Logo (Uploaded JPEG Asset) -->
                    <img src="/images/PT%20BEK.jpeg" alt="PT BEK Logo" style="height: 55px; object-fit: contain;" />
                </div>

                <p style="font-size: 24px; color: #4b5563; margin-bottom: 15px;">This is to certify that</p>
                
                <h2 style="font-size: 64px; font-family: serif; color: #111827; margin: 0 0 15px 0; font-weight: normal;">{authStore.user?.name || 'Peserta'}</h2>
                
                <p style="font-size: 22px; color: #374151; max-width: 800px; margin: 0 auto; line-height: 1.4;">
                    Telah menyelesaikan dengan sangat baik program pelatihan<br/>
                    <strong style="color: #111827; display: block; font-size: 26px; margin-top: 8px;">{certTitle}</strong>
                </p>

                <!-- Footer Area (Signatures & Badge) -->
                <div style="display: flex; justify-content: space-between; align-items: flex-end; width: 100%; padding: 0 40px; margin-top: auto; margin-bottom: 0px;">
                    
                    <!-- Left Signature (KTT) -->
                    <div style="display: flex; flex-direction: column; align-items: center; width: 230px;">
                        <div style="height: 60px; display: flex; align-items: flex-end; justify-content: center; margin-bottom: 8px;">
                            <span style="font-family: 'Brush Script MT', cursive, serif; font-size: 42px; color: #1f2937; opacity: 0.8; transform: rotate(-5deg);">Iman Mandiri</span>
                        </div>
                        <div style="width: 100%; border-top: 1px solid #4b5563; margin-bottom: 6px;"></div>
                        <strong style="font-size: 17px; color: #111827;">Iman Mandiri</strong>
                        <span style="font-size: 15px; color: #4b5563;">Kepala Tehnik Tambang (KTT)</span>
                    </div>

                    <!-- Center Badge & Details -->
                    <div style="display: flex; flex-direction: column; align-items: center; justify-content: flex-end; margin-bottom: 5px;">
                        <div style="width: 120px; height: 120px; border-radius: 50%; background: linear-gradient(135deg, #fde047, #eab308, #ca8a04); border: 4px solid #fef08a; box-shadow: 0 8px 12px -3px rgba(234, 179, 8, 0.4); display: flex; flex-direction: column; align-items: center; justify-content: center; margin-bottom: 15px; position: relative;">
                            
                            <span style="font-size: 11px; font-weight: bold; letter-spacing: 1px; color: #713f12; margin-bottom: 2px;">AWARDED</span>
                            <span style="font-size: 32px; font-family: serif; font-weight: 900; color: #ffffff; text-shadow: 1px 1px 2px rgba(0,0,0,0.2);">{new Date().getFullYear()}</span>
                            
                        </div>
                        
                        <p style="font-size: 15px; font-weight: 500; color: #374151; margin: 0 0 4px 0;">Date of issue: {getFormattedDate(certificateData.updated_at) || new Date().toLocaleDateString('id-ID')}</p>
                        <p style="font-size: 15px; font-weight: 500; color: #374151; margin: 0;">Certificate ID: {certificateData.room_id}84{certificateData.user_id}94</p>
                    </div>

                    <!-- Right Signature (HSEC) -->
                    <div style="display: flex; flex-direction: column; align-items: center; width: 230px;">
                        <div style="height: 60px; display: flex; align-items: flex-end; justify-content: center; margin-bottom: 8px;">
                            <span style="font-family: 'Brush Script MT', cursive, serif; font-size: 42px; color: #1f2937; opacity: 0.8; transform: rotate(-2deg);">Cipto Hadi</span>
                        </div>
                        <div style="width: 100%; border-top: 1px solid #4b5563; margin-bottom: 6px;"></div>
                        <strong style="font-size: 17px; color: #111827;">Cipto Hadi Purnomo</strong>
                        <span style="font-size: 15px; color: #4b5563;">Manager Departement HSEC</span>
                    </div>

                </div>
            </div>
        </div>
    {/if}
</div>
