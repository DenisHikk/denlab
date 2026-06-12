export function isHabrArticle(url: string): boolean {
	const pattern = /habr\.com\/(ru|en)\/(post|articles|(?:companies\/[\w-]+\/articles))\/\d+/;
	return pattern.test(url);
}
