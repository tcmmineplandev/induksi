import { browser } from '$app/environment';
import type { AuthUser } from '$lib/api/auth';

const STORAGE_KEY = 'training_app_auth';

type AuthState = {
	token: string | null;
	user: AuthUser | null;
};

function loadFromStorage(): AuthState {
	if (!browser) return { token: null, user: null };
	try {
		const raw = localStorage.getItem(STORAGE_KEY) || sessionStorage.getItem(STORAGE_KEY);
		if (!raw) return { token: null, user: null };
		return JSON.parse(raw) as AuthState;
	} catch {
		return { token: null, user: null };
	}
}

function createAuthStore() {
	const initial = loadFromStorage();
	let token = $state<string | null>(initial.token);
	let user = $state<AuthUser | null>(initial.user);

	function persist(remember: boolean) {
		if (!browser) return;
		const data = JSON.stringify({ token, user });
		if (remember) {
			localStorage.setItem(STORAGE_KEY, data);
			sessionStorage.removeItem(STORAGE_KEY);
		} else {
			sessionStorage.setItem(STORAGE_KEY, data);
			localStorage.removeItem(STORAGE_KEY);
		}
	}

	return {
		get token() {
			return token;
		},
		get user() {
			return user;
		},
		get isLoggedIn() {
			return token !== null;
		},
		get isAdmin() {
			return user?.role === 'admin';
		},
		setAuth(newToken: string, newUser: AuthUser, remember: boolean = true) {
			token = newToken;
			user = newUser;
			persist(remember);
		},
		logout() {
			token = null;
			user = null;
			if (browser) {
				localStorage.removeItem(STORAGE_KEY);
				sessionStorage.removeItem(STORAGE_KEY);
			}
		}
	};
}

export const authStore = createAuthStore();
