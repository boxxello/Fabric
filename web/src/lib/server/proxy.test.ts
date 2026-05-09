import { afterEach, describe, expect, it, vi } from 'vitest';

describe('stream proxy', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('resolves backend base url from runtime server env', async () => {
		const mod = await import('./proxy');

		expect(typeof mod.getBackendBaseUrl).toBe('function');
		if (typeof mod.getBackendBaseUrl !== 'function') {
			return;
		}

		expect(mod.getBackendBaseUrl({ FABRIC_BASE_URL: 'http://api:8080' })).toBe('http://api:8080');
		expect(mod.getBackendBaseUrl({})).toBe('http://localhost:8080');
	});

	it('proxies successful SSE responses from the backend', async () => {
		const mod = await import('./proxy');

		expect(typeof mod.proxyStreamToBackend).toBe('function');
		if (typeof mod.proxyStreamToBackend !== 'function') {
			return;
		}

		const upstreamBody = 'data: {"type":"content","content":"hello"}\n\n';
		vi.stubGlobal(
			'fetch',
			vi.fn().mockResolvedValue(
				new Response(upstreamBody, {
					status: 200,
					headers: {
						'Content-Type': 'text/event-stream',
						'Cache-Control': 'no-cache',
						Connection: 'keep-alive'
					}
				})
			)
		);

		const request = new Request('http://localhost/api/chat', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ prompts: [{ userInput: 'hello' }] })
		});

		const response = await mod.proxyStreamToBackend(request, '/api/chat', 1000);

		expect(response.status).toBe(200);
		expect(response.headers.get('content-type')).toContain('text/event-stream');
		expect(await response.text()).toBe(upstreamBody);
	});
});
