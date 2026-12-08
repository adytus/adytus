import { mount as mountApp, unmount } from 'svelte';
import type { Readable } from 'svelte/store';
import Backoffice from './Backoffice.svelte';

export type ConsoleProps = {
	location: Readable<URL>;
	email: string;
	billingDisabled: boolean;
	navigate: (href: string, options?: { noScroll?: boolean; keepFocus?: boolean; replaceState?: boolean }) => Promise<void>;
	checkAccess: () => void;
};

export function mount(target: HTMLElement, props: ConsoleProps): () => void {
	const app = mountApp(Backoffice, { target, props });
	return () => void unmount(app);
}
