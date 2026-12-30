import { expect, test, type Page } from '@playwright/test';

async function runContractSteps(
    page: Page,
    steps: {
        action: string;
        selector?: string;
        value?: string;
        name?: string;
        file?: { name: string; mime: string; base64: string };
    }[],
) {
    for (const step of steps) {
        const target = page.locator(step.selector || 'html').first(); // a selector means its first match, as querySelector does
        switch (step.action) {
            case 'click':
                await target.click();
                break;
            case 'fill':
                await target.fill(step.value ?? '');
                break;
            case 'upload':
                await page.locator(step.selector!).setInputFiles({
                    name: step.file!.name,
                    mimeType: step.file!.mime,
                    buffer: Buffer.from(step.file!.base64, 'base64'),
                });
                break;
            case 'select':
                await target.selectOption(step.value ?? '');
                break;
            case 'wait_visible':
                await expect(target).toBeVisible();
                break;
            case 'wait_hidden':
                await expect(target).toBeHidden();
                break;
            case 'wait_fn':
                await page.waitForFunction(step.value!);
                break;
            case 'assert_value':
                await expect(target).toHaveValue(step.value ?? '');
                break;
            case 'assert_disabled':
                await expect(target).toBeDisabled();
                break;
            case 'assert_eval':
                expect(await page.evaluate(step.value!)).toBeTruthy();
                break;
            case 'scroll':
                if (step.selector) await target.scrollIntoViewIfNeeded();
                else
                    await page.evaluate(
                        (where) => window.scrollTo(0, where === 'top' ? 0 : document.documentElement.scrollHeight),
                        step.value,
                    );
                break;
            case 'snap':
                break;
            case 'assert_no_overflow':
                expect(
                    await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
                ).toBeTruthy();
                break;
            default:
                throw new Error(`Unknown contract step: ${step.action}`);
        }
    }
}

test('form contract', async ({ page }) => {
    test.setTimeout(300_000);
    const response = await page.request.get('/admin/_contract/manifest.json');
    test.skip(response.status() === 404, 'the contract manifest is off');
    const scenarios = (await response.json()).routes.filter((r: { kind: string }) => r.kind === 'form_scenario');
    const failures: string[] = [];
    for (const scenario of scenarios) {
        try {
            await page.goto(scenario.path);
            await runContractSteps(page, scenario.steps);
        } catch (err) {
            failures.push(`${scenario.name}: ${String(err).split('\n')[0]}`);
        }
    }
    expect(failures).toEqual([]);
});
