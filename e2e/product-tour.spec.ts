import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';

test('product tour starts via ?tour=1, steps through auto & custom targets, and passes axe', async ({ page }) => {
    await page.goto('/admin?tour=1', { waitUntil: 'networkidle' });

    const dialog = page.getByRole('dialog');
    await expect(dialog).toBeVisible();
    await expect(dialog.getByRole('heading')).toContainText('Welcome to Asaka');

    // Verify zero serious/critical axe violations while the tour overlay is open.
    const axe = await new AxeBuilder({ page }).disableRules(['color-contrast']).analyze();
    const serious = axe.violations.filter((v) => v.impact === 'serious' || v.impact === 'critical');
    expect(serious).toEqual([]);

    // Step 2: auto-generated sidebar step
    await dialog.getByRole('button', { name: 'Next' }).click();
    await expect(dialog.getByRole('heading')).toHaveText('Navigation');

    // Step 3: custom Orders step injected via TourConfig.Steps
    await dialog.getByRole('button', { name: 'Next' }).click();
    await expect(dialog.getByRole('heading')).toHaveText('Orders Resource');

    // Back returns to Navigation
    await dialog.getByRole('button', { name: 'Back' }).click();
    await expect(dialog.getByRole('heading')).toHaveText('Navigation');

    // Escape closes the tour and records completion in localStorage
    await page.keyboard.press('Escape');
    await expect(dialog).toBeHidden();
    const doneFlag = await page.evaluate(() => window.localStorage.getItem('asaka_tour:admin:v1'));
    expect(doneFlag).toBe('done');
});

test('product tour can be replayed on a resource page and highlights create/search controls', async ({ page }) => {
    await page.goto('/admin/orders', { waitUntil: 'networkidle' });

    const replayBtn = page.getByRole('button', { name: 'Product tour' });
    await expect(replayBtn).toBeVisible();
    await replayBtn.click();

    const dialog = page.getByRole('dialog');
    await expect(dialog).toBeVisible();

    const seenHeadings: string[] = [];
    for (let i = 0; i < 12; i++) {
        const heading = (await dialog.getByRole('heading').textContent())?.trim() ?? '';
        seenHeadings.push(heading);
        const doneBtn = dialog.getByRole('button', { name: 'Done' });
        if (await doneBtn.isVisible()) {
            await doneBtn.click();
            break;
        }
        await dialog.getByRole('button', { name: 'Next' }).click();
    }

    await expect(dialog).toBeHidden();
    expect(seenHeadings).toContain('Create New Record');
    expect(seenHeadings).toContain('Search & Filters');
});
