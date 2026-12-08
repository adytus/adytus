export const root = '/backoffice';
export const pageSize = 25;

export function href(path = '', query?: URLSearchParams) {
	const search = query?.toString();
	return root + path + (search ? '?' + search : '');
}

export function withQuery(query: URLSearchParams, changes: Record<string, string | number | null>) {
	const updated = new URLSearchParams(query);
	for (const [key, value] of Object.entries(changes)) {
		if (value === null || value === '') updated.delete(key);
		else updated.set(key, String(value));
	}
	return updated;
}

export function period(query: URLSearchParams) {
	const days = Number(query.get('days'));
	return days === 7 || days === 90 ? days : 30;
}

export function pageNumber(query: URLSearchParams) {
	const page = Number(query.get('page'));
	return Number.isInteger(page) && page >= 1 && page <= 1_000_000 ? page : 1;
}

export function usageQuery(query: URLSearchParams) {
	return withQuery(new URLSearchParams(), {
		days: period(query), page: pageNumber(query), as_of: query.get('as_of')
	});
}

export function accountHref(id: string, directory = new URLSearchParams()) {
	const query = new URLSearchParams();
	if (directory.size) query.set('from', directory.toString());
	if (directory.has('days')) query.set('days', String(period(directory)));
	if (directory.has('as_of')) query.set('as_of', directory.get('as_of')!);
	return href('/users/' + id, query);
}

export const count = new Intl.NumberFormat().format;
export const usd = (micros: number) =>
	new Intl.NumberFormat('en-US', {
		style: 'currency', currency: 'USD', maximumFractionDigits: micros !== 0 && Math.abs(micros) < 10_000 ? 6 : 2
	}).format(micros / 1_000_000);
export const utcDate = (date: string) => new Intl.DateTimeFormat(undefined, {
	month: 'short', day: 'numeric', year: 'numeric', timeZone: 'UTC'
}).format(new Date(date));
export const utcTime = (date: string) => new Intl.DateTimeFormat(undefined, {
	month: 'short', day: 'numeric', year: 'numeric', hour: '2-digit', minute: '2-digit', timeZone: 'UTC'
}).format(new Date(date));
