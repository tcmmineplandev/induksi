import { apiRequest } from './client';

export type AuthUser = {
	id: number;
	name: string;
	email: string;
	role: 'admin' | 'user';
	is_profile_complete?: boolean;
	alias_name?: string;
	full_name?: string;
	company_name?: string;
	subcontractor_name?: string;
	department?: string;
	division?: string;
	permit_id?: string;
	job_position?: string;
	position?: string;
	work_sector?: string;
	photo_url?: string;
};

export type AuthResponse = {
	token: string;
	user: AuthUser;
};

export function registerUser(input: { name: string; email: string; password: string }) {
	return apiRequest<AuthResponse | { requires_otp: true; message: string; email: string }>('/auth/register', {
		method: 'POST',
		body: input
	});
}

export function loginUser(input: { email: string; password: string }) {
	return apiRequest<AuthResponse | { requires_otp: true; message: string; email: string }>('/auth/login', {
		method: 'POST',
		body: input
	});
}

export function verifyOTP(input: { email: string; code: string }) {
	return apiRequest<AuthResponse>('/auth/verify-otp', {
		method: 'POST',
		body: input
	});
}

export function completeProfile(input: {
	token: string;
	alias_name: string;
	full_name: string;
	company_name: string;
	subcontractor_name: string;
	department: string;
	division: string;
	permit_id: string;
	job_position: string;
	position: string;
	work_sector: string;
	photo_url?: string;
}) {
	const { token, ...bodyData } = input;
	return apiRequest<{ message: string; user: AuthUser }>('/profile', {
		method: 'PUT',
		body: bodyData,
		token: token
	});
}

export function getMe(token: string) {
	return apiRequest<AuthUser>('/me', { token });
}
