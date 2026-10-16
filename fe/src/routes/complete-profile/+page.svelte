<script lang="ts">
    import { goto } from '$app/navigation';
    import { completeProfile } from '$lib/api/auth';
    import { authStore } from '$lib/stores/auth.svelte';
    import { ApiError } from '$lib/api/client';
    import { onMount } from 'svelte';
    import { PUBLIC_API_URL } from '$env/static/public';
    import { driver } from 'driver.js';
    import 'driver.js/dist/driver.css';
    import { XCircle } from 'lucide-svelte';

    import SearchableSelect from '$lib/components/SearchableSelect.svelte';
    import { sesiHabis } from '$lib/session';

    let alias_name = $state('');
    let full_name = $state('');
    let company_name = $state('');
    let department = $state('');
    let division = $state('');
    let job_position = $state('');
    let position = $state('');
    let permit_id = $state('');
    let work_sector = $state('');

    const companyOptions = [
        "PT Bharinto Ekatama (BEK)", 
        "PT Tractors Rental Perdana (TRP)",
        "PT Wahyudi Andy Laksito Setiarso (WALS)",
        "PT Sinar Nirwana Sari (SNS)",
        "PT Gobel Dharma Sarana Karya (GDSK)",
        "PT Postiga Sejahtera (PS)",
        "PT Mitra Prima Anugerah (MPA)",
        "PT Tunas Jaya Perkasa (TJP)",
        "PT Pore Sendawar Jaya (PSJ)",
        "PT Pamapersada Nusantara (PAMA)",
        "PT United Tractors (UT)",
        "PT Equipment Reliability Management (ERM)",
        "PT Tementang Jaya (TJ)",
        "PT Gunungmas Sukses Makmur (GSM)",
        "PT Kubar Outsource Global (KOG)",
        "PT Transkon Jaya (TJ)",
        "PT Abadi Raya Commerce (ARCO)",
        "PT Bagong Dekaka Makmur (BDM)",
        "PT Partsindo Servicatama (PS)",
        "PT Kalimantan Multi Parts (KMP)",
        "PT Medika Jasa Utama (MJU)",
        "PT Bina Pertiwi (BP)",
        "PT Purnama Liana Nugraha (PLN)",
        "PT Grasindo Pratama (GP)",
        "PT Maju Persada Energi (MPE)",
        "PT Runa Persada (RP)",
        "PT Lancarjaya Mitra Abadi (LMA)",
        "PT Cosyindo Teknik (CT)",
        "PT Buana Jaya Rentama (BJR)",
        "PT Kaltim Medika Utama (KMU)",
        "PT Hidupbaru Sukses Mandiri (HSM)",
        "KSU \" Sempekat Bersama Ehau Mandiri\""
    ];
    
    // Default options for non-BEK companies
    const defaultDeptOptions = [
        "Produksi",
        "Plant",
        "HR",
        "GA",
        "Eksternal",
        "Supply Chain Management / Logistik",
        "HSE"
    ];
    
    const defaultDivisionMapping: Record<string, string[]> = {
        "Produksi": ["Produksi"],
        "Plant": ["Plant"],
        "HR": ["HR"],
        "GA": ["GA"],
        "Eksternal": ["Eksternal"],
        "Supply Chain Management / Logistik": ["Supply Chain Management / Logistik"],
        "HSE": ["HSE"]
    };
    
    const defaultJobPositionOptions = [
        "Manager",
        "Superintendent",
        "SPV",
        "Foreman"
    ];

    // Options for PT Bharinto Ekatama (BEK)
    const bekDeptOptions = [
        "Mine Geology & Planning (MGP)",
        "Mine Operation",
        "HSEC",
        "Coal Handling & Processing",
        "Coal Supply Management",
        "Maintenance",
        "Administrations",
        "Digital, System & Performance Management (DSPM)",
        "Security"
    ];

    const bekDivisionMapping: Record<string, string[]> = {
        "Mine Geology & Planning (MGP)": [
            "Project Manager", "Divisi Mine Engineering", "Divisi Geology", 
            "Divisi Survey", "Divisi Geotechnical & Hidrology", "Divisi Mine Closure", "Divisi MGP Admin"
        ],
        "Mine Operation": [
            "Divisi Contractor Management", "Divisi Coal Management", "Divisi Mine Pit Service", 
            "Divisi Mine Rehabilitation", "Divisi Blasting & Explosive Management", "Divisi Mine Operation Admin"
        ],
        "HSEC": [
            "Divisi Safety & Occupational Health", "Divisi Environment", "Divisi Community Development", "Divisi HSEC Admin"
        ],
        "Coal Handling & Processing": [
            "Divisi Coal Processing Plant", "Divisi Coal Hauling", "Divisi Coal Loading"
        ],
        "Coal Supply Management": [
            "Divisi Coal Supply Planning", "Divisi Coal Quality Management", "Divisi Laboratory"
        ],
        "Maintenance": [
            "Technical Advisor", "Divisi Maintenance Planning & Engineering", "Divisi Mechanical Facility", 
            "Divisi Electrical Facility", "Divisi Civil"
        ],
        "Administrations": [
            "Divisi Human Resources", "Divisi Finance & Accounting", "Divisi General Services", 
            "Divisi Information Technology", "Divisi External Relations"
        ],
        "Digital, System & Performance Management (DSPM)": [
            "Divisi Digital & Innovation Management", "Divisi System Management", 
            "Divisi Data Analytic & Performance Management", "Divisi Compliance & Risk Management"
        ],
        "Security": [
            "Divisi Intelligent & Investigation", "Divisi Security Operation Coordinator ½", 
            "Divisi Security Law Enforcement", "Divisi Security Admin"
        ]
    };

    const bekJobPositionOptions = [
        "KTT",
        "Manager",
        "Superintendent",
        "Section Chief",
        "SPV",
        "Foreman"
    ];

    const bekPositionMapping: Record<string, string[]> = {
        "KTT": ["Mine Head"],
        "Manager": ["Head Departement"],
        "Superintendent": ["Head of Division Department"],
        "Section Chief": ["Section Leader"],
        "SPV": ["Site Supervisor"],
        "Foreman": ["Admin", "Staff", "Operator", "Helper", "Teknisi"]
    };

    const defaultPositionMapping: Record<string, string[]> = {
        "Manager": ["Kepala Departement"],
        "Superintendent": ["Kepala Divisi Departement"],
        "SPV": ["Penanggung Jawab Oprasional"],
        "Foreman": ["Admin", "Staff", "Operator", "Helper", "Teknisi", "Clerk"]
    };

    let deptOptions = $derived(company_name === 'PT Bharinto Ekatama (BEK)' ? bekDeptOptions : defaultDeptOptions);
    let divisionMapping = $derived(company_name === 'PT Bharinto Ekatama (BEK)' ? bekDivisionMapping : defaultDivisionMapping);
    let jobPositionOptions = $derived(company_name === 'PT Bharinto Ekatama (BEK)' ? bekJobPositionOptions : defaultJobPositionOptions);
    let divisionOptions = $derived(department && divisionMapping[department] ? divisionMapping[department] : []);
    let positionOptions = $derived(
        company_name === 'PT Bharinto Ekatama (BEK)'
            ? (job_position && bekPositionMapping[job_position] ? bekPositionMapping[job_position] : [])
            : (job_position && defaultPositionMapping[job_position] ? defaultPositionMapping[job_position] : [])
    );

    $effect(() => {
        if (job_position === 'KTT') {
            department = '';
            division = '';
        } else if (department && !deptOptions.includes(department)) {
            department = '';
            division = '';
        }
        if (job_position && !jobPositionOptions.includes(job_position)) {
            job_position = '';
            position = '';
        }
        if (position && !positionOptions.includes(position)) {
            position = '';
        }
    });

    let isLoading = $state(false);
    let errorMessage = $state('');

    // Photo Upload State
    let photoPreview = $state('https://img.daisyui.com/images/profile/demo/spiderperson@192.webp');
    let selectedPhoto = $state<File | null>(null);

    onMount(() => {
        if (authStore.user) {
            alias_name = authStore.user.alias_name || '';
            full_name = authStore.user.full_name || authStore.user.name || '';
            company_name = authStore.user.company_name || '';
            department = authStore.user.department || '';
            division = authStore.user.division || '';
            job_position = authStore.user.job_position || '';
            position = authStore.user.position || '';
            permit_id = authStore.user.permit_id || '';
            work_sector = authStore.user.work_sector || '';
            
            if (authStore.user.photo_url) {
                photoPreview = authStore.user.photo_url.startsWith('http') 
                    ? authStore.user.photo_url 
                    : `${PUBLIC_API_URL.replace('/api', '')}/${authStore.user.photo_url}`;
            }
        }
    });

    let isTourInitialized = false;

    $effect(() => {
        if (authStore.user && !isTourInitialized) {
            const hasSeenProfileTour = localStorage.getItem('hasSeenProfileTour');
            if (!hasSeenProfileTour) {
                isTourInitialized = true;
                setTimeout(() => {
                    const driverObj = driver({
                        showProgress: true,
                        nextBtnText: 'Lanjut &rarr;',
                        prevBtnText: '&larr; Kembali',
                        doneBtnText: 'Selesai',
                        steps: [
                            {
                                element: '#tour-form-profil',
                                popover: { title: 'Lengkapi Data Diri', description: 'Isi semua data diri yang wajib agar Anda dapat mengakses materi pelatihan dan ujian.', side: 'top', align: 'center' }
                            }
                        ],
                        onDestroyStarted: () => {
                            driverObj.destroy();
                            localStorage.setItem('hasSeenProfileTour', 'true');
                        }
                    });
                    driverObj.drive();
                }, 1000);
            }
        }
    });

    function handlePhotoChange(e: Event) {
        const target = e.target as HTMLInputElement;
        const file = target.files?.[0];
        if (file) {
            selectedPhoto = file;
            photoPreview = URL.createObjectURL(file);
        }
    }

    // Drag and Drop State
    let isDragging = $state(false);

    function handleDragOver(e: DragEvent) {
        e.preventDefault();
        isDragging = true;
    }

    function handleDragLeave() {
        isDragging = false;
    }

    function handleDrop(e: DragEvent) {
        e.preventDefault();
        isDragging = false;
        const file = e.dataTransfer?.files?.[0];
        if (file && file.type.startsWith('image/')) {
            selectedPhoto = file;
            photoPreview = URL.createObjectURL(file);
        }
    }

    async function handleSubmit() {
        errorMessage = '';
        isLoading = true;

        try {
            if (!authStore.token) {
                throw new Error("Token tidak ditemukan. Silakan login ulang.");
            }

            let uploadedPhotoUrl = authStore.user?.photo_url || '';

            if (selectedPhoto) {
                const formData = new FormData();
                formData.append('image', selectedPhoto);
                
                const uploadRes = await fetch(`${PUBLIC_API_URL}/upload-image`, {
                    method: 'POST',
                    headers: { 'Authorization': `Bearer ${authStore.token}` },
                    body: formData
                });
                if (sesiHabis(uploadRes.status)) return;
                const uploadJson = await uploadRes.json();
                
                if (uploadRes.ok && uploadJson.data?.image_url) {
                    uploadedPhotoUrl = uploadJson.data.image_url;
                } else {
                    throw new Error(uploadJson.message || "Gagal mengunggah foto profil");
                }
            }

            const result = await completeProfile({
                token: authStore.token,
                alias_name,
                full_name,
                company_name,
                subcontractor_name: '',
                department,
                division,
                job_position,
                position,
                permit_id,
                work_sector,
                photo_url: uploadedPhotoUrl
            });
            
            // Update auth store
            if (authStore.token) {
                authStore.setAuth(authStore.token, result.user);
            }

            // Redirect back to dashboard or requested page
            goto('/dashboard');
            
        } catch (err) {
            errorMessage = err instanceof ApiError ? err.message : 'Gagal menyimpan profil. Periksa kembali isian Anda.';
        } finally {
            isLoading = false;
        }
    }
</script>

<svelte:head>
    <title>Lengkapi Profil — Training App</title>
</svelte:head>

<div class="min-h-screen bg-base-200 py-10 px-4 flex flex-col justify-center items-center">
    
    <div class="card w-full max-w-3xl bg-base-100 shadow-2xl border border-base-200">
        <div class="card-body">
            
            <div class="text-center mb-6">
                <h2 class="text-3xl font-bold">Lengkapi Profil Anda</h2>
                <p class="text-base-content/70 mt-2">Anda wajib melengkapi data di bawah ini sebelum dapat mengikuti pre-test, post-test, atau pelatihan.</p>
            </div>

            {#if errorMessage}
                <div class="alert alert-error mb-6">
                    <XCircle class="stroke-current shrink-0 h-6 w-6" />
                    <span>{errorMessage}</span>
                </div>
            {/if}

            <form onsubmit={(e) => { e.preventDefault(); handleSubmit(); }} class="grid grid-cols-1 md:grid-cols-2 gap-4" id="tour-form-profil">
                
                <div 
                    class="md:col-span-2 flex flex-col items-center justify-center gap-2 mb-4 p-6 border-2 border-dashed rounded-box transition-all duration-300 {isDragging ? 'border-primary bg-primary/10 scale-[1.02] shadow-inner shadow-primary/20' : 'border-base-300 bg-base-200/50 hover:border-primary/50'}"
                    ondragover={handleDragOver}
                    ondragleave={handleDragLeave}
                    ondrop={handleDrop}
                    role="region"
                    aria-label="Upload Foto"
                >
                    <div class="avatar mb-2">
                        <div class="ring-primary ring-offset-base-100 w-32 h-32 rounded-full ring-4 ring-offset-4">
                            <img src={photoPreview} alt="Avatar Preview" class="object-cover" />
                        </div>
                    </div>
                    <fieldset class="fieldset w-full flex flex-col items-center">
                        <input type="file" onchange={handlePhotoChange} class="file-input file-input-sm file-input-bordered file-input-primary w-full max-w-xs bg-base-100" accept="image/*" />
                        <label class="label text-[10px] text-base-content/60 justify-center mt-1">Unggah Foto Profil (Opsional, Maks. 2MB)</label>
                    </fieldset>
                </div>

                <div>
                    <label for="full_name" class="mb-2 text-base-content font-medium text-sm inline-block">Nama Lengkap (Sesuai KTP)</label>
                    <input type="text" id="full_name" bind:value={full_name} required placeholder="Isi Nama Lengkap"
                        class="px-3 py-2.5 text-sm text-base-content rounded-md bg-base-100 w-full border border-base-300 focus:outline-none focus:border-primary focus:ring-1 focus:ring-primary" />
                </div>
                
                <div>
                    <label for="alias_name" class="mb-2 text-base-content font-medium text-sm inline-block">Nama Pendek (Alias)</label>
                    <input type="text" id="alias_name" bind:value={alias_name} required placeholder="Isi Nama Panggilan"
                        class="px-3 py-2.5 text-sm text-base-content rounded-md bg-base-100 w-full border border-base-300 focus:outline-none focus:border-primary focus:ring-1 focus:ring-primary" />
                </div>

                <div>
                    <label for="permit_id" class="mb-2 text-base-content font-medium text-sm inline-block">Nomor ID Permit/Simper</label>
                    <input type="text" id="permit_id" bind:value={permit_id} required placeholder="Isi Nomor ID Permit/Simper"
                        class="px-3 py-2.5 text-sm text-base-content rounded-md bg-base-100 w-full border border-base-300 focus:outline-none focus:border-primary focus:ring-1 focus:ring-primary" />
                </div>

                <div>
                    <label class="mb-2 text-base-content font-medium text-sm inline-block">Nama Perusahaan</label>
                    <SearchableSelect bind:value={company_name} options={companyOptions} placeholder="Pilih Perusahaan" />
                </div>

                {#if job_position !== 'KTT'}
                    <div>
                        <label class="mb-2 text-base-content font-medium text-sm inline-block">Departemen</label>
                        <SearchableSelect bind:value={department} options={deptOptions} placeholder="Pilih Departemen" />
                    </div>          

                    <div>
                        <label class="mb-2 text-base-content font-medium text-sm inline-block">Divisi</label>
                        {#if department}
                            <SearchableSelect bind:value={division} options={divisionOptions} placeholder="Pilih Divisi" />
                        {:else}
                            <input type="text" class="px-3 py-2.5 text-sm text-base-content/50 rounded-md bg-base-200 w-full border border-base-300 cursor-not-allowed" disabled value="Pilih Departemen Dahulu" />
                        {/if}
                    </div>
                {/if}

                <div>
                    <label class="mb-2 text-base-content font-medium text-sm inline-block">Jabatan</label>
                    <SearchableSelect bind:value={job_position} options={jobPositionOptions} placeholder="Pilih Jabatan" direction="up" />
                </div>

                <div>
                    <label class="mb-2 text-base-content font-medium text-sm inline-block">Posisi</label>
                    <SearchableSelect bind:value={position} options={positionOptions} placeholder="Pilih Posisi" direction="up" />
                </div>

                <div>
                    <label for="work_sector" class="mb-2 text-base-content font-medium text-sm inline-block">Kawasan Area Kerja</label>
                    <input type="text" id="work_sector" bind:value={work_sector} required placeholder="Isi Wilayah Area Kerja"
                        class="px-3 py-2.5 text-sm text-base-content rounded-md bg-base-100 w-full border border-base-300 focus:outline-none focus:border-primary focus:ring-1 focus:ring-primary" />
                </div>

                <div class="md:col-span-2 mt-6 flex justify-center">
                    <button type="submit" class="btn btn-primary w-1/2" disabled={isLoading}>
                        {#if isLoading}
                            <span class="loading loading-spinner"></span> Menyimpan...
                        {:else}
                            Simpan Profil & Lanjutkan
                        {/if}
                    </button>
                </div>
                
            </form>
        </div>
    </div>
</div>
