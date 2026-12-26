export interface Project {
	name: string
	description: string
	url: string
	source: 'github' | 'forgejo'
	language: string
	tags: string[]
	stars: number
	status: 'active' | 'archived' | 'wip'
	featured: boolean
	updated_at: string
	cover: string[]
}

export interface PostSummary {
	slug: string
	title: string
	description: string
	date: string
	tags: string[]
	reading_time: number
}

export interface Post extends PostSummary {
	content: string
}

interface ApiResponse<T> {
	status: string
	data: T
	error?: string
}

export class ApiError extends Error {
	status: number

	constructor(status: number, message: string) {
		super(message)
		this.name = 'ApiError'
		this.status = status
	}
}

async function request<T>(path: string): Promise<T> {
	const resp = await fetch(path, {
		headers: { Accept: 'application/json' },
	})
	if (!resp.ok) {
		let message = `HTTP error: ${resp.status}`
		try {
			const body = (await resp.json()) as ApiResponse<unknown>
			if (body.error) message = body.error
		} catch {
			// Ignore non-JSON error bodies.
		}
		throw new ApiError(resp.status, message)
	}
	const body = (await resp.json()) as ApiResponse<T>
	return body.data
}

export function getProjects(): Promise<Project[]> {
	return request<Project[]>('/api/projects')
}

export function getPosts(): Promise<PostSummary[]> {
	return request<PostSummary[]>('/api/posts')
}

export function getPost(slug: string): Promise<Post> {
	return request<Post>(`/api/posts/${encodeURIComponent(slug)}`)
}
