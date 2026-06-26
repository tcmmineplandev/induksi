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
		const raw = localStorage.getItem(STORAGE_KEY);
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

	function persist() {
		if (!browser) return;
		localStorage.setItem(STORAGE_KEY, JSON.stringify({ token, user }));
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
		setAuth(newToken: string, newUser: AuthUser) {
			token = newToken;
			user = newUser;
			persist();
		},
		logout() {
			token = null;
			user = null;
			if (browser) localStorage.removeItem(STORAGE_KEY);
		}
	};
}

export const authStore = createAuthStore();
