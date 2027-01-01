import { test, expect } from '@playwright/test';

const uniq = () => Math.random().toString(36).slice(2, 8);

test.describe('ProjectOS Phase 3 Completion — Virtual WebAuthn & 5-Viewport Audit', () => {
  test('registers and verifies a Passkey via CDP virtual WebAuthn authenticator', async ({ page, browserName }) => {
    test.skip(browserName !== 'chromium', 'CDP virtual authenticator is Chromium-only');

    // Attach Chromium virtual platform authenticator
    const cdp = await page.context().newCDPSession(page);
    await cdp.send('WebAuthn.enable');
    const { authenticatorId } = await cdp.send('WebAuthn.addVirtualAuthenticator', {
      options: {
        protocol: 'ctap2',
        transport: 'internal',
        hasResidentKey: true,
        hasUserVerification: true,
        isUserVerified: true,
      },
    });

    const id = uniq();
    const email = `webauthn.${id}@example.com`;
    const pass = `ProjectOS-Passkey-${id}-2027`;

    const origin = (process.env.E2E_BASE_URL || 'http://localhost:4173').replace('://127.0.0.1:', '://localhost:');
    // Register -> Local Mail Capture -> Verify -> Login (same-origin localhost required by WebAuthn RPID)
    await page.goto(`${origin}/register`);
    await page.fill('#reg-name', 'WebAuthn User');
    await page.fill('#reg-email', email);
    await page.fill('#reg-pw', pass);
    await page.fill('#reg-cpw', pass);
    await page.getByRole('checkbox').check();
    await page.getByRole('button', { name: 'Create Account' }).click();
    await expect(page).toHaveURL(/\/verify-email/);

    await page.goto(`${origin}/admin/dev-mail`);
    const mailCard = page.locator('div', { hasText: email }).filter({ has: page.locator('a[href*="/verify-email?token="]') }).first();
    const verifyHref = await mailCard.locator('a[href*="/verify-email?token="]').first().getAttribute('href');
    const verifyUrl = new URL(verifyHref!, origin);
    await page.goto(`${origin}${verifyUrl.pathname}${verifyUrl.search}`);
    await page.getByRole('button', { name: 'Confirm Email Address' }).click();
    await expect(page.getByText(/verified/i).first()).toBeVisible();

    await page.goto(`${origin}/login`);
    await page.fill('#login-email', email);
    await page.fill('#login-pw', pass);
    await page.getByRole('button', { name: 'Sign In', exact: true }).click();
    await expect(page).toHaveURL(/\/organizations\/choose|\/$/);

    // Register passkey via virtual authenticator
    await page.goto(`${origin}/passkeys/register`);
    await page.fill('#pk-name', `Virtual Key ${id}`);
    await page.getByRole('button', { name: /Register New Passkey/i }).click();
    await expect(page.getByText(/registered and verified by server/i)).toBeVisible({ timeout: 10_000 });

    // Sign out via Security Settings / logout-all API and sign back in with Passkey!
    await page.goto(`${origin}/settings/devices`);
    await page.getByRole('button', { name: /Sign Out All Devices/i }).click();
    await expect(page.getByText(/All sessions revoked/i)).toBeVisible({ timeout: 5_000 });
    await page.goto(`${origin}/passkeys/register`);
    await page.fill('#pk-email', email);
    await page.getByRole('button', { name: /Sign In with Passkey/i }).click();
    await expect(page).toHaveURL(/\/organizations\/choose|\/$/, { timeout: 10_000 });

    await cdp.send('WebAuthn.removeVirtualAuthenticator', { authenticatorId });
  });

  test('verifies zero horizontal overflow & clean Hindi/Punjabi rendering across 5 viewports', async ({ page }) => {
    const viewports = [
      { width: 1440, height: 900, label: 'desktop' },
      { width: 1366, height: 768, label: 'laptop' },
      { width: 768, height: 1024, label: 'tablet' },
      { width: 390, height: 844, label: 'mobile' },
      { width: 360, height: 800, label: 'small-mobile' },
    ];
    for (const vp of viewports) {
      await page.setViewportSize({ width: vp.width, height: vp.height });
      for (const rt of ['/welcome', '/login', '/register', '/settings/security', '/admin/roles']) {
        await page.goto(rt);
        await expect(page.locator('h1').first()).toBeVisible();
        const overflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth + 1);
        expect(overflow, `Overflow on ${rt} at ${vp.label} (${vp.width}x${vp.height})`).toBe(false);
      }
      await page.goto('/welcome');
      await expect(page.getByText('हिन्दी')).toBeVisible();
      await expect(page.getByText('ਪੰਜਾਬੀ')).toBeVisible();
    }
  });
});
