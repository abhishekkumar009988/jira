import path from 'node:path';
import { mkdirSync } from 'node:fs';
import { expect, test } from '@playwright/test';

const SHOT_DIR = path.resolve(
  'C:/Users/samee/.gemini/antigravity/brain/75c92297-9e45-41ff-8e2d-fd95e13d633b/verification-screenshots',
);
mkdirSync(SHOT_DIR, { recursive: true });

test.describe('ProjectOS Phase 2 — 20 Screenshots & Multi-Session WebSocket Acceptance', () => {
  test('captures all implemented screens & verifies dual-session WebSocket real-time sync', async ({ browser }) => {
    test.skip(test.info().project.name !== 'desktop-chrome', 'Full 20-shot suite runs once under desktop-chrome project');
    test.setTimeout(120_000);

    const ctx1 = await browser.newContext({ viewport: { width: 1440, height: 900 } });
    const ctx2 = await browser.newContext({ viewport: { width: 1440, height: 900 } });
    const p1 = await ctx1.newPage();
    const p2 = await ctx2.newPage();

    const errors: string[] = [];
    p1.on('console', (m) => {
      if (m.type() === 'error') errors.push(m.text());
    });

    // 01. Owner Dashboard Light
    await p1.goto('/', { waitUntil: 'domcontentloaded' });
    await expect(p1.getByRole('heading', { name: 'Company Owner Overview' })).toBeVisible({ timeout: 15_000 });
    await expect(p1.getByText('connected', { exact: true }).first()).toBeVisible({ timeout: 10_000 });
    await p1.waitForTimeout(500);
    await p1.screenshot({ path: path.join(SHOT_DIR, '01-owner-dashboard-light.png'), fullPage: true });

    // 02. Owner Dashboard Dark
    await p1.getByRole('button', { name: /theme:/i }).click();
    await expect(p1.locator('html')).toHaveAttribute('data-theme', 'dark');
    await p1.waitForTimeout(400);
    await p1.screenshot({ path: path.join(SHOT_DIR, '02-owner-dashboard-dark.png'), fullPage: true });
    // return to light
    await p1.getByRole('button', { name: /theme:/i }).click();
    await p1.getByRole('button', { name: /theme:/i }).click();
    await expect(p1.locator('html')).toHaveAttribute('data-theme', 'light');

    // 03. Developer Dashboard
    await p1.goto('/dashboards/developer', { waitUntil: 'domcontentloaded' });
    await expect(p1.getByRole('heading', { name: 'Developer Workspace' })).toBeVisible();
    await p1.screenshot({ path: path.join(SHOT_DIR, '03-developer-dashboard.png'), fullPage: true });

    // 04. Project Manager Dashboard
    await p1.goto('/dashboards/pm', { waitUntil: 'domcontentloaded' });
    await expect(p1.getByRole('heading', { name: 'Project Manager Dashboard' })).toBeVisible();
    await p1.screenshot({ path: path.join(SHOT_DIR, '04-pm-dashboard.png'), fullPage: true });

    // 05. Client Dashboard Preview
    await p1.goto('/client-portal', { waitUntil: 'domcontentloaded' });
    await expect(p1.getByRole('heading', { name: 'Client Portal Preview' })).toBeVisible();
    await p1.screenshot({ path: path.join(SHOT_DIR, '05-client-dashboard-preview.png'), fullPage: true });

    // 06. Project List
    await p1.goto('/projects', { waitUntil: 'domcontentloaded' });
    await expect(p1.getByText('Star Investigator')).toBeVisible();
    await p1.screenshot({ path: path.join(SHOT_DIR, '06-project-list.png'), fullPage: true });

    // 07. Create Project modal
    await p1.getByRole('button', { name: 'Create Project' }).click();
    await p1.getByRole('tab', { name: 'Project' }).click();
    await expect(p1.getByLabel('Project Key')).toBeVisible();
    await p1.screenshot({ path: path.join(SHOT_DIR, '07-create-project-modal.png') });
    await p1.keyboard.press('Escape');

    // 08. Project Details
    await p1.goto('/projects/STAR', { waitUntil: 'domcontentloaded' });
    await expect(p1.getByRole('heading', { name: 'Star Investigator' })).toBeVisible();
    await p1.screenshot({ path: path.join(SHOT_DIR, '08-project-details.png'), fullPage: true });

    // 09. Task List
    await p1.goto('/work-items', { waitUntil: 'domcontentloaded' });
    await expect(p1.getByText('PAN holder name extraction failure')).toBeVisible();
    await p1.screenshot({ path: path.join(SHOT_DIR, '09-task-list.png'), fullPage: true });

    // 10. Create Task modal
    await p1.getByRole('button', { name: 'Create Work Item' }).click();
    await expect(p1.getByLabel('Summary')).toBeVisible();
    await p1.screenshot({ path: path.join(SHOT_DIR, '10-create-task-modal.png') });
    await p1.keyboard.press('Escape');

    // 11. Task Detail Drawer
    await p1.getByText('PAN holder name extraction failure').click();
    const drawer = p1.getByRole('dialog');
    await expect(drawer.getByText('STAR-501')).toBeVisible();
    await p1.screenshot({ path: path.join(SHOT_DIR, '11-task-detail-drawer.png') });
    await p1.keyboard.press('Escape');

    // DUAL-SESSION REAL-TIME WEBSOCKET TEST (Session 2 watches /boards while Session 1 moves STAR-503!)
    await p2.goto('/boards', { waitUntil: 'domcontentloaded' });
    await expect(p2.getByRole('heading', { name: 'Portfolio Delivery Board' })).toBeVisible();
    await expect(p2.getByText('connected', { exact: true }).first()).toBeVisible({ timeout: 10_000 });

    // 12. Kanban Board before move
    await p1.goto('/boards', { waitUntil: 'domcontentloaded' });
    await expect(p1.getByRole('heading', { name: 'Portfolio Delivery Board' })).toBeVisible();
    await p1.screenshot({ path: path.join(SHOT_DIR, '12-kanban-board.png') });

    // Move STAR-502 from Code Review -> Ready for QA via keyboard/button control
    const startMs = Date.now();
    await p1.getByRole('button', { name: 'Move STAR-502 to next column' }).click();
    await expect(p1.getByText(/Moved STAR-502 to Ready for QA/i)).toBeVisible({ timeout: 8_000 });
    // Session 2 MUST receive the WebSocket outbox event & auto-refresh into Ready for QA!
    const readyForQAColP2 = p2.locator('section[aria-label^="Ready for QA"]');
    await expect(readyForQAColP2.getByText('STAR-502')).toBeVisible({ timeout: 10_000 });
    const wsLatencyMs = Date.now() - startMs;
    console.log(`REALTIME_WS_SYNC_LATENCY_MS=${wsLatencyMs}`);

    // 13. Kanban after movement
    await p1.screenshot({ path: path.join(SHOT_DIR, '13-kanban-after-move.png') });

    // Move STAR-502 back to Code Review so dev DB stays tidy
    await p1.getByRole('button', { name: 'Move STAR-502 to previous column' }).click();
    await expect(p1.getByText(/Moved STAR-502 to Code Review/i)).toBeVisible({ timeout: 8_000 });

    // 14. Search Results (Command Palette)
    await p1.keyboard.press('Control+k');
    const searchInput = p1.getByPlaceholder(/Type STAR-501/i);
    await searchInput.fill('PAN');
    await expect(p1.getByRole('dialog').getByText('STAR-501')).toBeVisible({ timeout: 6_000 });
    await p1.screenshot({ path: path.join(SHOT_DIR, '14-search-results.png') });
    await p1.keyboard.press('Escape');

    // 15. Notification Center
    await p1.goto('/notifications', { waitUntil: 'domcontentloaded' });
    await expect(p1.getByRole('heading', { name: /Notifications & Inbox/i })).toBeVisible();
    await p1.screenshot({ path: path.join(SHOT_DIR, '15-notifications.png'), fullPage: true });

    // 16. Personal Settings
    await p1.goto('/settings/profile', { waitUntil: 'domcontentloaded' });
    await expect(p1.getByRole('heading', { name: 'Personal Settings' })).toBeVisible();
    await p1.screenshot({ path: path.join(SHOT_DIR, '16-settings.png'), fullPage: true });

    // 17. Diagnostics
    await p1.goto('/admin/diagnostics', { waitUntil: 'domcontentloaded' });
    await expect(p1.getByRole('heading', { name: 'System Diagnostics' })).toBeVisible();
    await expect(p1.getByText(/Transactional Outbox/i)).toBeVisible();
    await p1.screenshot({ path: path.join(SHOT_DIR, '17-diagnostics.png'), fullPage: true });

    // 18. Mobile Dashboard (390x844)
    const mobCtx = await browser.newContext({ viewport: { width: 390, height: 844 } });
    const mob = await mobCtx.newPage();
    await mob.goto('/', { waitUntil: 'domcontentloaded' });
    await expect(mob.getByRole('heading', { name: 'Company Owner Overview' })).toBeVisible({ timeout: 15_000 });
    await mob.waitForTimeout(400);
    await mob.screenshot({ path: path.join(SHOT_DIR, '18-mobile-dashboard.png'), fullPage: true });

    // 19. Mobile Task Details
    await mob.goto('/work-items?item=STAR-501', { waitUntil: 'domcontentloaded' });
    await expect(mob.getByRole('dialog').getByText('STAR-501')).toBeVisible();
    await mob.screenshot({ path: path.join(SHOT_DIR, '19-mobile-task-details.png') });

    // 20. Tablet Dashboard (768x1024)
    const tabCtx = await browser.newContext({ viewport: { width: 768, height: 1024 } });
    const tab = await tabCtx.newPage();
    await tab.goto('/', { waitUntil: 'domcontentloaded' });
    await expect(tab.getByRole('heading', { name: 'Company Owner Overview' })).toBeVisible({ timeout: 15_000 });
    await tab.waitForTimeout(400);
    await tab.screenshot({ path: path.join(SHOT_DIR, '20-tablet-dashboard.png'), fullPage: true });

    // Extra responsive overflow checks across 320px, 360px, 412px, 1024px, 1280px, 1920px, 2560px
    for (const width of [320, 360, 412, 1024, 1280, 1920, 2560]) {
      await mob.setViewportSize({ width, height: 900 });
      await mob.goto('/', { waitUntil: 'domcontentloaded' });
      await expect(mob.getByRole('heading', { name: 'Company Owner Overview' })).toBeVisible({ timeout: 15_000 });
      const overflow = await mob.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth);
      expect(overflow, `horizontal overflow at width ${width}px`).toBe(false);
    }

    expect(errors, `console errors during full suite: ${errors.join(' | ')}`).toEqual([]);

    await ctx1.close();
    await ctx2.close();
    await mobCtx.close();
    await tabCtx.close();
  });
});
