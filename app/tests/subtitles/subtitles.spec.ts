import { expect, test, type Browser, type Page } from '@playwright/test';
import { mkdirSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { subsPort } from '../fakes/index.mjs';
import { moviesDir, noSidewaysScroll, owner, signIn, libraryTool, openSeasonNamed, episodeAction, openAdvanced, openLibraryTab, openSubtitles } from '../helpers/helpers.ts';
import { axe as scan } from '../helpers/axe.ts';

// Subtitles (4.16): the owner sets English and Spanish as the default
// languages, reads what the Pass mark means, adds the lab's fake Subtitle
// site (and one that needs an account, which waits for its key, and a
// plugin's site at plugin://), sees every
// movie missing Spanish and searches them all, then on a movie page picks
// the movie's own languages, chooses a subtitle by hand, fixes its timing
// and turns one down; an episode gets its own languages from the show page.
// Phone width, accessibility, and members see none of it. Every subtitle
// comes from cmd/holyarrs-fakesubs; no real site is reached.
test.describe.configure({ mode: 'serial' });

let page: Page;
const showsDir = join(moviesDir, '..', 'shows');
const files = {
	movie: join(moviesDir, 'Quill Atlas (2011)', 'Quill.Atlas.2011.1080p.BluRay.x264-LAB.mkv'),
	episode: join(showsDir, 'Fennel Clock (2020)', 'Season 1', 'Fennel.Clock.S01E01.1080p.WEB-DL.H264-LAB.mkv')
};
const siteURL = `http://127.0.0.1:${subsPort}`;

async function fresh(browser: Browser, width = 1280) {
	const ctx = await browser.newContext({ viewport: { width, height: 900 } });
	return ctx.newPage();
}

const axe = (p: Page, where: string, include?: string) => scan(p, where, { include, waitAll: true });
// Opens More options and every card's advanced part.
async function openAll(p: Page) {
	await p.getByTestId('more-options').evaluate((d) => ((d as HTMLDetailsElement).open = true));
	await openAdvanced(p);
}
async function adopt(folderLabel: string, name: string, button: string, doneText: string) {
	await page.goto('/library/import');
	const lf = page.getByLabel('Library folder');
	await lf.selectOption((await lf.locator('option', { hasText: folderLabel }).first().getAttribute('value')) ?? '');
	await page.getByRole('button', { name: 'Scan', exact: true }).click();
	const plan = page.getByTestId('adopt-plan');
	await expect(plan).toBeVisible({ timeout: 30_000 });
	await expect(plan.getByRole('checkbox', { name: `Adopt ${name}` })).toBeChecked();
	// Last to first: unchecking a box shifts the later "checked" matches, not the earlier ones.
	for (const box of (await plan.getByRole('checkbox', { checked: true }).all()).reverse()) {
		if (!(await box.getAttribute('aria-label'))?.includes(name)) await box.uncheck();
	}
	await page.getByRole('button', { name: button }).click();
	await expect(page.getByTestId('adopt-results')).toContainText(doneText, { timeout: 30_000 });
}

test.beforeAll(async ({ browser }) => {
	for (const f of Object.values(files)) {
		mkdirSync(dirname(f), { recursive: true });
		writeFileSync(f, `video ${f}`);
	}
	page = await fresh(browser);
	await signIn(page, owner());
});

test('Settings > Subtitles: English and Spanish become the default languages; the Pass marks say what they mean', async () => {
	await page.goto('/settings');
	// Open the Library card first.
	await page.getByTestId('settings-group').filter({ hasText: 'Library' }).click();
	await page.getByRole('navigation', { name: 'Settings sections' }).getByRole('link', { name: 'Subtitles' }).click();
	await expect(page.getByRole('heading', { level: 1, name: 'Subtitles' })).toBeVisible();
	const editor = page.getByTestId('wish-editor').first();
	await expect(editor).toContainText('No languages yet. Add one to get subtitles.');
	await page.getByRole('button', { name: 'Add a language' }).click();
	await page.getByRole('button', { name: 'Add a language' }).click();
	await expect(editor.getByTestId('wish-row')).toHaveCount(2);
	await page.locator('#def-lang-0').selectOption('en');
	await page.locator('#def-lang-1').selectOption('es');
	await openAdvanced(page);
	await expect(page.getByLabel('Pass mark for episodes')).toHaveValue('90');
	await expect(page.getByLabel('Pass mark for movies')).toHaveValue('70');
	await page.getByTestId('pass-mark-help').locator('summary').click();
	await expect(page.getByTestId('pass-mark-help')).toContainText('match score from 0 to 100');
	await expect(page.getByLabel('Frame rate from')).toHaveValue('25');
	await expect(page.getByLabel('Frame rate to')).toHaveValue('23.976');
	await page.getByTestId('savebar').getByRole('button', { name: 'Save' }).click();
	await expect(page.getByText('Subtitle settings saved')).toBeVisible();
	await page.reload();
	await expect(page.locator('#def-lang-0')).toHaveValue('en');
	await expect(page.locator('#def-lang-1')).toHaveValue('es');
	await axe(page, 'settings subtitles');
});

test('Subtitle sites: the lab site is added and tested; a site that needs your account waits for its key; pause and remove', async () => {
	await page.getByRole('button', { name: 'Add a Subtitle site' }).click();
	await page.getByRole('radio', { name: /^Lab subtitle site \(/ }).check();
	await page.getByRole('textbox', { name: 'Address' }).fill(siteURL);
	await page.getByText('Limits', { exact: true }).click();
	await page.getByLabel('Wait between calls (ms)').fill('10');
	await page.getByLabel('Calls per window, at most').fill('5000');
	await page.getByLabel(/Reach the local network/).check();
	await page.locator('form[aria-labelledby="h-site-form"]').getByRole('button', { name: 'Save', exact: true }).click();
	const lab = page.getByTestId('subtitle-site').filter({ hasText: 'Lab subtitle site' }).first();
	await expect(lab.getByTestId('subtitle-site-state')).toHaveText('On');
	await expect(lab.getByTestId('subtitle-site-test')).toHaveText(/· \d+ subtitles?$/, { timeout: 15_000 });

	// A site that needs your account: refused until the key is there; the key field is masked.
	await page.getByRole('button', { name: 'Add a Subtitle site' }).click();
	const acctRadio = page.getByRole('radio', { name: /with an account/ });
	await acctRadio.check();
	await expect(page.locator('form').getByText('Needs your account').first()).toBeVisible();
	const key = page.getByTestId('site-account').getByLabel('API key');
	await expect(key).toHaveAttribute('type', 'password');
	await page.getByRole('textbox', { name: 'Address' }).fill(siteURL);
	await page.getByLabel(/Reach the local network/).check();
	await page.locator('form[aria-labelledby="h-site-form"]').getByRole('button', { name: 'Save', exact: true }).click();
	await expect(page.getByRole('alert')).toContainText('needs your account');
	await key.fill('xxxx-xxxx');
	await page.locator('form[aria-labelledby="h-site-form"]').getByRole('button', { name: 'Save', exact: true }).click();
	const acct = page.getByTestId('subtitle-site').filter({ hasText: 'with an account' });
	await expect(acct).toContainText('account saved');
	await expect(acct.getByTestId('subtitle-site-test')).toHaveText(/· \d+ subtitles?$/, { timeout: 15_000 });
	await expect(page.locator('body')).not.toContainText('xxxx-xxxx');
	await acct.getByRole('button', { name: /^Pause / }).click();
	await expect(acct.getByTestId('subtitle-site-state')).toHaveText('Paused');
	await expect(acct.getByTestId('subtitle-site-text')).toContainText('Paused by you');
	await acct.getByRole('button', { name: /^Remove / }).click();
	await page.getByTestId('ask-yes').click();
	await expect(page.getByTestId('subtitle-site')).toHaveCount(1);

	// A plugin's site: its address is plugin:// and the plugin's id, and its machine-made switch starts on.
	await page.getByRole('button', { name: 'Add a Subtitle site' }).click();
	await page.getByRole('radio', { name: /^Plugin \(/ }).check();
	const address = page.getByRole('textbox', { name: 'Address' });
	await expect(address).toHaveValue('plugin://');
	await expect(page.getByTestId('site-machine-made')).toBeChecked();
	await address.fill('https://whisper.example');
	await page.locator('form[aria-labelledby="h-site-form"]').getByRole('button', { name: 'Save', exact: true }).click();
	await expect(page.getByRole('alert')).toContainText('plugin://');
	await address.fill('plugin://whisper-subtitles');
	await page.locator('form[aria-labelledby="h-site-form"]').getByRole('button', { name: 'Save', exact: true }).click();
	const plugin = page.getByTestId('subtitle-site').filter({ hasText: 'plugin://whisper-subtitles' });
	await expect(plugin).toBeVisible();
	await plugin.getByRole('button', { name: /^Remove / }).click();
	await page.getByTestId('ask-yes').click();
	await expect(page.getByTestId('subtitle-site')).toHaveCount(1);
});

test('Missing subtitles: every movie missing Spanish, by show too, and Search all with its progress', async () => {
	await adopt(moviesDir, 'Quill Atlas', 'Adopt 1 movie', '1 movie is now in the Library');
	await adopt(showsDir, 'Fennel Clock', 'Adopt 1 show', '1 show is now in the Library');
	await page.goto('/library');
	await libraryTool(page, 'Missing subtitles');
	await expect(page.getByRole('heading', { level: 1, name: 'Missing subtitles' })).toBeVisible();
	await page.getByLabel('Language').selectOption('es');
	await page.getByLabel('Kind').selectOption('movie');
	await expect(page).toHaveURL(/language=es&kind=movie/);
	const rows = page.getByTestId('missing-subtitle');
	await expect(async () => {
		await page.reload();
		await expect(rows.filter({ hasText: 'Quill Atlas' })).toHaveCount(1, { timeout: 2000 });
	}).toPass({ timeout: 30_000 });
	for (const r of await rows.all()) await expect(r.getByTestId('missing-language')).toHaveText('Spanish');
	await expect(rows.filter({ hasText: /S\d\dE\d\d/ })).toHaveCount(0);

	// One show: its episode misses English and Spanish.
	await page.getByLabel('Kind').selectOption('');
	await page.getByLabel('Language').selectOption('');
	await page.getByLabel('Movie or show').selectOption({ label: 'Fennel Clock (2)' });
	await expect(rows).toHaveCount(2);
	await expect(rows.first()).toContainText('Fennel Clock S01E01');
	await axe(page, 'missing subtitles');

	// Back to every movie missing Spanish; Search all follows its Jobs.
	await page.getByLabel('Movie or show').selectOption({ label: 'All of them' });
	await page.getByLabel('Language').selectOption('es');
	await page.getByLabel('Kind').selectOption('movie');
	await page.getByTestId('search-all-subtitles').click();
	const progress = page.getByTestId('search-all-progress');
	await expect(progress).toContainText(/Done: searched \d+ files?\./, { timeout: 60_000 });
	await expect(async () => {
		await page.reload();
		await expect(rows.filter({ hasText: 'Quill Atlas' })).toHaveCount(0, { timeout: 2000 });
	}).toPass({ timeout: 30_000 });
});

test('Movie page: its own languages, every result with score and reasons, Choose a subtitle, Sync fix, Turn down, History', async () => {
	await page.goto('/library');
	await page.getByRole('link', { name: /Quill Atlas/ }).first().click();
	const card = await openSubtitles(page);
	await expect(card.getByTestId('subtitle-wish')).toContainText('English · Spanish · the default languages');
	await expect(card.getByTestId('subtitle-row').filter({ hasText: 'Spanish' })).toContainText('From Lab subtitle site');
	await expect(card.getByTestId('subtitle-row').filter({ hasText: 'Spanish' })).toContainText(/\d+\/100/);

	// Its own languages: English and French.
	await card.getByTestId('subtitle-wish-change').click();
	await card.getByRole('radio', { name: /Its own languages/ }).check();
	await card.getByRole('button', { name: 'Take Spanish off' }).click();
	await card.getByRole('button', { name: 'Add a language' }).click();
	await card.locator('select[id$="-lang-1"]').selectOption('fr');
	// French only without French audio: this file's audio is unread, so it stays wanted.
	await card.locator('select[id$="-audio-1"]').selectOption({ label: 'Only without French audio' });
	await card.getByRole('button', { name: 'Save languages' }).click();
	await expect(page.getByText('Subtitle languages saved')).toBeVisible();
	await expect(card.getByTestId('subtitle-wish')).toContainText('English · French, only without French audio · set for this movie');
	await expect(card.getByTestId('subtitle-missing')).toContainText('French');

	// Choose a subtitle by hand: every result with its score and reasons.
	await card.getByTestId('subtitle-choose').click();
	const choices = card.getByTestId('subtitle-choices');
	await expect(choices.getByRole('heading', { name: 'French' })).toBeVisible({ timeout: 30_000 });
	await expect(choices.getByTestId('subtitle-choice').first()).toContainText('matches');
	await expect(choices.getByTestId('subtitle-choice-score').first()).toHaveText(/\d+\/100/);
	await axe(page, 'choose a subtitle', '[data-testid="subtitles"]'); // the card; the Library tab's other tools have their own checks
	await choices.locator('ul[data-lang="fr"]').getByRole('button', { name: /^Choose / }).first().click();
	await expect(page.getByRole('status').filter({ hasText: 'Subtitle saved' })).toContainText(/\.fr\.srt/, { timeout: 30_000 });
	const fr = card.getByTestId('subtitle-row').filter({ hasText: 'French' });
	await expect(fr).toContainText('Chosen by hand from Lab subtitle site');

	// Sync fix: one second later.
	await fr.getByRole('button', { name: 'Sync fix for French' }).click();
	await fr.getByRole('button', { name: '500 ms later' }).click();
	await fr.getByRole('button', { name: '500 ms later' }).click();
	await expect(fr).toContainText('1 second later');
	await axe(page, 'sync fix', '[data-testid="subtitles"]'); // the card; the Library tab's other tools have their own checks
	await fr.getByRole('button', { name: 'Fix the timing' }).click();
	await expect(page.getByText('Timing fixed')).toBeVisible();

	// Turn down: it goes to the holding folder and is never chosen again.
	const fr2 = card.getByTestId('subtitle-row').filter({ hasText: 'French' });
	await fr2.getByRole('button', { name: 'Turn down French' }).click();
	await fr2.getByLabel('Why (optional)').fill('out of sync');
	await fr2.getByTestId('subtitle-turn-down-yes').click();
	await expect(page.getByText('Subtitle turned down')).toBeVisible();

	// History lists the subtitle Events.
	await page.reload();
	await openLibraryTab(page);
	// The title's history sits beside its files on the Library tab.
	const hist = page.getByTestId('lib-pane').locator('aside', { has: page.getByRole('heading', { name: 'History' }) });
	await expect(hist).toContainText('Subtitles');
	// Its rows are short; the full History page says what happened.
	await hist.getByText('Subtitles', { exact: false }).first().click();
	await expect(page).toHaveURL(/\/downloads\/history\?title=\d+/);
	const down = page.locator('[data-testid="history-row"][data-kind="subtitle_turned_down"]');
	await expect(down).toHaveCount(1, { timeout: 15_000 });
	await down.click();
	await expect(page.getByRole('main')).toContainText(/Turned down .*\.fr\.srt from Lab subtitle site/);
});

test('Cleanup: English gets its own steps, the other languages keep theirs; Clean again on a subtitle and a title', async () => {
	await page.goto('/settings/subtitles');
	await openAll(page);
	const card = page.locator('#clean-subs');
	await expect(card.getByLabel('Steps for')).toHaveValue('*');
	await expect(card.getByLabel('Remove ad and credit lines')).toBeChecked();
	await expect(card.getByLabel('Remove hearing-impaired text')).not.toBeChecked();
	await card.getByLabel('Steps for').selectOption('en');
	await card.getByLabel('Remove hearing-impaired text').check();
	await page.getByTestId('savebar').getByRole('button', { name: 'Save' }).click();
	await expect(page.getByText('Subtitle settings saved')).toBeVisible();
	await page.reload();
	await openAll(page);
	await expect(card.getByLabel('Remove hearing-impaired text')).not.toBeChecked(); // every other language
	await card.getByLabel('Steps for').selectOption('en');
	await expect(card.getByLabel('Remove hearing-impaired text')).toBeChecked();
	await axe(page, 'cleanup settings', '#clean-subs');

	await page.goto('/library');
	await page.getByRole('link', { name: /Quill Atlas/ }).first().click();
	const subs = await openSubtitles(page);
	await expect(subs.getByTestId('subtitle-clean').first()).toHaveAccessibleName(/^Clean the .+ subtitle$/);
	await subs.getByTestId('subtitle-clean').first().click();
	await expect(page.getByRole('status').filter({ hasText: /Subtitle cleaned|Nothing to clean/ })).toBeVisible();
	await subs.getByTestId('subtitle-clean-all').click();
	await expect(page.getByRole('status').filter({ hasText: /Subtitles cleaned|Nothing to clean/ }).first()).toBeVisible();
});

test('Show page: the show follows the default languages', async () => {
	await page.goto('/library?kind=show');
	await page.getByRole('link', { name: /Fennel Clock/ }).first().click();
	const showCard = await openSubtitles(page);
	await expect(showCard.getByTestId('subtitle-wish')).toContainText('English · Spanish · the default languages');
	await expect(showCard.getByTestId('subtitle-missing-link')).toContainText('2 subtitles missing');
});

test('Shows can have default languages of their own, and go back to following', async () => {
	await page.goto('/settings/subtitles');
	await page.getByTestId('subtitle-shows-own').check();
	// The list for shows starts as a copy; take Spanish off it.
	await expect(page.locator('#def-shows-lang-1')).toHaveValue('es');
	await page.getByTestId('wish-editor').nth(1).getByTestId('wish-row').nth(1).getByRole('button', { name: /Spanish/ }).click();
	await page.getByTestId('savebar').getByRole('button', { name: 'Save' }).click();
	await expect(page.getByText('Subtitle settings saved')).toBeVisible();
	await page.reload();
	await expect(page.locator('#def-shows-lang-0')).toHaveValue('en');
	await expect(page.locator('#def-lang-1')).toHaveValue('es');
	await axe(page, 'settings subtitles, shows own');
	// With search off for shows, their list does nothing, so it hides; switching back brings it back.
	await page.getByTestId('subtitle-search-shows').uncheck();
	await expect(page.locator('#def-shows-lang-0')).toHaveCount(0);
	await expect(page.getByTestId('subtitle-shows-own')).toHaveCount(0);
	await expect(page.locator('#def-lang-0')).toHaveValue('en');
	await page.getByTestId('subtitle-search-movies').uncheck();
	await page.getByTestId('subtitle-search-shows').check();
	await expect(page.locator('#def-lang-0')).toHaveCount(0);
	await expect(page.locator('#def-shows-lang-0')).toHaveValue('en');
	await page.getByTestId('subtitle-search-movies').check();
	await expect(page.locator('#def-lang-1')).toHaveValue('es');
	await page.goto('/library?kind=show');
	await page.getByRole('link', { name: /Fennel Clock/ }).first().click();
	await expect((await openSubtitles(page)).getByTestId('subtitle-wish')).toContainText('English · the default languages');
	await page.goto('/settings/subtitles');
	await page.getByTestId('subtitle-shows-own').uncheck();
	await page.getByTestId('savebar').getByRole('button', { name: 'Save' }).click();
	await expect(page.getByText('Subtitle settings saved')).toBeVisible();
	await page.reload();
	await expect(page.getByTestId('subtitle-shows-own')).not.toBeChecked();
});

test('Show page: one episode gets its own subtitle languages in its sheet', async () => {
	await page.goto('/library');
	await page.getByRole('link', { name: /Fennel Clock/ }).first().click();
	await openLibraryTab(page);
	await openSeasonNamed(page, 'Season 1');
	// The episode's sheet holds its own Subtitles card.
	await episodeAction(page, 'S01E01', 'History');
	await page.getByTestId('episode-subtitles-row').getByRole('button', { name: 'Subtitle options' }).click();
	await page.getByRole('menuitem', { name: 'Choose languages…' }).click();
	const sheet = page.getByTestId('episode-subtitles');
	await expect(sheet.getByRole('heading', { name: 'Subtitles of S01E01' })).toBeVisible();
	await expect(sheet.getByTestId('subtitle-missing')).toHaveCount(2);
	await sheet.getByTestId('subtitle-wish-change').click();
	await sheet.getByRole('radio', { name: /Its own languages/ }).check();
	await sheet.getByRole('button', { name: 'Take Spanish off' }).click();
	await sheet.getByRole('button', { name: 'Save languages' }).click();
	await expect(sheet.getByTestId('subtitle-wish')).toContainText('English · set for this episode');
	await expect(sheet.getByTestId('subtitle-missing')).toHaveCount(1);
	await axe(page, 'episode subtitles', '[data-testid="episode-subtitles"]');
	await sheet.getByTestId('subtitle-search').click();
	await expect(page.getByText('Searching for subtitles')).toBeVisible();
	await page.keyboard.press('Escape');
});

test('search off for shows: the show wants nothing and leaves the missing list; on again it is back', async () => {
	const save = async (on: boolean) => {
		await page.goto('/settings/subtitles');
		await page.getByTestId('subtitle-search-shows').setChecked(on);
		await page.getByTestId('savebar').getByRole('button', { name: 'Save' }).click();
		await expect(page.getByText('Subtitle settings saved').first()).toBeVisible();
	};
	const openShow = async () => {
		await page.goto('/library?kind=show');
		await page.getByRole('link', { name: /Fennel Clock/ }).first().click();
		return openSubtitles(page);
	};
	await save(false);
	await expect((await openShow()).getByTestId('subtitle-wish')).toContainText('None · search is off for shows');
	await expect(page.getByTestId('subtitle-off-link')).toHaveAttribute('href', /\/settings\/subtitles$/);
	await page.goto('/library/missing-subtitles');
	await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
	await page.waitForLoadState('networkidle');
	await expect(page.locator('main')).not.toContainText('Fennel Clock');
	await save(true);
	await expect(async () => {
		await expect((await openShow()).getByTestId('subtitle-wish')).toContainText('English · set for this episode', { timeout: 2_000 });
	}).toPass({ timeout: 30_000 });
});

test('the subtitle screens fit a phone and pass the accessibility scan', async ({ browser }) => {
	const ph = await fresh(browser, 390);
	await signIn(ph, owner());
	for (const url of ['/settings/subtitles', '/library/missing-subtitles']) {
		await ph.goto(url);
		await expect(ph.getByRole('heading', { level: 1 })).toBeVisible();
		await ph.waitForLoadState('networkidle');
		if (url === '/settings/subtitles') await openAll(ph); // the Cleanup card's steps and language picker
		await noSidewaysScroll(ph);
		await axe(ph, `phone ${url}`);
	}
	await ph.goto('/library');
	await ph.getByRole('link', { name: /Quill Atlas/ }).first().click();
	const card = await openSubtitles(ph);
	await card.getByTestId('subtitle-choose').click();
	await expect(card.getByTestId('subtitle-choice').first()).toBeVisible({ timeout: 30_000 });
	await card.getByTestId('subtitle-wish-change').click();
	await card.getByRole('radio', { name: /Its own languages/ }).check();
	await noSidewaysScroll(ph);
	await axe(ph, 'phone movie subtitles');
	await ph.context().close();
});

test('a long translator error wraps inside its card on a small phone', async ({ browser }) => {
	const ph = await fresh(browser, 360);
	await signIn(ph, owner());
	const word = 'invalid_api_key_provided_please_check_your_settings_and_try_again_' + 'a'.repeat(40);
	await ph.route('**/api/v1/settings/subtitles/translator', (rt) =>
		rt.request().method() === 'GET' ? rt.fulfill({ json: { kind: 'openai', url: 'http://192.168.1.20:11434/v1', model: 'm', has_key: false, built_in_auto: false } }) : rt.continue()
	);
	await ph.route('**/api/v1/settings/subtitles/translator/test', (rt) => rt.fulfill({ json: { ok: false, message: word, models: [] } }));
	await ph.goto('/settings/subtitles');
	await ph.getByTestId('translator-test-button').click();
	const line = ph.getByTestId('translator-test');
	await expect(line).toContainText(word);
	const fits = await ph.locator('#translator-card').evaluate((card) => {
		const c = card.getBoundingClientRect();
		return [...card.querySelectorAll('[data-testid=translator-test] *')].every((e) => e.getBoundingClientRect().right <= c.right + 1);
	});
	expect(fits).toBe(true);
	await noSidewaysScroll(ph);
	await ph.context().close();
});

test('with a translator set up, each language row keeps its labels on one line at desktop width', async ({ browser }) => {
	const ph = await fresh(browser, 1440);
	await signIn(ph, owner());
	await ph.route('**/api/v1/settings/subtitles/translator', (rt) =>
		rt.request().method() === 'GET' ? rt.fulfill({ json: { kind: 'openai', url: 'http://192.168.1.20:11434/v1', model: 'm', has_key: false, built_in_auto: false } }) : rt.continue()
	);
	await ph.goto('/settings/subtitles');
	const row = ph.getByTestId('wish-row').first();
	await expect(row.getByTestId('wish-translate-from')).toBeVisible();
	const tall = await row.locator('.field > label').evaluateAll((ls) => ls.filter((l) => l.getBoundingClientRect().height > (parseFloat(getComputedStyle(l).lineHeight) || 20) * 1.8).map((l) => l.textContent));
	expect(tall).toEqual([]);
	await ph.context().close();
});

test('members see none of it', async ({ browser }) => {
	await page.goto('/settings/users');
	await page.getByRole('button', { name: 'Invite someone' }).click();
	await page.getByLabel('Note for yourself').fill('Uma');
	await page.getByRole('button', { name: 'Make an invite link' }).click();
	const link = (await page.locator('.fresh code').textContent())!.trim();
	const uma = await fresh(browser);
	const pw = `e2e-${Math.random().toString(36).slice(2)}-pw`;
	await uma.goto(new URL(link).pathname);
	await uma.getByLabel('Name').fill('uma');
	await uma.getByLabel('Password', { exact: true }).fill(pw);
	await uma.getByLabel('Confirm password').fill(pw);
	await uma.getByRole('button', { name: 'Join and sign in' }).click();
	await expect(uma).toHaveURL(/\/$/);
	await uma.goto('/library');
	await expect(uma.getByRole('link', { name: 'Missing subtitles' })).toHaveCount(0);
	await uma.getByRole('link', { name: /Quill Atlas/ }).first().click();
	await expect(uma.getByRole('heading', { level: 1 })).toContainText('Quill Atlas');
	await expect(uma.getByTestId('subtitles')).toHaveCount(0);
	for (const url of ['/library/missing-subtitles']) {
		await uma.goto(url);
		await expect(uma).not.toHaveURL(new RegExp(url.replace(/\//g, '\\/') + '$'));
	}
	// A Settings page they may not open shows a note in place of the page.
	await uma.goto('/settings/subtitles');
	await expect(uma.getByRole('heading', { name: "You can't change this" })).toBeVisible();
	for (const path of ['/api/v1/subtitles/missing', '/api/v1/subtitle-sites', '/api/v1/settings/subtitles']) {
		expect((await uma.request.get(path)).status(), path).toBe(403);
	}
	await uma.context().close();
});
