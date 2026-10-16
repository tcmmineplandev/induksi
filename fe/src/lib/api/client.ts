import { PUBLIC_API_URL } from '$env/static/public';
import { sesiHabis } from '$lib/session';

const BASE_URL = PUBLIC_API_URL;

export class ApiError extends Error {
	status: number;
	constructor(message: string, status: number) {
		super(message);
		this.status = status;
	}
}

type RequestOptions = {
	method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';
	body?: unknown;
	token?: string | null;
};

/**
 * Wrapper fetch terpusat ke backend Gin.
 * Semua respons backend mengikuti format { success, data } atau { success: false, error }.
 */
export async function apiRequest<T>(path: string, options: RequestOptions = {}): Promise<T> {
	const { method = 'GET', body, token } = options;

	const headers: Record<string, string> = {
		'Content-Type': 'application/json'
	};
	if (token) {
		headers['Authorization'] = `Bearer ${token}`;
	}

	const res = await fetch(`${BASE_URL}${path}`, {
		method,
		headers,
		body: body ? JSON.stringify(body) : undefined
	});

	// 401 di sini hanya bisa datang dari middleware JWT, sebab endpoint yang
	// memakai 401 untuk arti lain (login, OTP) dipanggil tanpa token.
	if (token && sesiHabis(res.status)) {
		throw new ApiError('Sesi Anda sudah berakhir. Silakan masuk kembali.', 401);
	}

	const json = await res.json().catch(() => null);

	if (!res.ok || !json?.success) {
		const message = json?.error ?? `Terjadi kesalahan (${res.status})`;
		throw new ApiError(message, res.status);
	}

	return json.data as T;
}

function getToken(): string | null {
	if (typeof window === 'undefined') return null;
	const raw = localStorage.getItem('training_app_auth') || sessionStorage.getItem('training_app_auth');
	if (!raw) return null;
	try {
		return JSON.parse(raw).token;
	} catch {
		return null;
	}
}

// === HISTORY API ===
export interface TrainingSession {
	id: number;
	title: string;
	code: string;
	is_active: boolean;
	created_at: string;
}

export async function getHistorySessions(page = 1, limit = 10, search = ''): Promise<any> {
	const token = getToken();
	let url = `/admin/history/sessions?page=${page}&limit=${limit}`;
	if (search) url += `&search=${encodeURIComponent(search)}`;
	return await apiRequest<any>(url, { token });
}

export async function getHistoryParticipantsBySession(sessionId: number): Promise<any[]> {
	const token = getToken();
	return await apiRequest<any[]>(`/admin/history/sessions/${sessionId}/participants`, { token });
}

// === CERTIFICATES API ===
export async function getAllCertificates(page = 1, limit = 10, search = '', roomType = ''): Promise<any> {
	const token = getToken();
	let url = `/admin/certificates?page=${page}&limit=${limit}`;
	if (search) url += `&search=${encodeURIComponent(search)}`;
	if (roomType) url += `&room_type=${encodeURIComponent(roomType)}`;
	return await apiRequest<any>(url, { token });
}

// === AUDIT LOGS API ===
export async function getAuditLogs(page = 1, limit = 15, search = '', action = '', filterType = ''): Promise<any> {
	const token = getToken();
	let url = `/admin/audit-logs?page=${page}&limit=${limit}`;
	if (search) url += `&search=${encodeURIComponent(search)}`;
	if (action) url += `&action=${encodeURIComponent(action)}`;
	if (filterType) url += `&type=${encodeURIComponent(filterType)}`;
	return await apiRequest<any>(url, { token });
}
