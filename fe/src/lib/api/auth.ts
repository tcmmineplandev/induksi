import { apiRequest } from './client';

export type AuthUser = {
	id: number;
	name: string;
	email: string;
	role: 'admin' | 'user';
};

export type AuthResponse = {
	token: string;
	user: AuthUser;
};

export function registerUser(input: { name: string; email: string; password: string }) {
	return apiRequest<AuthResponse>('/auth/register', {
		method: 'POST',
		body: input
	});
}

export function loginUser(input: { email: string; password: string }) {
	return apiRequest<AuthResponse>('/auth/login', {
		method: 'POST',
		body: input
	});
}

export function getMe(token: string) {
	return apiRequest<AuthUser>('/me', { token });
}
