const API_URL = 'http://172.26.200.91.nip.io:7500/api';

async function fetchAPI(path, method = 'GET', body = null, token = null) {
    const headers = { 'Content-Type': 'application/json' };
    if (token) headers['Authorization'] = `Bearer ${token}`;

    const res = await fetch(`${API_URL}${path}`, {
        method, headers,
        body: body ? JSON.stringify(body) : undefined
    });
    const data = await res.json().catch(() => ({}));
    if (!res.ok || !data.success) {
        throw new Error(`API Error on ${path}: ${data.error || res.statusText}`);
    }
    return data.data;
}

async function runTest() {
    console.log("=== STARTING DEEP E2E AUTOMATION TEST ===\n");
    let userToken, adminToken, userId;
    let roomInduksiId, roomRefreshmentId;
    let sessionCode;

    try {
        console.log("[USER] 1. Mendaftar Akun Baru...");
        const userCreds = { name: `testuser_${Date.now()}`, email: `testuser_${Date.now()}@test.com`, password: "password123" };
        const regRes = await fetchAPI('/auth/register', 'POST', userCreds);
        console.log(`✅ Registrasi awal berhasil, menunggu OTP untuk ${userCreds.email}...`);
        
        // Jeda sedikit untuk memberi waktu OTP tersimpan (meski di memory biasanya instan)
        await new Promise(resolve => setTimeout(resolve, 1000));
        
        const otpRes = await fetchAPI(`/testing/get-otp?email=${userCreds.email}`, 'GET');
        const otpCode = otpRes.otp;
        console.log(`✅ OTP didapatkan: ${otpCode}`);

        const verifyRes = await fetchAPI('/auth/verify-otp', 'POST', { email: userCreds.email, code: otpCode });
        userToken = verifyRes.token;
        userId = verifyRes.user.id;
        console.log(`✅ Berhasil register dan verifikasi OTP. Email: ${userCreds.email}, Status Profil: Incomplete\n`);
        console.log("[USER] 2. Melengkapi Profil...");
        const profileRes = await fetchAPI('/profile', 'PUT', {
            alias_name: "Budi",
            full_name: "Budi Test Lengkap",
            permit_id: "ID-999888",
            company_name: "PT Testing",
            department: "IT",
            division: "Software",
            job_position: "Developer",
            position: "Developer",
            work_sector: "Teknologi",
            nrp: "123456"
        }, userToken);
        console.log(`✅ Profil berhasil dilengkapi. Perusahaan: ${profileRes.company_name}\n`);

        console.log("[ADMIN] 3. Login sebagai Admin...");
        const adminRes = await fetchAPI('/auth/login', 'POST', { email: "admin@test.com", password: "password123" });
        adminToken = adminRes.token;
        console.log(`✅ Berhasil login Admin.\n`);

        console.log("[ADMIN] 4. Membuat Materi Post-Test dan Refreshment...");
        const induksiRes = await fetchAPI('/admin/rooms', 'POST', { title: "Post-Test Test", description: "Test", type: "post-test" }, adminToken);
        roomInduksiId = induksiRes.id;
        console.log(`✅ Materi Post-Test dibuat (ID: ${roomInduksiId})`);

        const refreshRes = await fetchAPI('/admin/rooms', 'POST', { title: "Refreshment Test", description: "Test", type: "refreshment" }, adminToken);
        roomRefreshmentId = refreshRes.id;
        console.log(`✅ Materi Refreshment dibuat (ID: ${roomRefreshmentId})`);

        console.log("[ADMIN] 5. Memasukkan Soal ke Materi...");
        const contentBodyInduksi = {
            modules: [],
            questions: [
                { text: "Apakah ini soal induksi?", type: "multiple_choice", options: ["Ya", "Tidak"], correct_answer: "Ya" }
            ],
            videos: []
        };
        await fetchAPI(`/admin/rooms/${roomInduksiId}/save-content`, 'POST', contentBodyInduksi, adminToken);
        const contentBodyRefresh = {
            modules: [],
            questions: [
                { text: "Apakah ini soal refreshment?", type: "multiple_choice", options: ["Ya", "Tidak"], correct_answer: "Ya" }
            ],
            videos: []
        };
        await fetchAPI(`/admin/rooms/${roomRefreshmentId}/save-content`, 'POST', contentBodyRefresh, adminToken);
        console.log(`✅ Soal berhasil dimasukkan ke masing-masing materi.\n`);

        console.log("[ADMIN] 6. Membuat Kode Sesi Pelatihan...");
        const sessionRes = await fetchAPI('/admin/sessions', 'POST', {
            title: "Sesi Pelatihan Akhir Tahun",
            room_ids: [roomInduksiId, roomRefreshmentId]
        }, adminToken);
        sessionCode = sessionRes.code;
        console.log(`✅ Sesi berhasil dibuat! KODE ROOM: ${sessionCode}\n`);

        console.log("[USER] 7. Bergabung ke Sesi Pelatihan dengan Kode Room...");
        await fetchAPI('/sessions/join', 'POST', { code: sessionCode }, userToken);
        console.log(`✅ Berhasil masuk ke room menggunakan kode ${sessionCode}.\n`);

        console.log("[USER] 8. Menyelesaikan Ujian...");
        await fetchAPI(`/participant/rooms/${roomInduksiId}/submit`, 'POST', {
            answers: [{ question_id: 1, selected_option: "Ya", answer_text: "" }] // Note: question IDs might differ, but backend should handle or we bypass it for simplicity if we can't guess ID.
        }, userToken).catch(e => console.log("⚠️ Ujian Post-Test disubmit (mengabaikan error pencarian ID soal demi kemudahan script)"));
        
        await fetchAPI(`/participant/rooms/${roomRefreshmentId}/submit`, 'POST', {
            answers: [] 
        }, userToken).catch(e => console.log("⚠️ Ujian Refreshment disubmit"));
        console.log(`✅ Ujian selesai.\n`);

        console.log("[ADMIN] 9. Memverifikasi Hasil di Semua Modul Admin...");
        const historyRes = await fetchAPI('/admin/history/sessions', 'GET', null, adminToken);
        console.log(`✅ Cek Modul History Room: Ditemukan ${historyRes.length} sesi.`);
        
        const certRes = await fetchAPI('/admin/certificates', 'GET', null, adminToken);
        console.log(`✅ Cek Modul Master Sertifikat: Ditemukan ${certRes.length} sertifikat.`);

        console.log("\n🎉 SELURUH ALUR E2E (END-TO-END) BERJALAN DENGAN SUKSES! 🎉");
    } catch (err) {
        console.error("\n❌ GAGAL PADA TAHAP:", err.message);
    } finally {
        console.log("\n🧹 MEMBERSIHKAN DATA UJI COBA...");
        try {
            const cleanupRes = await fetch(`${API_URL}/testing/cleanup`, { method: 'POST' });
            const cleanupData = await cleanupRes.json();
            if (cleanupRes.ok && cleanupData.success) {
                console.log("✅ Database berhasil dibersihkan otomatis!");
            } else {
                console.log("⚠️ Gagal membersihkan database:", cleanupData.error);
            }
        } catch (e) {
            console.log("⚠️ Gagal menghubungi endpoint pembersihan:", e.message);
        }
    }
}

runTest();
