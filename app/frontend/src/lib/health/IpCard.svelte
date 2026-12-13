<script lang="ts">
	// The public address HolyArrs and its torrent clients use, to check a VPN. No service can name an address as a VPN's, so it only says when the two are the same.
	import { onMount } from 'svelte';
	import { t } from '#lib/core/i18n/i18n.svelte.ts';
	import SettingsCard from '#lib/ui/SettingsCard.svelte';
	import Field from '#lib/ui/Field.svelte';
	import { api, ApiError } from '#lib/core/api.ts';
	import { plainMessage as message } from '#lib/core/settings.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';

	interface IpView {
		setting: 'show' | 'warn' | 'off';
		own: string[];
		own_state: 'ok' | 'no_server' | 'failed' | '';
		downloaders: { name: string; ips: string[]; same: boolean }[];
	}

	let view = $state<IpView | null>(null);
	let gone = $state(false);
	let busy = $state(false);
	let err = $state('');

	async function load() {
		try {
			view = await api.get<IpView>('/settings/ip-check');
		} catch (e) {
			// An older server without the check: no card rather than an error.
			if (e instanceof ApiError && e.status === 404) gone = true;
			else err = message(e);
		}
	}

	async function save(setting: string) {
		busy = true;
		err = '';
		try {
			view = await api.put<IpView>('/settings/ip-check', { setting });
			toasts.push(t('health.ip.saved'), 'ok');
		} catch (e) {
			err = message(e);
		} finally {
			busy = false;
		}
	}

	onMount(load);
</script>

{#if !gone}
	<SettingsCard id="ip-card" title={t('health.ip.title')} description={t('health.ip.desc')}>
		{#if view}
			<div class="ips" data-testid="ip-check">
				{#if view.setting !== 'off'}
					<dl>
						<div>
							<dt>HolyArrs</dt>
							<dd class:mono={view.own.length > 0}>{view.own.length ? view.own.join(', ') : view.own_state === 'no_server' ? t('health.ip.noServer') : t('health.ip.failed')}</dd>
						</div>
						{#each view.downloaders as d, i (i)}
							<div>
								<dt>{d.name}</dt>
								<dd class:mono={d.ips.length > 0}>{d.ips.length ? d.ips.join(', ') : t('health.ip.unknown')}</dd>
								{#if d.same}<dd class="same">{t('health.ip.same')}</dd>{/if}
							</div>
						{/each}
					</dl>
				{/if}
				<Field id="ip-setting" label={t('health.ip.setting')}>
					<select id="ip-setting" class="input" value={view.setting} disabled={busy} onchange={(e) => save(e.currentTarget.value)}>
						<option value="show">{t('health.ip.show')}</option>
						<option value="warn">{t('health.ip.warn')}</option>
						<option value="off">{t('health.ip.off')}</option>
					</select>
				</Field>
			</div>
		{/if}
		{#if err}<p class="err" role="alert">{err}</p>{/if}
	</SettingsCard>
{/if}

<style>
	.ips { display: flex; flex-direction: column; gap: 16px; }
	dl { display: flex; flex-direction: column; gap: 8px; margin: 0; }
	dt { color: var(--text-muted); }
	dd { margin: 0; overflow-wrap: anywhere; }
	.mono { font-family: var(--font-mono); }
	.same { color: color-mix(in srgb, var(--wait) 60%, var(--text)); font-weight: 600; }
	.err { color: var(--bad-text); margin: 8px 0 0; }
</style>
