export const appModalStore = $state({
    isOpen: false,
    title: '',
    message: '',
    type: 'alert' as 'alert' | 'confirm' | 'prompt',
    inputValue: '',
    inputPlaceholder: '',
    copyText: '',
    resolve: null as ((value: any) => void) | null
});

/**
 * Selesaikan Promise modal yang masih menggantung sebelum membuka modal baru.
 * Tanpa ini, pemanggil yang meng-`await` modal lama tidak akan pernah lanjut
 * (mis. tombol tetap disabled di keadaan "Memproses...").
 */
function settlePending() {
    const pending = appModalStore.resolve;
    if (!pending) return;
    appModalStore.resolve = null;
    if (appModalStore.type === 'confirm') pending(false);
    else if (appModalStore.type === 'prompt') pending(null);
    else pending(undefined);
}

export function showAppModal(title: string, message: string, copyText: string = ''): Promise<void> {
    settlePending();
    return new Promise((resolve) => {
        appModalStore.type = 'alert';
        appModalStore.title = title;
        appModalStore.message = message;
        appModalStore.copyText = copyText;
        appModalStore.isOpen = true;
        appModalStore.resolve = resolve;
    });
}

export function showAppConfirm(title: string, message: string): Promise<boolean> {
    settlePending();
    return new Promise((resolve) => {
        appModalStore.type = 'confirm';
        appModalStore.title = title;
        appModalStore.message = message;
        appModalStore.isOpen = true;
        appModalStore.resolve = resolve;
    });
}

/**
 * `usulan` mengisi kolom input, bukan sekadar jadi teks abu-abu.
 *
 * Sebelumnya nilai itu hanya dipasang sebagai placeholder sementara `inputValue`
 * dibiarkan kosong. Akibatnya nama usulan terlihat seperti sudah terisi, lalu
 * menekan Ok mengembalikan string kosong -- dan setiap pemanggil menuliskan
 * `if (!title) return;`, sehingga aksinya batal diam-diam tanpa pesan apa pun.
 * Semua pemanggil memang mengirim nama usulan yang siap dipakai, jadi mengisinya
 * sekaligus adalah yang mereka maksud.
 */
export function showAppPrompt(title: string, usulan: string = ''): Promise<string | null> {
    settlePending();
    return new Promise((resolve) => {
        appModalStore.type = 'prompt';
        appModalStore.title = title;
        appModalStore.message = '';
        appModalStore.inputPlaceholder = usulan;
        appModalStore.inputValue = usulan;
        appModalStore.isOpen = true;
        appModalStore.resolve = resolve;
    });
}

export function handleModalOk() {
    if (appModalStore.resolve) {
        if (appModalStore.type === 'confirm') appModalStore.resolve(true);
        else if (appModalStore.type === 'prompt') appModalStore.resolve(appModalStore.inputValue);
        else if (appModalStore.type === 'alert') appModalStore.resolve(undefined);
    }
    appModalStore.isOpen = false;
    appModalStore.resolve = null;
}

export function hideAppModal() {
    if (appModalStore.resolve) {
        if (appModalStore.type === 'confirm') appModalStore.resolve(false);
        else if (appModalStore.type === 'prompt') appModalStore.resolve(null);
        else if (appModalStore.type === 'alert') appModalStore.resolve(undefined);
    }
    appModalStore.isOpen = false;
    appModalStore.resolve = null;
}
