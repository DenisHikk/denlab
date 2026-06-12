export interface MarkdownHabr {
	title: string,
	content: string
}

export async function apiGetMarkdownFromLink(url: string): Promise<MarkdownHabr> {
	const resp = await fetch('/api/converter', {
		method: 'POST',
		body: JSON.stringify({ url }),
		headers: {
			'Content-type': 'application/json'
		}
	});

	if (!resp.ok) {
		throw new Error(`HTTP error!, Status: ${resp.status}`)
	}

	const json = await resp.json();
	const respData: MarkdownHabr = {
		title: json.data.title,
		content: json.data.content,
	}
	return respData;
}
