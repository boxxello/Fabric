import { json } from '@sveltejs/kit';
import { env } from '$env/dynamic/private';

export function getBackendBaseUrl(runtimeEnv: Record<string, string | undefined> = env) {
	return runtimeEnv.FABRIC_BASE_URL || 'http://localhost:8080';
}

function buildPostRequest(request: Request, signal: AbortSignal, body: string) {
	return {
		method: 'POST',
		headers: {
			'Content-Type': request.headers.get('content-type') || 'application/json'
		},
		body,
		signal
	};
}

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
		const backend = getBackendBaseUrl();

		const resp = await fetch(
			`${backend}${backendPath}`,
			buildPostRequest(request, controller.signal, JSON.stringify(body))
		);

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

export async function proxyStreamToBackend(
	request: Request,
	backendPath: string,
	timeoutMs: number,
): Promise<Response> {
	let timeout: ReturnType<typeof setTimeout> | undefined;
	try {
		const body = await request.text();
		const controller = new AbortController();
		timeout = setTimeout(() => controller.abort(), timeoutMs);
		const backend = getBackendBaseUrl();

		const resp = await fetch(
			`${backend}${backendPath}`,
			buildPostRequest(request, controller.signal, body)
		);

		const contentType = resp.headers.get('content-type') || '';
		if (!resp.ok) {
			if (contentType.includes('application/json')) {
				const data: unknown = await resp.json();
				return json(data, { status: resp.status });
			}

			const text = await resp.text().catch(() => '');
			return new Response(text, {
				status: resp.status,
				headers: {
					'Content-Type': contentType || 'text/plain'
				}
			});
		}

		if (!contentType.includes('text/event-stream')) {
			const text = await resp.text().catch(() => '');
			return json(
				{ error: `Unexpected backend response (${resp.status}): ${text.substring(0, 200)}` },
				{ status: 502 }
			);
		}

		if (!resp.body) {
			return json({ error: 'Backend returned no stream body' }, { status: 502 });
		}

		return new Response(resp.body, {
			status: resp.status,
			headers: {
				'Content-Type': contentType,
				'Cache-Control': resp.headers.get('cache-control') || 'no-cache',
				Connection: resp.headers.get('connection') || 'keep-alive'
			}
		});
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
