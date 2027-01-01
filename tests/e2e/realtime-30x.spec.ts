import { expect, test } from '@playwright/test';

// Deterministic 30-repetition dual-session STAR-502 Kanban realtime sync verification.
// Both API (in-process outbox + Redis subscriber) and standalone cmd/worker (Redis publisher)
// stay active simultaneously throughout all 30 repetitions.
test.describe('ProjectOS RC3 — 30x Dual-Session Realtime Fanout Stress Verification', () => {
  test('synchronizes STAR-502 across 30 consecutive back-and-forth moves with zero misses or duplicates', async ({ browser }) => {
    test.setTimeout(180_000);
    if (test.info().project.name !== 'desktop-chrome') {
      test.skip(true, '30x stress benchmark runs once on desktop-chrome');
    }

    const ctx1 = await browser.newContext({ viewport: { width: 1440, height: 900 } });
    const ctx2 = await browser.newContext({ viewport: { width: 1440, height: 900 } });
    const p1 = await ctx1.newPage();
    const p2 = await ctx2.newPage();

    await p1.goto('/boards', { waitUntil: 'domcontentloaded' });
    await p2.goto('/boards', { waitUntil: 'domcontentloaded' });
    await expect(p1.getByRole('heading', { name: 'Portfolio Delivery Board' })).toBeVisible({ timeout: 15_000 });
    await expect(p2.getByRole('heading', { name: 'Portfolio Delivery Board' })).toBeVisible({ timeout: 15_000 });
    await expect(p1.getByText('connected', { exact: true }).first()).toBeVisible({ timeout: 10_000 });
    await expect(p2.getByText('connected', { exact: true }).first()).toBeVisible({ timeout: 10_000 });

    const codeReviewP2 = p2.locator('section[aria-label^="Code Review"]');
    const readyForQAP2 = p2.locator('section[aria-label^="Ready for QA"]');
    const latencies: number[] = [];
    let misses = 0;
    let duplicates = 0;

    // Ensure starting state is Code Review
    const inReady = await p1.locator('section[aria-label^="Ready for QA"]').getByText('STAR-502').count();
    if (inReady > 0) {
      await p1.getByRole('button', { name: 'Move STAR-502 to previous column' }).click();
      await expect(codeReviewP2.getByText('STAR-502')).toBeVisible({ timeout: 10_000 });
    }

    const totalReps = 30;
    for (let i = 1; i <= totalReps; i++) {
      const toNext = i % 2 === 1;
      const btnName = toNext ? 'Move STAR-502 to next column' : 'Move STAR-502 to previous column';
      const targetColP2 = toNext ? readyForQAP2 : codeReviewP2;
      const sourceColP2 = toNext ? codeReviewP2 : readyForQAP2;

      const t0 = Date.now();
      await p1.getByRole('button', { name: btnName }).click();
      try {
        await expect(targetColP2.getByText('STAR-502')).toBeVisible({ timeout: 8_000 });
        const dt = Date.now() - t0;
        latencies.push(dt);
      } catch {
        misses++;
        continue;
      }

      const targetCount = await targetColP2.getByText('STAR-502').count();
      const sourceCount = await sourceColP2.getByText('STAR-502').count();
      if (targetCount !== 1 || sourceCount !== 0) {
        duplicates++;
      }
    }

    const sorted = [...latencies].sort((a, b) => a - b);
    const min = sorted[0] ?? 0;
    const max = sorted[sorted.length - 1] ?? 0;
    const avg = sorted.length ? Math.round(sorted.reduce((s, v) => s + v, 0) / sorted.length) : 0;
    const median = sorted[Math.floor(sorted.length / 2)] ?? 0;
    const p95 = sorted[Math.min(Math.floor(sorted.length * 0.95), sorted.length - 1)] ?? 0;

    console.log(`REALTIME_30X_SUMMARY=reps=${totalReps},ok=${latencies.length},misses=${misses},duplicates=${duplicates},minMs=${min},medianMs=${median},avgMs=${avg},p95Ms=${p95},maxMs=${max}`);

    await ctx1.close();
    await ctx2.close();

    expect(misses).toBe(0);
    expect(duplicates).toBe(0);
    expect(latencies.length).toBe(totalReps);
  });
});
