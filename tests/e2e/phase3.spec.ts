import { test, expect } from '@playwright/test';

const uniq = () => Math.random().toString(36).slice(2, 8);

test.describe('ProjectOS Phase 3 — Auth, Orgs, RBAC, Security & Regression', () => {
  test('Scenario 1: Register, verify via Local Mail Capture, login, create org & onboarding', async ({ page }) => {
    const id = uniq();
    const email = `e2e.owner.${id}@example.com`;
    const pass = `ProjectOS-E2E-Pass-${id}-2027`;
    const errors: string[] = [];
    page.on('console', (m) => { if (m.type() === 'error') errors.push(m.text()); });

    await page.goto('/register');
    await expect(page.getByRole('heading', { name: 'Create your account' })).toBeVisible();
    await page.fill('#reg-name', 'E2E Founder');
    await page.fill('#reg-email', email);
    await page.fill('#reg-pw', pass);
    await page.fill('#reg-cpw', pass);
    await page.getByRole('checkbox').check();
    await page.getByRole('button', { name: 'Create Account' }).click();
    await expect(page).toHaveURL(/\/verify-email/);

    // Read captured verification URL from Local Mail Capture
    await page.goto('/admin/dev-mail');
    await expect(page.getByText('Verify your ProjectOS email address').first()).toBeVisible();
    const mailCard = page.locator('div', { hasText: email }).filter({ has: page.locator('a[href*="/verify-email?token="]') }).first();
    const verifyHref = await mailCard.locator('a[href*="/verify-email?token="]').first().getAttribute('href');
    expect(verifyHref).toBeTruthy();

    // GET page never auto-consumes; must click Confirm Email Address (POST)
    await page.goto(verifyHref!);
    await page.getByRole('button', { name: 'Confirm Email Address' }).click();
    await expect(page.getByText(/verified/i).first()).toBeVisible();

    // Login with verified credentials
    await page.goto('/login');
    await page.fill('#login-email', email);
    await page.fill('#login-pw', pass);
    await page.getByRole('button', { name: 'Sign In', exact: true }).click();
    await expect(page).toHaveURL(/\/organizations\/choose|\/$/);

    // Create organization & land on 8-step onboarding wizard
    await page.goto('/organizations/new');
    await page.fill('#co-name', `E2E Alpha ${id}`);
    await page.fill('#co-slug', `e2e-alpha-${id}`);
    await page.getByRole('button', { name: 'Create Workspace' }).click();
    await expect(page).toHaveURL(/\/onboarding/);
    await expect(page.getByRole('heading', { name: 'Organization onboarding' })).toBeVisible();
    expect(errors.filter((e) => !e.includes('401'))).toEqual([]);
  });

  test('Scenario 2: Employee directory, bulk CSV dry-run preview & 21 RBAC templates', async ({ page }) => {
    await page.goto('/employees');
    await expect(page.getByRole('heading', { name: /Employee Directory/i })).toBeVisible();
    await page.getByRole('button', { name: 'Validate CSV' }).click();
    await expect(page.getByText(/Valid rows:/i)).toBeVisible();

    await page.goto('/admin/roles');
    await expect(page.getByRole('heading', { name: /Roles & Permissions/i })).toBeVisible();
    await expect(page.getByText('Company Owner').locator('visible=true').first()).toBeVisible();
    await expect(page.getByText('Security Administrator').locator('visible=true').first()).toBeVisible();
  });

  test('Scenario 3: Security settings, active devices, login history & connected accounts', async ({ page }) => {
    await page.goto('/settings/security');
    await expect(page.getByRole('heading', { name: 'Security Settings' })).toBeVisible();
    await page.goto('/settings/devices');
    await expect(page.getByRole('heading', { name: /Active Devices/i })).toBeVisible();
    await page.goto('/settings/login-history');
    await expect(page.getByRole('heading', { name: 'Login History' })).toBeVisible();
    await page.goto('/settings/connected-accounts');
    await expect(page.getByRole('heading', { name: 'Connected Accounts' })).toBeVisible();
    await expect(page.getByText('Pending Creds').first()).toBeVisible();
  });

  test('Scenario 4: Departments, teams, org settings, ownership transfer & immutable audit logs', async ({ page }) => {
    await page.goto('/people/departments');
    await expect(page.getByRole('heading', { name: /Department Management/i })).toBeVisible();
    await page.goto('/people/teams');
    await expect(page.getByRole('heading', { name: /Team Management/i })).toBeVisible();
    await page.goto('/settings/organization');
    await expect(page.getByRole('heading', { name: 'Organization Settings' })).toBeVisible();
    await page.goto('/admin/ownership-transfer');
    await expect(page.getByRole('heading', { name: /Ownership Transfer/i })).toBeVisible();
    await page.goto('/admin/audit-logs');
    await expect(page.getByRole('heading', { name: 'Immutable Audit Logs' })).toBeVisible();
  });

  test('Scenario 5: Standalone auth/error pages render cleanly with zero horizontal overflow', async ({ page }) => {
    const routes = [
      '/welcome', '/forgot-password', '/account-recovery', '/access-denied',
      '/account-suspended', '/session-expired', '/invitations/expired',
      '/invitations/revoked', '/mfa/enroll', '/resend-verification',
    ];
    for (const rt of routes) {
      await page.goto(rt);
      await expect(page.locator('h1').first()).toBeVisible();
      const overflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth + 1);
      expect(overflow, `Horizontal overflow on ${rt}`).toBe(false);
    }
  });
});
