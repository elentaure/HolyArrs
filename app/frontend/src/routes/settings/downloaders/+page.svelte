<script lang="ts">
	import { FromPlugin } from '#lib/plugins/index.ts';
	import { editForm, withoutEditing } from '#lib/ui/edit-in-place.ts';
	import { ask } from '#lib/ui/ask.svelte.ts';
	import { serverWords } from '#lib/core/i18n/server-words.ts';
	import { t } from '#lib/core/i18n/i18n.svelte.ts';
	import { SkSettings } from '#lib/ui/sk/index.ts';
	import Field from '#lib/ui/Field.svelte';
	import SegmentedControl from '#lib/ui/SegmentedControl.svelte';
	import TagInput from '#lib/ui/TagInput.svelte';
	import { forgetTags } from '#lib/ui/tags.ts';
	import SettingsCard from '#lib/ui/SettingsCard.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Button from '#lib/ui/Button.svelte';
	import SaveBar from '#lib/ui/SaveBar.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadError from '#lib/ui/LoadError.svelte';
	import TestTag from '#lib/ui/TestTag.svelte';
	import ConnectHelp from '#lib/ui/ConnectHelp.svelte';
	import { AppTiles, FailedNothingField, KindCategories, ImportedCategories, MissingCategory, emptyForm, samePathPair, formBody, formFrom, testBody, healthLabel, healthTone, kindWords, pendingAttempts, seedingFields, deadRuleOn, type DownloaderAttempt, type DownloaderForm, type DownloaderHealth, type DownloaderSettings, type DownloaderView } from '#lib/downloads/index.ts';
	import { onMount } from 'svelte';
	import { api } from '#lib/core/api.ts';
	import { fetchSabKey } from '#lib/downloads/index.ts';
	import { recheckSettingsStatus } from '#lib/alerts/index.ts';
	import { plainMessage as message } from '#lib/core/settings.ts';
	import { ago } from '#lib/core/format.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { live } from '#lib/core/live.svelte.ts';

	let list = $state<DownloaderView[]>([]);
	let loaded = $state(false);
	let listOk = $state(false);
	let error = $state('');

	let editing = $state<DownloaderView | null>(null);
	let isNew = $state(false);
	let form = $state<DownloaderForm>(emptyForm());
	// A new Downloader shows only the app tiles until one is picked.
	let kindChosen = $state(false);
	let busy = $state(false);
	let formError = $state('');
	let testing = $state(0);
	let results = $state<Record<number, { ok: boolean; text: string; category?: string; can_make?: boolean; make_off?: boolean }>>({});
	let attempts = $state<Record<number, DownloaderAttempt[]>>({});
	let attemptErrors = $state<Record<number, string>>({});
	let abandoning = $state(0);

	let settings = $state<DownloaderSettings>({
		stalled_after_hours: 6,
		stalled_act_hours: 24,
		remove_failed: true,
		fail_dangerous: true,
		replace_vanished: true,
		grab_spacing_seconds: 2,
		try_next_downloader: true,
		remove_delete_files: true,
		remove_turn_down: false,
		remove_search_again: true,
		downloads_auto_add: false,
		downloads_sab_outside: true
	});
	// The dead torrent rule shows its numbers only while on; off saves zeros.
	// Kept open while on, so typing a 0 into one box does not hide the boxes mid-edit.
	let deadOpen = $state(false);
	const deadOn = $derived(deadOpen || deadRuleOn(settings));
	function setDead(on: boolean) {
		deadOpen = on;
		settings.dead_metadata_minutes = on ? 30 : 0;
		settings.crawl_kbps = on ? 10 : 0;
		settings.crawl_hours = on ? 6 : 0;
	}
	let setBusy = $state(false);
	let saved = $state('');
	const dirty = $derived(!!saved && JSON.stringify(settings) !== saved);
	let setError = $state('');
	let setLoadError = $state('');
	let setLoading = $state(false);

	async function loadSettings() {
		setLoading = true;
		setLoadError = '';
		try {
			const s = await api.get<DownloaderSettings>('/settings/downloaders');
			settings = s;
			saved = JSON.stringify(s);
		} catch (e) {
			setLoadError = message(e);
		} finally {
			setLoading = false;
		}
	}

	async function load() {
		try {
			const next = (await api.get<{ downloaders: DownloaderView[] }>('/downloaders')).downloaders;
			list = next;
			listOk = true;
			error = '';
			// Show the list now; uncertain sends fill in when they arrive.
			loaded = true;
			await Promise.all(next.map(loadAttempts));
		} catch (e) {
			error = message(e);
		} finally {
			loaded = true;
		}
	}

	async function loadAttempts(d: DownloaderView) {
		try {
			attempts[d.id] = (await api.get<{ attempts: DownloaderAttempt[] }>(`/downloaders/${d.id}/attempts`)).attempts;
			attemptErrors[d.id] = '';
		} catch (err) {
			attemptErrors[d.id] = message(err);
		}
	}
	onMount(() => {
		void load();
		void loadSettings();
		const off = live.on('downloader', () => load());
		return off;
	});

	function startAdd() {
		isNew = true;
		editing = { id: 0, name: '' } as DownloaderView;
		form = emptyForm();
		formError = '';
		kindChosen = false;
	}
	// HOLYARRS_READONLY_DOWNLOADERS keeps a Downloader read only; its switch shows locked.
	const writableLocked = $derived(!isNew && !!editing?.writable_locked);
	function startChange(d: DownloaderView) {
		isNew = false;
		editing = d;
		form = formFrom(d);
		qbitWay = d.username ? 'login' : 'key';
		formError = '';
	}
	// qBittorrent signs in with an API key (5.2 or newer) or a user name and password.
	let qbitWay = $state<'key' | 'login'>('key');
	function pickWay(w: 'key' | 'login') {
		qbitWay = w;
		form.secret = '';
		if (w === 'key') form.username = '';
	}
	const kindGroups = $derived([
		{ id: 'torrents', title: t('settings.downloaders.torrentsHead'), tiles: [
			{ value: 'builtin' as const, name: 'Built-in', badge: 'BT', hue: 160, hint: t('settings.downloaders.builtinTileHint') },
			{ value: 'qbittorrent' as const, name: 'qBittorrent', badge: 'qB', hue: 210, hint: t('settings.downloaders.mostUsed') },
			{ value: 'transmission' as const, name: 'Transmission', badge: 'Tr', hue: 0 },
			{ value: 'deluge' as const, name: 'Deluge', badge: 'De', hue: 195 },
			{ value: 'rtorrent' as const, name: 'rTorrent', badge: 'rT', hue: 270 },
			{ value: 'aria2' as const, name: 'aria2', badge: 'a2', hue: 30 }
		] },
		{ id: 'usenet', title: t('settings.downloaders.usenetHead'), tiles: [
			{ value: 'sabnzbd' as const, name: 'SABnzbd', badge: 'SB', hue: 45, hint: t('settings.downloaders.mostUsed') },
			{ value: 'nzbget' as const, name: 'NZBGet', badge: 'NG', hue: 140 }
		] }
	]);

	function pickKind(k: DownloaderForm['kind']) {
		const fresh = emptyForm(k);
		const keepUrl = k !== 'builtin' && form.kind !== 'builtin' && form.url !== 'http://' && form.url !== '';
		form = { ...fresh, url: keepUrl ? form.url : fresh.url, allow_local_network: form.allow_local_network, writable: form.writable };
		qbitWay = 'key';
		kindChosen = true;
	}

	function hasUsername(kind: DownloaderForm['kind']): boolean {
		return kind === 'transmission' || kind === 'nzbget' || kind === 'rtorrent' || (kind === 'qbittorrent' && qbitWay === 'login');
	}

	const placeholders: Partial<Record<DownloaderForm['kind'], string>> = {
		builtin: '/downloads', sabnzbd: 'http://192.168.1.10:8080', transmission: 'http://192.168.1.10:9091',
		nzbget: 'http://192.168.1.10:6789', deluge: 'http://192.168.1.10:8112', rtorrent: 'http://192.168.1.10:8000/RPC2', aria2: 'http://192.168.1.10:6800/jsonrpc'
	};
	const addressPlaceholder = (kind: DownloaderForm['kind']) => placeholders[kind] ?? 'http://192.168.1.10:8090';
	const catKeys: Partial<Record<DownloaderForm['kind'], string>> = {
		builtin: 'catBuiltin', sabnzbd: 'catSab', transmission: 'catTransmission', deluge: 'catDeluge', rtorrent: 'catRtorrent', aria2: 'catAria2', nzbget: 'catNzbget'
	};
	const categoryHint = (kind: DownloaderForm['kind']) => t(`settings.downloaders.${catKeys[kind] ?? 'catQbit'}`);

	async function save(e?: SubmitEvent) {
		e?.preventDefault();
		busy = true;
		formError = '';
		try {
			const body = formBody(form);
			const saved = isNew ? await api.post<DownloaderView>('/downloaders', body) : await api.put<DownloaderView>(`/downloaders/${editing!.id}`, body);
			toasts.push(t('settings.downloaders.saved', { name: saved.name }), 'ok');
			forgetTags();
			editing = null;
			await load();
			await test(saved);
		} catch (err) {
			formError = message(err);
		} finally {
			busy = false;
		}
	}

	// typed: the Change form's values, tested without saving them.
	async function test(d: DownloaderView, typed?: Record<string, unknown>) {
		testing = d.id;
		try {
			const r = await api.post<{ ok: boolean; text: string; health: DownloaderHealth; category?: string; can_make?: boolean; make_off?: boolean }>(`/downloaders/${d.id}/test`, typed);
			results[d.id] = { ok: r.ok, text: r.text, category: r.category, can_make: r.can_make, make_off: r.make_off };
		} catch (err) {
			results[d.id] = { ok: false, text: message(err) };
		} finally {
			testing = 0;
			await load();
			// A test that works clears its warning and the menu dot at once.
			void recheckSettingsStatus('downloader');
		}
	}

	async function setPaused(d: DownloaderView, paused: boolean) {
		try {
			await api.post(`/downloaders/${d.id}/${paused ? 'pause' : 'resume'}`);
			await load();
		} catch (err) {
			toasts.push(paused ? t('settings.downloaders.couldntPause') : t('settings.downloaders.couldntResume'), 'fail', { body: message(err) });
		}
	}

	async function remove(d: DownloaderView) {
		if (!(await ask(t('settings.downloaders.confirmRemove', { name: d.name }), { yes: t('ui.ask.remove'), danger: true }))) return;
		try {
			await api.del(`/downloaders/${d.id}`);
			await load();
			void recheckSettingsStatus('downloader');
		} catch (err) {
			toasts.push(t('settings.downloaders.removeFailed'), 'fail', { body: message(err) });
		}
	}

	async function abandonAttempt(d: DownloaderView, attempt: DownloaderAttempt) {
		if (
			!(await ask(
				t('settings.downloaders.confirmAbandon', { release: attempt.release_id, slot: attempt.slot_id, name: d.name, app: kindWords[d.kind] })
			, { yes: t('ui.ask.stop') }))
		)
			return;
		abandoning = attempt.id;
		try {
			await api.post(`/downloaders/${d.id}/attempts/${attempt.id}/abandon`);
			toasts.push(t('settings.downloaders.abandoned'), 'ok', { body: t('settings.downloaders.checkFirst') });
			await loadAttempts(d);
		} catch (err) {
			toasts.push(t('settings.downloaders.abandonFailed'), 'fail', { body: message(err) });
		} finally {
			abandoning = 0;
		}
	}

	async function saveSettings(e: SubmitEvent) {
		e.preventDefault();
		setError = '';
		const body = {
			...settings,
			stalled_after_hours: Number(settings.stalled_after_hours),
			stalled_act_hours: Number(settings.stalled_act_hours),
			grab_spacing_seconds: Number(settings.grab_spacing_seconds),
			dead_metadata_minutes: Number(settings.dead_metadata_minutes) || 0,
			crawl_kbps: Number(settings.crawl_kbps) || 0,
			crawl_hours: Number(settings.crawl_hours) || 0
		};
		if (body.stalled_act_hours < body.stalled_after_hours) {
			setError = t('settings.downloaders.actSooner');
			return;
		}
		setBusy = true;
		try {
			settings = await api.put<DownloaderSettings>('/settings/downloaders', body);
			saved = JSON.stringify(settings);
			toasts.push(t('settings.downloaders.settingsSaved'), 'ok');
		} catch (err) {
			setError = message(err);
		} finally {
			setBusy = false;
		}
	}
	/** Keeps the address short: host and port, no scheme. */
	function hostOf(url: string): string {
		try {
			return new URL(url).host || url;
		} catch {
			return url;
		}
	}
	// SABnzbd: Fetch key reads it from SABnzbd's General settings page (works when SABnzbd has no login).
	let fetching = $state(false), keyNote = $state(''), sabPass = $state('');
	let sabUser = $state<string | null>(null);
	async function sabFetch() {
		fetching = true;
		const r = await fetchSabKey(form.url, form.allow_local_network, sabUser, sabPass);
		if (r.key) (form.secret = r.key), (sabUser = null), (sabPass = '');
		else if (r.needLogin) sabUser ??= '';
		keyNote = { keyFetched: t('settings.downloaders.keyFetched'), keyNeedsLogin: t('settings.downloaders.keyNeedsLogin'), keyWrongLogin: t('settings.downloaders.keyWrongLogin'), keyNotFound: t('settings.downloaders.keyNotFound') }[r.note];
		fetching = false;
	}
</script>

<svelte:head><title>{t('settings.downloaders.title')} · HolyArrs</title></svelte:head>

<PageHeader title={t('settings.downloaders.title')}>
	{#snippet actions()}
		{#if !editing && list.length}<Button icon="plus" variant="primary" type="button" onclick={startAdd}>{t('settings.downloaders.add')}</Button>{/if}
	{/snippet}
</PageHeader>

<p class="small muted lead" id="downloaders-card" tabindex="-1">
	{t('settings.downloaders.lead')}
</p>
{#if !editing}<FromPlugin kind="downloader" taken={list.map((d) => d.url)} onadded={load} />{/if}

{#snippet moreFields()}
<div class="two">
	{#if form.kind !== 'plugin'}<Field id="dl-cat" label={t('settings.downloaders.category')}>
		<input id="dl-cat" class="input" bind:value={form.category} maxlength="64" required />
		<span class="hint">{categoryHint(form.kind)} {t('settings.downloaders.onlyFollows')}</span>
	</Field>{/if}
	<Field id="dl-prio" label={t('settings.downloaders.priority')} hint={t('settings.downloaders.priorityHint')}>
		<input id="dl-prio" class="input" type="number" min="1" max="50" bind:value={form.priority} />
	</Field>
</div>
{#if form.kind !== 'plugin'}<KindCategories id={isNew ? 0 : (editing?.id ?? 0)} main={form.category} bind:movies={form.category_movies} bind:shows={form.category_shows} bind:music={form.category_music} />{/if}
<Field id="dl-tags" label={t('settings.downloaders.tags')} hint={t('settings.downloaders.tagsHint')}>
	<TagInput id="dl-tags" bind:value={form.tags} describedby="dl-tags-hint" testid="dl-tags" />
</Field>
{#if form.kind === 'qbittorrent'}
	<ImportedCategories id={isNew ? 0 : (editing?.id ?? 0)} bind:form />
{/if}
{#if form.kind !== 'sabnzbd' && form.kind !== 'nzbget'}
	<label class="checkline">
		<input type="checkbox" bind:checked={form.own_only} data-testid="dl-own-only" />
		<span><b>{t('settings.downloaders.ownOnly')}</b><br /><span class="hint">{t('settings.downloaders.ownOnlyHint')}</span></span>
	</label>
{/if}
<details class="more" open={form.path_map.length > 0}>
	<summary>{t('settings.downloaders.folderNames')}</summary>
	<p class="hint">{t('settings.downloaders.folderNamesHint')}</p>
	{#each form.path_map as p, i (i)}
		<div class="two">
			<Field id="pm-theirs-{i}" label={t('settings.downloaders.theirPath')}>
				<input id="pm-theirs-{i}" class="input mono" bind:value={p.theirs} placeholder="/data/downloads" />
			</Field>
			<Field id="pm-ours-{i}" label={t('settings.downloaders.ourPath')}>
				<input id="pm-ours-{i}" class="input mono" bind:value={p.ours} placeholder="/downloads" />
			</Field>
		</div>
		<label class="checkline">
			<input type="checkbox" bind:checked={p.link} data-testid="pm-link-{i}" />
			<span><b>{t('settings.downloaders.linkPair')}</b><br /><span class="hint">{t('settings.downloaders.linkPairHint')}</span></span>
		</label>
		{#if samePathPair(p)}<p class="hint" data-testid="pm-same-{i}">{t('settings.downloaders.samePair')}</p>{/if}
	{/each}
	<Button variant="plain" type="button" style="margin-top: var(--s-3)" onclick={() => form.path_map.push({ theirs: '', ours: '' })}>{t('settings.downloaders.addPair')}</Button>
</details>
{/snippet}

{#if editing}
	<form class="sc-form" use:editForm={isNew ? null : editing.id} onsubmit={save} aria-label={isNew ? t('settings.downloaders.add') : t('settings.downloaders.change', { name: editing.name })}>
		<SettingsCard title={isNew ? t('settings.downloaders.add') : t('settings.downloaders.change', { name: editing.name })}>
			{#if isNew}
				<fieldset class="group" style="margin-bottom: var(--s-4)">
					<legend class="label">{t('settings.downloaders.whichApp')}</legend>
					<AppTiles name="kind" groups={kindGroups} value={kindChosen ? form.kind : undefined} onpick={pickKind} />
				</fieldset>
			{/if}
			{#if !isNew || kindChosen}
			<Field id="dl-name" label={t('settings.downloaders.name')} style="margin-top: var(--s-4)">
				<input id="dl-name" class="input" bind:value={form.name} maxlength="80" required />
			</Field>
			<Field id="dl-url" label={form.kind === 'builtin' ? t('settings.downloaders.saveFolder') : t('settings.downloaders.address')} hint={form.kind === 'builtin' ? t('settings.downloaders.saveFolderHint') : t('settings.downloaders.addressHint')}>
				<input id="dl-url" class="input mono" bind:value={form.url} autocomplete="off" spellcheck="false" required placeholder={addressPlaceholder(form.kind)} />
			</Field>
			{#if form.kind === 'qbittorrent'}
				<Field id="dl-qbit-way" label={t('settings.downloaders.signInWith')}><span data-testid="dl-qbit-way"><SegmentedControl label={t('settings.downloaders.signInWith')} value={qbitWay} onchange={(v: 'key' | 'login') => pickWay(v)} options={[{ value: 'key', label: t('settings.downloaders.apiKeyLabel') }, { value: 'login', label: t('settings.downloaders.userPass') }]} /></span></Field>
			{/if}
			{#if form.kind !== 'builtin'}
			{#if hasUsername(form.kind)}
				{@const qbit = form.kind === 'qbittorrent'}
				<div class="two">
					<Field id="dl-user" label={t('settings.downloaders.username')}>
						<input id="dl-user" class="input" bind:value={form.username} autocomplete="off" required={qbit} data-testid="dl-user" />
						<span class="hint">{qbit ? t('settings.downloaders.qbitUser') : t('settings.downloaders.leaveEmpty', { app: kindWords[form.kind] })}</span>
					</Field>
					<Field id="dl-secret" label={t('settings.downloaders.passwordLabel')}>
						<input id="dl-secret" class="input" type="password" bind:value={form.secret} autocomplete="new-password" required={qbit && isNew} data-testid="dl-secret" />
					</Field>
				</div>
			{:else}
				{@const key = form.kind === 'sabnzbd' || form.kind === 'qbittorrent'}
				<Field id="dl-secret" label={key ? t('settings.downloaders.apiKeyLabel') : form.kind === 'aria2' ? t('settings.downloaders.secretTokenLabel') : t('settings.downloaders.passwordLabel')}>
					<span class="keybox"><input id="dl-secret" class="input" class:mono={key} type="password" bind:value={form.secret} autocomplete="new-password" spellcheck="false" required={isNew && form.kind !== 'aria2' && form.kind !== 'qbittorrent'} data-testid="dl-secret" />{#if form.kind === 'sabnzbd' && /^https?:\/\/[^/]/.test(form.url.trim())}<span class="key-acts"><button type="button" class="key-fetch" onclick={sabFetch} disabled={fetching} aria-busy={fetching} data-testid="dl-key-fetch">{t('welcome.link.fetchKey')}</button><a class="key-get" href={form.url.trim().replace(/\/+$/, '') + '/config/general/'} target="_blank" rel="noopener noreferrer" data-testid="dl-key-page">{t('welcome.link.getKey')}<Icon name="arrowUpRight" size={14} /></a></span>{/if}</span>{#if sabUser !== null}<span class="sablogin"><input class="input" bind:value={sabUser} placeholder={t('settings.downloaders.sabUser')} aria-label={t('settings.downloaders.sabUser')} autocomplete="off" data-testid="dl-sab-user" /><input class="input" type="password" bind:value={sabPass} placeholder={t('settings.downloaders.sabPass')} aria-label={t('settings.downloaders.sabPass')} autocomplete="off" data-testid="dl-sab-pass" /></span>{/if}{#if keyNote}<span class="hint" role="status">{keyNote}</span>{/if}
					<span class="hint">{form.kind === 'sabnzbd' ? t('settings.downloaders.secretSab') : form.kind === 'qbittorrent' ? t('settings.downloaders.secretQbit') : form.kind === 'aria2' ? t('settings.downloaders.secretAria2') : t('settings.downloaders.secretDeluge')} {t('settings.downloaders.secretKept')}</span>
				</Field>
			{/if}
			{/if}
			{#if form.kind === 'builtin'}
				<p class="notice">{t('settings.downloaders.builtinNote')}</p>
			{:else if form.kind === 'deluge'}
				<p class="notice">{t('settings.downloaders.delugeNote')}</p>
			{:else if form.kind === 'rtorrent'}
				<p class="notice">{t('settings.downloaders.rtorrentNote')}</p>
			{:else if form.kind === 'aria2'}
				<p class="notice">{t('settings.downloaders.aria2Note')}</p>
			{/if}
			{#if form.kind === 'qbittorrent'}
				<details class="more"><summary>{t('settings.downloaders.moreOptions')}</summary>{@render moreFields()}</details>
			{:else}
				{@render moreFields()}
			{/if}
			<label class="checkline">
				<input type="checkbox" bind:checked={form.allow_local_network} />
				<span><b>{t('settings.downloaders.local')}</b><br /><span class="hint">{t('settings.downloaders.localHint')}</span></span>
			</label>
			<label class="checkline" class:off={writableLocked}>
				<input type="checkbox" bind:checked={form.writable} disabled={writableLocked} data-testid="dl-form-writable" />
				<span><b>{t('settings.downloaders.writable')}</b><br /><span class="hint">{writableLocked ? t('settings.downloaders.writableLocked') : t('settings.downloaders.writableOff')}</span></span>
			</label>
			{#if seedingFields(form.kind) !== 'none'}
				{@const goals = seedingFields(form.kind) === 'goals'}
				{@const app = kindWords[form.kind]}
				<fieldset class="defaults" data-testid="dl-after-seeding">
					<legend>{t('settings.downloaders.afterSeeding')}</legend>
					<label class="checkline" class:off={!form.writable}>
						<input type="checkbox" bind:checked={form.seed_remove} disabled={!form.writable} data-testid="dl-seed-remove" />
						<span><b>{t('settings.downloaders.seedRemove')}</b><br /><span class="hint">{!form.writable ? t('settings.downloaders.seedNeedsWritable') : goals ? t('settings.downloaders.seedRemoveHintGoal', { app }) : t('settings.downloaders.seedRemoveHint', { app })}</span></span>
					</label>
					{#if form.seed_remove && form.writable}
						<div class="dead">
							{#if goals}
								<div class="two">
									<Field id="dl-seed-ratio" label={t('settings.downloaders.seedRatio')} hint={t('settings.downloaders.seedRatioHint', { app })}>
										<input id="dl-seed-ratio" class="input" type="number" min="0" step="any" inputmode="decimal" bind:value={form.seed_ratio} />
									</Field>
									<Field id="dl-seed-hours" label={t('settings.downloaders.seedHours')} hint={t('settings.downloaders.seedHoursHint')}>
										<input id="dl-seed-hours" class="input" type="number" min="0" step="any" inputmode="decimal" bind:value={form.seed_hours} />
									</Field>
								</div>
							{/if}
							<label class="checkline">
								<input type="checkbox" bind:checked={form.seed_delete_files} data-testid="dl-seed-delete" />
								<span><b>{t('settings.downloaders.seedDelete')}</b><br /><span class="hint">{t('settings.downloaders.seedDeleteHint')}</span></span>
							</label>
						</div>
					{/if}
				</fieldset>
			{:else}
				<fieldset class="defaults" data-testid="dl-after-import">
					<legend>{t('settings.downloaders.afterImport')}</legend>
					<label class="checkline" class:off={!form.writable}>
						<input type="checkbox" bind:checked={form.clear_finished} disabled={!form.writable} data-testid="dl-clear-finished" />
						<span><b>{t('settings.downloaders.clearFinished')}</b><br /><span class="hint">{!form.writable ? t('settings.downloaders.seedNeedsWritable') : t('settings.downloaders.clearFinishedHint', { app: kindWords[form.kind] })}</span></span>
					</label>
				</fieldset>
			{/if}
			{/if}
			{#if formError}<p class="form-error" role="alert">{formError}</p>{/if}
			<div class="row" style="margin-top: var(--s-5)">
				{#if !isNew || kindChosen}<Button variant="primary" type="submit" disabled={busy || !form.name.trim() || !form.url.trim()} aria-busy={busy}>{t('settings.downloaders.save')}</Button>{/if}
				<Button variant="secondary" type="button" onclick={() => (editing = null)}>{t('settings.downloaders.cancel')}</Button>
				{#if !isNew && editing}{@const cur = editing}<Button variant="secondary" type="button" disabled={testing === cur.id} aria-busy={testing === cur.id} onclick={() => test(cur, testBody(form, cur))} data-testid="dl-form-test">{t('settings.downloaders.test')}</Button>{/if}
				{#if !isNew && editing && results[editing.id]}{@const r = results[editing.id]}<TestTag ok={r.ok} text={r.text} app={kindWords[editing.kind]} />{#if !r.ok}<span class="small bad-text">{r.text}</span>{/if}{/if}
			</div>
		</SettingsCard>
	</form>
{/if}

{#if !loaded}
	<SkSettings rows={1} />
{:else if error && !listOk}
	<LoadError hasData={false} message={error} onretry={() => { load(); if (setLoadError) loadSettings(); }} />
{:else if list.length === 0 && !editing}
	<EmptyState icon="downloader" title={t('settings.downloaders.none')} text={t('settings.downloaders.noneText')} action={{ label: t('settings.downloaders.add'), onclick: startAdd, icon: 'plus' }} />
{:else}
	{#if error}<LoadError hasData={true} message={error} onretry={load} />{/if}
	<ul class="fl">
		{#each withoutEditing(list, editing?.id) as d (d.id)}
			<li class="dl" data-testid="downloader" data-edit-row={d.id}>
				<div class="main" title={t('settings.downloaders.rowTitle', { host: hostOf(d.url), priority: d.priority, category: d.category })}>
					<span class="ic"><Icon name={d.protocol === 'usenet' ? 'usenet' : d.protocol === 'torrent' ? 'torrent' : 'plug'} size={20} /></span>
					<div class="grow">
						<div class="top">
							<span class="name">{d.name}</span>
							{#if results[d.id]}<TestTag ok={results[d.id].ok} text={results[d.id].text} app={kindWords[d.kind]} testid="downloader-version" />{/if}
						</div>
						<div class="sub">{kindWords[d.kind]} · {d.protocol === 'usenet' ? t('settings.downloaders.usenetWord') : d.protocol === 'torrent' ? t('settings.downloaders.torrentsWord') : d.protocol}</div>
						<div class="sr-only">{hostOf(d.url)} · 
							{t('settings.downloaders.priorityCategory', { priority: d.priority, category: d.category })}
							{#if d.tags?.length} · <span data-testid="downloader-tags">{t('settings.downloaders.tagsList', { tags: d.tags.join(', ') })}</span>{/if}
							{#if d.allow_local_network} · {t('settings.downloaders.mayReach')}{/if}
							· {d.writable && !d.writable_locked ? t('settings.downloaders.canChange') : d.writable_locked ? t('settings.downloaders.readOnly') : t('settings.downloaders.handsOff')}
						</div>
					</div>
					<div class="num" title={d.checked_at ? t('settings.downloaders.checked', { ago: ago(d.checked_at) }) : undefined}>{#if d.active_downloads > 0}<b>{d.active_downloads}</b><small>{t('settings.downloaders.active')}</small>{/if}</div>
					{#if d.health.state === 'working'}<span class="st"><span class="sr-only" data-testid="downloader-state">{healthLabel(d.health)}</span></span>{:else}<span class="st {healthTone(d.health.state)}"><i></i><span data-testid="downloader-state">{healthLabel(d.health)}</span></span>{/if}
					<div class="acts">
						<Button variant="secondary" size="sm" type="button" disabled={testing === d.id} aria-busy={testing === d.id} onclick={() => test(d)}>{t('settings.downloaders.test')}</Button>
						{#if d.health.state === 'paused'}
							<Button variant="secondary" size="sm" type="button" onclick={() => setPaused(d, false)}>{t('settings.downloaders.resume')}</Button>
						{:else}
							<Button variant="secondary" size="sm" type="button" onclick={() => setPaused(d, true)}>{t('settings.downloaders.pause')}</Button>
						{/if}
						<Button variant="secondary" size="sm" type="button" data-edit-change onclick={() => startChange(d)}>{t('settings.downloaders.changeButton')}</Button>
						<Button variant="secondary" size="sm" type="button" onclick={() => remove(d)} aria-label={t('settings.downloaders.removeName', { name: d.name })}>{t('settings.downloaders.remove')}</Button>
					</div>
				</div>
				{#if d.health.text && !(results[d.id] && !results[d.id].ok)}<p class="note" class:bad-text={d.health.state !== 'working' && d.health.state !== 'paused'} data-testid="downloader-text">{serverWords(d.health.text)}</p>{/if}
				{#if results[d.id] && !results[d.id].ok}
					<p class="note bad-text" role="status" data-testid="downloader-test">{serverWords(results[d.id].text)}<ConnectHelp text={results[d.id].text} /></p>
					{#if results[d.id].category}<MissingCategory id={d.id} name={results[d.id].category!} app={kindWords[d.kind]} canMake={!!results[d.id].can_make} makeOff={!!results[d.id].make_off} onmade={() => test(d)} />{/if}
				{/if}
				{#if pendingAttempts(attempts[d.id]).length > 0}
					<section class="notice bad attempt-review" aria-label={t('settings.downloaders.needsDecision')} data-testid="downloader-attempts">
						<h3 class="h3">{t('settings.downloaders.checkArrived')}</h3>
						<p class="small">{t('settings.downloaders.couldNotConfirm', { app: kindWords[d.kind] })}</p>
						{#each pendingAttempts(attempts[d.id]) as attempt (attempt.id)}
							<div class="attempt-row">
								<p class="small">{t('settings.downloaders.attemptLine', { release: attempt.release_id, slot: attempt.slot_id, ago: ago(attempt.created_at) })}</p>
								<Button variant="plain" type="button" disabled={abandoning === attempt.id} aria-busy={abandoning === attempt.id} onclick={() => abandonAttempt(d, attempt)}>{t('settings.downloaders.giveUp')}</Button>
							</div>
						{/each}
						<p class="xs muted">{t('settings.downloaders.wontRetry', { app: kindWords[d.kind] })}</p>
					</section>
				{:else if attemptErrors[d.id]}
					<p class="note bad-text" role="status">{t('settings.downloaders.couldNotCheck', { error: attemptErrors[d.id] })}</p>
				{/if}
			</li>
		{/each}
	</ul>
{/if}

{#if !saved}
	{#if setLoadError && error && !listOk}
		<!-- the list's error above already offers one retry for both -->
	{:else if setLoadError}
		<div class="settings"><LoadError hasData={false} message={setLoadError} onretry={loadSettings} busy={setLoading} /></div>
	{:else}
		<div class="settings"><SkSettings rows={2} /></div>
	{/if}
{:else}
<form class="sc-form settings" id="wrong-form" onsubmit={saveSettings} aria-labelledby="h-wrong">
	<span id="h-wrong" class="sr-only">{t('settings.downloaders.wrong')}</span>
	<SettingsCard id="wrong-card" title={t('settings.downloaders.wrong')}>
		<label class="checkline">
			<input id="remove-failed" type="checkbox" bind:checked={settings.remove_failed} />
			<span><b>{t('settings.downloaders.removeFailedDl')}</b><br /><span class="hint">{t('settings.downloaders.removeFailedHint')}</span></span>
		</label>
		<FailedNothingField bind:value={settings.failed_nothing_passes} />
		<label class="checkline">
			<input id="auto-add" type="checkbox" bind:checked={settings.downloads_auto_add} />
			<span><b>{t('settings.downloaders.autoAdd')}</b><br /><span class="hint">{t('settings.downloaders.autoAddHint')}</span></span>
		</label>
		<label class="checkline">
			<input id="sab-outside" type="checkbox" bind:checked={settings.downloads_sab_outside} />
			<span><b>{t('settings.downloaders.sabOutside')}</b><br /><span class="hint">{t('settings.downloaders.sabOutsideHint')}</span></span>
		</label>
		<fieldset class="defaults" id="remove-defaults" tabindex="-1">
			<legend>{t('settings.downloaders.whenRemove')}</legend>
		<label class="checkline">
			<input type="checkbox" bind:checked={settings.remove_delete_files} />
			<span><b>{t('settings.downloaders.deleteFiles')}</b></span>
		</label>
		<label class="checkline">
			<input type="checkbox" bind:checked={settings.remove_turn_down} />
			<span><b>{t('settings.downloaders.turnDown')}</b><br /><span class="hint">{t('settings.downloaders.turnDownHint')}</span></span>
		</label>
		<label class="checkline">
			<input type="checkbox" bind:checked={settings.remove_search_again} />
			<span><b>{t('settings.downloaders.searchAgain')}</b><br /><span class="hint">{t('settings.downloaders.searchAgainHint')}</span></span>
		</label>
		</fieldset>
		{#snippet advanced()}
			<div class="two">
				<Field id="st-stall" label={t('settings.downloaders.stalledAfter')} hint={t('settings.downloaders.stalledAfterHint')}>
					<input id="st-stall" class="input" type="number" min="0.1" max="168" step="any" bind:value={settings.stalled_after_hours} />
				</Field>
				<Field id="st-act" label={t('settings.downloaders.tryNext')} hint={t('settings.downloaders.tryNextHint')}>
					<input id="st-act" class="input" type="number" min="0.1" max="720" step="any" bind:value={settings.stalled_act_hours} />
				</Field>
			</div>
			<label class="checkline">
				<input id="dead-rule" type="checkbox" checked={deadOn} onchange={(e) => setDead(e.currentTarget.checked)} />
				<span><b>{t('settings.downloaders.deadRule')}</b><br /><span class="hint">{t('settings.downloaders.deadRuleHint')}</span></span>
			</label>
			{#if deadOn}
				<div class="dead">
					<Field id="st-dead-min" label={t('settings.downloaders.deadMinutes')} hint={t('settings.downloaders.deadMinutesHint')}>
						<input id="st-dead-min" class="input" type="number" min="0" max="1440" step="1" bind:value={settings.dead_metadata_minutes} aria-describedby="st-dead-min-hint" />
					</Field>
					<div class="two">
						<Field id="st-crawl-kbps" label={t('settings.downloaders.crawlKbps')}>
							<input id="st-crawl-kbps" class="input" type="number" min="0" max="100000" step="1" bind:value={settings.crawl_kbps} />
						</Field>
						<Field id="st-crawl-hours" label={t('settings.downloaders.crawlHours')}>
							<input id="st-crawl-hours" class="input" type="number" min="0" max="168" step="1" bind:value={settings.crawl_hours} />
						</Field>
					</div>
					<p class="hint">{t('settings.downloaders.crawlHint')}</p>
				</div>
			{/if}
			<label class="checkline">
				<input id="fail-programs" type="checkbox" bind:checked={settings.fail_dangerous} />
				<span
					><b>{t('settings.downloaders.failPrograms')}</b><br /><span class="hint"
						>{t('settings.downloaders.failProgramsHint')}</span
					></span
				>
			</label>
			<label class="checkline">
				<input id="replace-removed" type="checkbox" bind:checked={settings.replace_vanished} />
				<span><b>{t('settings.downloaders.replace')}</b><br /><span class="hint">{t('settings.downloaders.replaceHint')}</span></span>
			</label>
			<label class="checkline">
				<input id="try-next-dl" type="checkbox" bind:checked={settings.try_next_downloader} />
				<span><b>{t('settings.downloaders.tryNextDl')}</b><br /><span class="hint">{t('settings.downloaders.tryNextDlHint')}</span></span>
			</label>
			<Field id="st-gap" label={t('settings.downloaders.spacing')}>
				<input id="st-gap" class="input narrow" type="number" min="0" max="60" step="0.5" bind:value={settings.grab_spacing_seconds} />
			</Field>
		{/snippet}
	</SettingsCard>
	{#if setError}<p class="form-error" role="alert">{setError}</p>{/if}
</form>
<SaveBar {dirty} form="wrong-form" saving={setBusy} ondiscard={() => (settings = JSON.parse(saved))} />
{/if}

<style>
	.lead {
		margin-bottom: var(--s-4);
	}
	.list {
		display: flex;
		flex-direction: column;
		gap: var(--s-3);
		margin-top: var(--s-4);
	}
	.settings {
		margin-top: var(--s-6, 32px);
	}
	.defaults {
		border: 0;
		padding: 0;
		margin: 0;
	}
	/* A small sub-heading inside the sheet, never sitting on the divider line. */
	.defaults > legend {
		float: left;
		width: 100%;
		padding: 18px 0 6px;
		color: var(--text-muted);
		font: 600 11px/1.2 var(--font-ui);
		letter-spacing: 0.08em;
		text-transform: uppercase;
	}
	.defaults > legend + * { clear: both; }
	.dead {
		padding-block-end: var(--s-4);
		padding-inline-start: var(--s-5);
	}
	@media (max-width: 600px) {
		.dead { padding-inline-start: 0; }
	}
	.head {
		display: flex;
		align-items: center;
		gap: var(--s-3);
	}
	.ic {
		width: 40px;
		height: 40px;
		display: grid;
		place-items: center;
		border-radius: var(--r-btn);
		background: var(--surface-3);
		flex: none;
	}
	.grow {
		min-width: 0;
		flex: 1;
	}
	.actions {
		margin-top: var(--s-3);
		flex-wrap: wrap;
	}
	.attempt-review {
		display: block;
		margin-top: var(--s-3);
	}
	.attempt-row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--s-3);
		margin-top: var(--s-2);
	}
	.kinds {
		flex-wrap: wrap;
		gap: var(--s-4);
	}
	.two {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: var(--s-3);
		margin-top: var(--s-4);
	}
	.two :global(.field + .field) {
		margin-top: 0;
	}
	.group {
		border: 0;
		padding: 0;
		margin: var(--s-4) 0 0;
	}
	.more {
		margin-top: var(--s-5);
	}
	.more summary {
		cursor: pointer;
		font-weight: var(--weight-semibold);
	}
	.bad-text {
		color: var(--fail-text);
	}
	.ok-text {
		color: var(--ok-text, inherit);
	}
	@media (max-width: 600px) {
		.two {
			grid-template-columns: 1fr;
		}
		.attempt-row {
			align-items: stretch;
			flex-direction: column;
		}
	}

	/* The list: one glass sheet, one row per Downloader (the Library folders pattern). */
	.fl { list-style: none; margin: 0; padding: 0; border: var(--sheet-edge); border-radius: var(--sheet-r); background: var(--sheet-bg);  box-shadow: var(--sheet-shadow); overflow: hidden; }
	.dl { padding: 14px 16px 14px 18px; }
	.dl + .dl { box-shadow: inset 0 1px 0 var(--line); }
	.dl:hover { background: color-mix(in srgb, var(--text) 3%, transparent); }
	.main { display: grid; grid-template-columns: 24px minmax(0, 1fr) auto auto auto; align-items: center; column-gap: 16px; }
	.dl .ic { width: 24px; height: 24px; background: none; border-radius: 0; color: color-mix(in srgb, var(--text) 55%, transparent); }
	.top { display: flex; align-items: center; gap: 8px; min-width: 0; }
	.name { font: 600 15px/1.3 var(--font-ui); letter-spacing: -0.01em; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
	.sub { margin-top: 3px; color: var(--text-muted); font: 400 13px/1.3 var(--font-ui); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
	.facts { margin-top: 2px; color: var(--text-muted); font: 400 12px/1.35 var(--font-ui); }
	.num { display: flex; justify-content: flex-end; min-width: 64px; align-items: baseline; gap: 4px; white-space: nowrap; font-variant-numeric: tabular-nums; }
	.num b { font: 600 15px/1 var(--font-ui); } .num small { color: var(--text-muted); font: 400 12px/1 var(--font-ui); }
	.st { display: inline-flex; align-items: center; gap: 6px; color: var(--text-muted); font: 500 12px/1 var(--font-ui); white-space: nowrap; }
	.st i { width: 7px; height: 7px; border-radius: 50%; background: var(--text-faint); }
	.st.ok i { background: var(--ok); box-shadow: 0 0 0 3px color-mix(in srgb, var(--ok) 18%, transparent); }
	.st.wait i { background: var(--wait); box-shadow: 0 0 0 3px color-mix(in srgb, var(--wait) 22%, transparent); }
	.st.fail i, .st.bad i { background: var(--fail); box-shadow: 0 0 0 3px color-mix(in srgb, var(--fail) 22%, transparent); }
	/* Always shown: on a narrow sheet the buttons wrap instead of running past its clipped edge. */
	.acts { display: flex; flex-wrap: wrap; justify-content: flex-end; align-items: center; gap: 6px; min-width: 0; }
	@media (hover: hover) and (min-width: 761px) {
		.dl { position: relative; }
	}
	.note { margin: 8px 0 0 40px; font: 400 13px/1.35 var(--font-ui); color: var(--text-muted); }
	.dl .attempt-review { margin: 10px 0 0 40px; }
	@media (max-width: 760px) {
		/* The name has the whole first line; its chips wrap below it, then the status and count. */
		.main { grid-template-columns: 24px auto minmax(0, 1fr); grid-template-areas: 'ic grow grow' 'ic st num' 'ic acts acts'; row-gap: 6px; }
		.main > .ic { grid-area: ic; align-self: start; } .main > .grow { grid-area: grow; } .main > .st { grid-area: st; justify-self: start; }
		.top { flex-wrap: wrap; row-gap: 4px; } .name { white-space: normal; overflow-wrap: anywhere; }
		.main > .num { grid-area: num; justify-self: end; } .main > .acts { grid-area: acts; justify-self: stretch; flex-wrap: wrap; margin-top: 4px; }
		.main > .acts > :global(.ui-btn) { flex: 1 1 auto; }
		.main > .num { min-width: 0; }
		/* Notes keep the name column indent, so they line up with the name and buttons. */
	}
	.keybox { position: relative; display: block; width: 100%; }
	.keybox .input { width: 100%; box-sizing: border-box; }
	.sablogin { display: grid; grid-template-columns: 1fr 1fr; gap: 8px; margin-top: 8px; }
	.keybox:has(.key-acts) .input { padding-inline-end: 200px; }
	.key-acts { position: absolute; inset-inline-end: 6px; top: 5px; bottom: 5px; display: flex; gap: 6px; }
	.key-fetch, .key-get { display: inline-flex; align-items: center; gap: 4px; padding: 0 12px; border-radius: 10px; font: 600 13px/1 var(--font-ui); white-space: nowrap; }
	.key-fetch { border: 1px solid var(--line); background: var(--surface-2); color: inherit; cursor: pointer; } .key-get { background: var(--accent); color: var(--on-accent, #fff); text-decoration: none; }
</style>
