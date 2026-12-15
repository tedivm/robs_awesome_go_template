// Minimal API helper for the embedded SPA. The generated OpenAPI types live in
// src/lib/api/schema.d.ts and can be referenced with JSDoc as the API grows.

export function buildUrl(path, params = {}) {
	const url = new URL(path, window.location.origin);
	for (const [key, value] of Object.entries(params)) {
		if (value !== undefined && value !== null) {
			url.searchParams.set(key, String(value));
		}
	}
	return url.toString();
}

export async function apiFetch(path, options = {}) {
	const headers = new Headers(options.headers || {});
	if (options.body !== undefined && !headers.has('Content-Type')) {
		headers.set('Content-Type', 'application/json');
	}
	if (options.body !== undefined && typeof options.body !== 'string') {
		options = { ...options, body: JSON.stringify(options.body) };
	}
	const response = await fetch(path, { ...options, headers });
	if (!response.ok) {
		let detail = response.statusText;
		const contentType = response.headers.get('Content-Type') || '';
		if (contentType.includes('json')) {
			const problem = await response.json().catch(() => null);
			detail = problem?.detail || problem?.title || detail;
		}
		const error = new Error(detail);
		error.status = response.status;
		throw error;
	}
	if (response.status === 204) return null;
	const contentType = response.headers.get('Content-Type') || '';
	if (contentType.includes('json')) return response.json();
	return response.text();
}
