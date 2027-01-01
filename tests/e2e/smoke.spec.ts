import { expect, test } from '@playwright/test';

test.describe('ProjectOS Phase 2 Full E2E Verification', () => {
  test('renders Owner Overview with live DB KPIs, charts, and zero overflow', async ({ page }) => {
    const consoleErrors: string[] = [];
    const failedResponses: string[] = [];
    page.on('console', (msg) => {
      if (msg.type() === 'error') consoleErrors.push(msg.text());
    });
    page.on('response', (res) => {
      if (res.status() >= 400 && !res.url().includes('/favicon.ico')) {
        failedResponses.push(`${res.status()} ${res.url()}`);
      }
    });

    await page.goto('/', { waitUntil: 'domcontentloaded' });
    await expect(page.getByRole('heading', { name: 'Company Owner Overview' })).toBeVisible({ timeout: 15_000 });
    await expect(page.getByText('Development Workspace')).toBeVisible();
    await expect(page.getByText('Star Investigator')).toBeVisible();
    await expect(page.getByText('Plantit Garden')).toBeVisible();
    await expect(page.getByText('Survey Billing')).toBeVisible();
    await expect(page.getByText('HRM Portal')).toBeVisible();
    await expect(page.getByText('SecureExam')).toBeVisible();
    if (test.info().project.name !== 'mobile') {
      await expect(page.getByText('connected', { exact: true }).first()).toBeVisible({ timeout: 10_000 });
    }

    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth > document.documentElement.clientWidth,
    );
    expect(overflow, 'horizontal page overflow detected').toBe(false);
    expect(failedResponses, `failed network responses: ${failedResponses.join(', ')}`).toEqual([]);
    expect(consoleErrors, `console errors: ${consoleErrors.join(' | ')}`).toEqual([]);

    if (test.info().project.name === 'desktop-chrome') {
      await page.screenshot({ path: 'test-results/overview-desktop-light.png', fullPage: true });
    } else if (test.info().project.name === 'mobile') {
      await page.screenshot({ path: 'test-results/overview-mobile.png', fullPage: true });
    }
  });

  test('navigates Projects, toggles grid/list, and persists STAR-501 comment across reload', async ({ page }) => {
    await page.goto('/projects');
    await expect(page.getByRole('heading', { name: 'Projects' })).toBeVisible();
    await expect(page.getByText('STAR', { exact: true }).first()).toBeVisible();
    await page.getByRole('button', { name: 'Grid view' }).click();
    await expect(page.getByText('Star Investigator')).toBeVisible();
    await page.getByRole('button', { name: 'List view' }).click();

    await page.goto('/work-items');
    await page.getByText('PAN holder name extraction failure').click();
    const drawer = page.getByRole('dialog');
    await expect(drawer).toBeVisible();
    await expect(drawer.getByText('STAR-501')).toBeVisible();

    if (test.info().project.name === 'desktop-chrome') {
      const marker = 'Playwright persistence verification OK';
      await drawer.getByRole('tab', { name: /Comments/i }).click();
      await drawer.getByLabel('Add internal comment').fill(marker);
      await drawer.getByRole('button', { name: 'Post comment' }).click();
      await expect(drawer.getByText(marker).first()).toBeVisible();

      await page.reload();
      await page.getByText('PAN holder name extraction failure').click();
      const reloadedDrawer = page.getByRole('dialog');
      await reloadedDrawer.getByRole('tab', { name: /Comments/i }).click();
      await expect(reloadedDrawer.getByText(marker).first()).toBeVisible();
    }
  });

  test('verifies 8-column Kanban board, Diagnostics, Showcase scripts, Dark Mode, and preview routes', async ({ page }) => {
    await page.goto('/boards');
    await expect(page.getByRole('heading', { name: 'Portfolio Delivery Board' })).toBeVisible();
    for (const col of ['Backlog', 'To Do', 'In Progress', 'Code Review', 'Ready for QA', 'Testing', 'Ready for Release', 'Done']) {
      await expect(page.getByRole('heading', { name: col, exact: true })).toBeVisible();
    }
    const overflowBoard = await page.evaluate(
      () => document.documentElement.scrollWidth > document.documentElement.clientWidth,
    );
    expect(overflowBoard, 'kanban board caused page-level horizontal overflow').toBe(false);
    if (test.info().project.name === 'desktop-chrome') {
      await page.screenshot({ path: 'test-results/kanban-desktop.png', fullPage: false });
    }

    await page.goto('/admin/diagnostics');
    await expect(page.getByRole('heading', { name: 'System Diagnostics' })).toBeVisible();
    await expect(page.getByText('PostgreSQL 17', { exact: true })).toBeVisible();
    await expect(page.getByText('disabled', { exact: true }).first()).toBeVisible();

    await page.goto('/showcase');
    await page.getByRole('tab', { name: /Typography & Scripts/i }).click();
    await expect(page.getByText(/हिन्दी:/)).toBeVisible();
    await expect(page.getByText(/ਪੰਜਾਬੀ:/)).toBeVisible();

    await page.keyboard.press('Control+k');
    await expect(page.getByRole('heading', { name: 'Command Palette' })).toBeVisible();
    await page.keyboard.press('Escape');

    const themeBtn = page.getByRole('button', { name: /theme:/i });
    await themeBtn.click();
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
    if (test.info().project.name === 'desktop-chrome') {
      await page.goto('/', { waitUntil: 'domcontentloaded' });
      await expect(page.getByRole('heading', { name: 'Company Owner Overview' })).toBeVisible();
      await page.screenshot({ path: 'test-results/overview-desktop-dark.png', fullPage: true });
    }

    for (const route of ['/backlog', '/sprints', '/finance', '/subscriptions', '/ai/assistant', '/engineering/repositories', '/integrations/mcp', '/admin/backup', '/admin/recycle-bin']) {
      await page.goto(route);
      await expect(page.locator('main h1')).toBeVisible();
    }
  });
});
