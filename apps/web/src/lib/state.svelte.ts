import { compareDesc } from 'date-fns';
import {
	api,
	type Balance,
	type Chat,
	type Model,
	type User,
	type Attachment,
	type OrgSummary,
	type TemplateItem
} from './api.ts';

// The API sends local-offset times and the browser writes UTC ones, so chats
// are ordered by the instant, not the string.
const newestFirst = (chats: Chat[]) =>
	chats.sort((a, b) => compareDesc(new Date(a.updated_at), new Date(b.updated_at)));

// One shared store for the signed-in shell. Pages mutate it after API calls
// so the rail and fare card stay current without refetching everything.
class AppState {
	user = $state<User | null>(null);
	privileges = $state<string[]>([]);
	balance = $state<Balance | null>(null);
	chats = $state<Chat[]>([]);
	models = $state<Model[]>([]);
	defaultModel = $state('');
	// The only model offered when the backoffice turned single model mode
	// on; '' otherwise.
	singleModel = $state('');
	// Whether the Add tokens dialog is open.
	topUp = $state(false);
	// Bumped by New chat, so a click while already on a new chat starts over
	// instead of keeping its draft and attachments.
	newChat = $state(0);
	// Release ID permanently dismissed by the user across sessions.
	dismissedReleaseID = $state('');
	closedReleaseID = $state('');
	releasePreferencesLoaded = $state(false);
	// Non-fatal workspace load error after /api/me succeeded.
	workspaceError = $state('');
	// Billing mode from /api/me: 'prepaid' (default) or 'disabled' (local self-host).
	billingMode = $state<'prepaid' | 'disabled'>('prepaid');
	billingMethods = $state<string[]>([]);
	// Active workspace: null = Personal vault, or an organization ID.
	orgs = $state<OrgSummary[]>([]);
	activeOrgID = $state<string | null>(null);
	templates = $state<TemplateItem[]>([]);
	selectedTemplateID = $state<string | null>(null);

	get billingDisabled() {
		return this.billingMode === 'disabled';
	}

	get activeOrg() {
		return this.orgs.find((o) => o.id === this.activeOrgID) ?? null;
	}

	can(privilege: string) {
		return this.privileges.includes(privilege);
	}

	model(id: string) {
		return this.models.find((m) => m.id === id);
	}

	async load() {
		this.workspaceError = '';
		// Resolve session first so unauthenticated visits route cleanly to
		// /login without firing parallel protected calls that abort each other.
		const { user, privileges, billing } = await api.me();
		this.user = user;
		this.privileges = privileges;
		this.billingMode = billing?.mode ?? 'prepaid';
		this.billingMethods = billing?.methods ?? [];
		await this.loadWorkspace();
	}

	async loadWorkspace() {
		this.workspaceError = '';
		const preferences = api.settings().then(
			(settings) => {
				this.dismissedReleaseID = settings.dismissed_release_id ?? '';
				this.releasePreferencesLoaded = true;
			},
			() => {}
		);
		try {
			const [balRes, { chats }, models, orgsRes] = await Promise.all([
				this.billingDisabled ? Promise.resolve(null) : api.balance(),
				api.chats(),
				api.models(),
				api.orgs().catch(() => ({ orgs: [] as OrgSummary[] }))
			]);
			this.balance = balRes?.balance ?? null;
			this.chats = newestFirst(chats);
			this.models = models.models;
			this.defaultModel = models.default;
			this.singleModel = models.single;
			this.orgs = orgsRes.orgs;
			if (this.activeOrgID && !this.orgs.some((o) => o.id === this.activeOrgID)) {
				this.activeOrgID = null;
			}
			await this.refreshTemplates();
		} catch (err) {
			this.workspaceError = err instanceof Error ? err.message : 'Could not load workspace data.';
		}
		await preferences;
	}

	async refreshOrgs() {
		this.orgs = (await api.orgs()).orgs;
		if (this.activeOrgID && !this.orgs.some((o) => o.id === this.activeOrgID)) {
			this.activeOrgID = null;
		}
	}

	async refreshTemplates() {
		try {
			this.templates = (await api.templates(this.activeOrgID)).templates;
			if (this.selectedTemplateID && !this.templates.some((t) => t.id === this.selectedTemplateID)) {
				this.selectedTemplateID = null;
			}
		} catch {
			this.templates = [];
		}
	}

	async selectWorkspace(orgID: string | null) {
		this.activeOrgID = orgID;
		this.selectedTemplateID = null;
		await this.refreshTemplates();
	}

	openTopUp() {
		if (!this.billingDisabled) this.topUp = true;
	}

	closeTopUp() {
		this.topUp = false;
	}

	async refreshBalance() {
		if (this.billingDisabled) return;
		this.balance = (await api.balance()).balance;
	}

	upsertChat(chat: Chat) {
		const rest = this.chats.filter((c) => c.id !== chat.id);
		this.chats = newestFirst([chat, ...rest]);
	}

	removeChat(id: string) {
		this.chats = this.chats.filter((c) => c.id !== id);
	}

	clear() {
		this.user = null;
		this.privileges = [];
		this.balance = null;
		this.chats = [];
		this.topUp = false;
		this.dismissedReleaseID = '';
		this.closedReleaseID = '';
		this.releasePreferencesLoaded = false;
		this.workspaceError = '';
		this.orgs = [];
		this.activeOrgID = null;
		this.templates = [];
		this.selectedTemplateID = null;
	}
}

export const app = new AppState();

// A message typed on the blank chat screen, handed to the chat page after
// the chat is created so the send survives the navigation.
export type Pending = { chatID: string; content: string; files: Attachment[] };
export const handoff: { pending: Pending | null } = { pending: null };
