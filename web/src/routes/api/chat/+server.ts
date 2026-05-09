import type { RequestHandler } from './$types';
import { proxyStreamToBackend } from '$lib/server/proxy';

export const POST: RequestHandler = async ({ request }) => {
	return proxyStreamToBackend(request, '/api/chat', 900000);
};
