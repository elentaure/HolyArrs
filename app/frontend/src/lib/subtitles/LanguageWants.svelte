<script lang="ts">
	import { t } from '#lib/core/i18n/i18n.svelte.ts';
	import Icon from '#lib/ui/Icon.svelte';
	import Button from '#lib/ui/Button.svelte';
	import IconButton from '#lib/ui/IconButton.svelte';
	import { tick } from 'svelte';
	import { hiWords, langName, type HI, type Language, type Want } from './api.ts';

	// translate shows the per-language translate-from picker, for owners with a translator set up.
	let { wants = $bindable(), langs, id, translate = false }: { wants: Want[]; langs: Language[]; id: string; translate?: boolean } = $props();

	function add() {
		const used = new Set(wants.map((w) => w.language));
		const next = ['en', 'es', 'fr', 'de'].find((c) => !used.has(c)) ?? '';
		wants.push({ language: next, hearing_impaired: 'normal', forced: false });
	}
	// Taking a row off keeps focus in the list: the next row (or the one before), or Add once it is empty.
	let addEl = $state<HTMLElement>();
	function remove(i: number) {
		wants.splice(i, 1);
		void tick().then(() => (wants.length ? document.getElementById(`${id}-lang-${Math.min(i, wants.length - 1)}`) : addEl?.querySelector('button'))?.focus());
	}
</script>

<ul class="wants" data-testid="wish-editor">
	{#each wants as w, i (i)}
		{@const name = langName(w.language, langs) || t('subtitles.wants.thisLanguage')}
		<li class="want" data-testid="wish-row">
			<div class="field">
				<label for="{id}-lang-{i}">{t('subtitles.wants.language')}</label>
				<select id="{id}-lang-{i}" class="input" bind:value={w.language}>
					<option value="" disabled>{t('subtitles.wants.pick')}</option>
					{#each langs as l (l.code)}<option value={l.code}>{l.name}</option>{/each}
				</select>
			</div>
			<div class="field">
				<label for="{id}-hi-{i}">{t('subtitles.wants.hi')}</label>
				<select id="{id}-hi-{i}" class="input" bind:value={w.hearing_impaired}>
					{#each Object.entries(hiWords) as [k, v] (k)}<option value={k as HI}>{v}</option>{/each}
				</select>
			</div>
			<div class="field audio">
				<label for="{id}-audio-{i}">{t('subtitles.wants.audio')}</label>
				<select id="{id}-audio-{i}" class="input" bind:value={() => w.audio ?? '', (v) => (w.audio = v || undefined)} data-testid="wish-audio">
					<option value="">{t('subtitles.wants.audioAlways')}</option>
					<option value="missing">{t('subtitles.wants.audioMissing', { name })}</option>
					<option value="present">{t('subtitles.wants.audioPresent', { name })}</option>
				</select>
			</div>
			{#if translate}
				<div class="field">
					<label for="{id}-tr-{i}">{t('subtitles.wants.translateFrom')}</label>
					<select id="{id}-tr-{i}" class="input" bind:value={() => w.translate_from ?? '', (v) => (w.translate_from = v || undefined)} data-testid="wish-translate-from">
						<option value="">{t('subtitles.wants.noTranslate')}</option>
						{#each langs.filter((l) => l.code !== w.language) as l (l.code)}<option value={l.code}>{l.name}</option>{/each}
					</select>
				</div>
			{/if}
			<label class="checkline forced">
				<input type="checkbox" bind:checked={w.forced} />
				<span>{t('subtitles.wants.forced')}</span>
			</label>
			<IconButton icon="x" variant="tinted" tooltip={false} onclick={() => remove(i)} label={t('subtitles.wants.takeOff', { name })} />
		</li>
	{:else}
		<li class="none">{t('subtitles.wants.empty')}</li>
	{/each}
</ul>
{#if wants.length < 10}
	<div class="add" bind:this={addEl}><Button icon="plus" onclick={add}>{t('subtitles.wants.add')}</Button></div>
{/if}

<style>
	/* Empty list: a full row like the other empty lines in Settings. */
	.none { display: flex; align-items: center; min-height: 52px; color: var(--text-muted); font: 400 14px/1.35 var(--font-ui); }
	.wants {
		display: flex;
		flex-direction: column;
		gap: var(--s-2);
		margin-top: var(--s-3);
	}
	.want {
		display: grid;
		grid-template-columns: minmax(0, 1.2fr) minmax(0, 1.4fr) auto auto;
		gap: var(--s-3);
		align-items: end;
		padding: 12px;
		border: 0;
		border-radius: var(--r-card);
		background: var(--surface-2);
	}
	/* The audio condition gets a second line under the first two pickers, so its words fit;
	   Translate from sits beside it. */
	.want .field.audio {
		grid-row: 2;
		grid-column: 1 / 3;
	}
	.want .field.audio + .field {
		grid-row: 2;
		grid-column: 3 / -1;
	}
	.wants { padding: 0; list-style: none; }
	/* Label above its picker: the settings pages' label-left field rows would squeeze a row of three to one letter wide. */
	.want .field {
		display: flex !important;
		flex-direction: column;
		gap: 6px;
		min-width: 0;
		margin-top: 0;
		padding: 0 !important;
		border-top: 0 !important;
	}
	.forced {
		min-height: 40px;
		margin: 0;
		padding-bottom: 1px;
		white-space: nowrap;
	}
	.add {
		margin-top: var(--s-3);
	}
	@media (max-width: 600px) {
		.want {
			grid-template-columns: 1fr auto;
			padding: var(--s-3);
		}
		.want .field,
		.want .field.audio,
		.want .field.audio + .field {
			grid-row: auto;
			grid-column: 1 / -1;
		}
		.want :global(.input),
		.forced {
			min-height: 44px;
		}
		.forced {
			white-space: normal;
			min-width: 0;
		}
		.add :global(.ui-btn) {
			width: 100%;
		}
	}
</style>
