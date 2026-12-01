export const themes = {
	system: 'System',
	light: 'Light',
	dark: 'Dark',
	oled: 'OLED',
	sepia: 'Sepia',
	midnight: 'Midnight',
	nearby: 'Nearby',
	'nearby-oled': 'Nearby OLED'
} as const;

export type Theme = keyof typeof themes;

// app.html reads the same key before the app loads.
const storageKey = 'adytus-theme';
const browser = typeof window !== 'undefined';
const darkPreference = browser ? window.matchMedia('(prefers-color-scheme: dark)') : undefined;

function parseTheme(value: string | null | undefined): Theme {
	return value && Object.hasOwn(themes, value) ? (value as Theme) : 'light';
}

let selected = $state(parseTheme(browser ? document.documentElement.dataset.theme : undefined));

function applyTheme() {
	const root = document.documentElement;
	root.dataset.theme = selected;
	// Streamdown uses this class for syntax highlighting and diagrams.
	const dark =
		selected === 'dark' ||
		selected === 'oled' ||
		selected === 'midnight' ||
		selected === 'nearby-oled' ||
		(selected === 'system' && darkPreference?.matches === true);
	root.classList.toggle('dark', dark);
}

export const appearance = {
	get theme() {
		return selected;
	},
	select(theme: Theme) {
		selected = theme;
		applyTheme();
		try {
			localStorage.setItem(storageKey, theme);
		} catch {
			// The choice still applies for this session when storage is unavailable.
		}
	}
};

export function initTheme() {
	function syncTheme(event: StorageEvent) {
		if (event.storageArea !== localStorage || (event.key !== storageKey && event.key !== null)) return;
		selected = parseTheme(event.newValue);
		applyTheme();
	}

	applyTheme();
	darkPreference?.addEventListener('change', applyTheme);
	window.addEventListener('storage', syncTheme);
	return () => {
		darkPreference?.removeEventListener('change', applyTheme);
		window.removeEventListener('storage', syncTheme);
	};
}
