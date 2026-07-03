export const themeStore = $state({
    isDarkMode: false,
    preferredLightTheme: 'light',
    preferredDarkTheme: 'dark'
});

export function initTheme() {
    if (typeof window === 'undefined') return;
    
    const storedLight = localStorage.getItem('preferredLightTheme');
    const storedDark = localStorage.getItem('preferredDarkTheme');
    const storedIsDark = localStorage.getItem('isDarkMode');

    if (storedLight) themeStore.preferredLightTheme = storedLight;
    if (storedDark) themeStore.preferredDarkTheme = storedDark;
    if (storedIsDark !== null) {
        themeStore.isDarkMode = storedIsDark === 'true';
    }

    applyTheme();
}

export function applyTheme() {
    if (typeof document === 'undefined') return;
    const theme = themeStore.isDarkMode ? themeStore.preferredDarkTheme : themeStore.preferredLightTheme;
    document.documentElement.setAttribute('data-theme', theme);
}

export function toggleTheme() {
    themeStore.isDarkMode = !themeStore.isDarkMode;
    localStorage.setItem('isDarkMode', String(themeStore.isDarkMode));
    applyTheme();
}

export function updateThemePreferences(light: string, dark: string) {
    themeStore.preferredLightTheme = light;
    themeStore.preferredDarkTheme = dark;
    localStorage.setItem('preferredLightTheme', light);
    localStorage.setItem('preferredDarkTheme', dark);
    applyTheme();
}
