import { json } from '@sveltejs/kit';

const BACKEND = process.env.FABRIC_BASE_URL || 'http://localhost:8080';

/**
 * Proxies a POST request to the Go backend.
 *
 * Error responses are distinguished by cause:
 *   - 504 Gateway Timeout: backend did not respond within timeoutMs
 *   - 502 Bad Gateway: backend is unreachable or returned an unexpected payload
 *   - Upstream status: forwarded transparently if backend responded with JSON
 */
export async function proxyToBackend(
	request: Request,
	backendPath: string,
	timeoutMs: number,
): Promise<Response> {
	let timeout: ReturnType<typeof setTimeout> | undefined;
	try {
		const body = await request.json();
		const controller = new AbortController();
		timeout = setTimeout(() => controller.abort(), timeoutMs);

		const resp = await fetch(`${BACKEND}${backendPath}`, {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(body),
			signal: controller.signal,
		});

		const contentType = resp.headers.get('content-type') || '';
		if (!contentType.includes('application/json')) {
			const text = await resp.text().catch(() => '');
			return json(
				{ error: `Unexpected backend response (${resp.status}): ${text.substring(0, 200)}` },
				{ status: 502 },
			);
		}

		const data: unknown = await resp.json();
		return json(data, { status: resp.status });
	} catch (err) {
		if (err instanceof DOMException && err.name === 'AbortError') {
			return json({ error: `Backend timed out after ${timeoutMs}ms` }, { status: 504 });
		}
		if (err instanceof TypeError && err.message.includes('fetch')) {
			return json({ error: 'Backend unreachable' }, { status: 502 });
		}
		const message = err instanceof Error ? err.message : 'Backend unavailable';
		return json({ error: message }, { status: 502 });
	} finally {
		if (timeout) clearTimeout(timeout);
	}
}
