export interface MarkdownHabr {
	title: string,
	content: string
}

export async function apiGetMarkdownFromLink(url: string): Promise<MarkdownHabr> {
	const controller = new AbortController();
	const timeout = setTimeout(() => controller.abort(), 25000);

	let resp: Response;
	try {
		resp = await fetch('/api/converter', {
			method: 'POST',
			body: JSON.stringify({ url }),
			headers: {
				'Content-type': 'application/json'
			},
			signal: controller.signal,
		});
	} catch (err) {
		if (err instanceof DOMException && err.name === 'AbortError') {
			throw new Error('Превышено время ожидания ответа сервера');
		}
		throw err;
	} finally {
		clearTimeout(timeout);
	}

	if (!resp.ok) {
		const text = await resp.text().catch(() => '');
		throw new Error(text || `HTTP error!, Status: ${resp.status}`);
	}

	const json = await resp.json();
	const respData: MarkdownHabr = {
		title: json.data.title,
		content: json.data.content,
	}
	return respData;
}
