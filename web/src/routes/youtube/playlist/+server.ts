import type { RequestHandler } from './$types';
import { proxyToBackend } from '$lib/server/proxy';

export const POST: RequestHandler = async ({ request }) => {
	return proxyToBackend(request, '/youtube/playlist', 30000);
};
