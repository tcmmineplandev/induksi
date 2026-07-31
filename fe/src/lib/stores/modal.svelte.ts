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

export function showAppModal(title: string, message: string, copyText: string = ''): Promise<void> {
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
    return new Promise((resolve) => {
        appModalStore.type = 'confirm';
        appModalStore.title = title;
        appModalStore.message = message;
        appModalStore.isOpen = true;
        appModalStore.resolve = resolve;
    });
}

export function showAppPrompt(title: string, placeholder: string = ''): Promise<string | null> {
    return new Promise((resolve) => {
        appModalStore.type = 'prompt';
        appModalStore.title = title;
        appModalStore.message = '';
        appModalStore.inputPlaceholder = placeholder;
        appModalStore.inputValue = '';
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
