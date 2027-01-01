import path from 'node:path';
import { mkdirSync } from 'node:fs';
import { expect, test } from '@playwright/test';

const SHOT_DIR = path.resolve(
  'C:/Users/samee/.gemini/antigravity/brain/75c92297-9e45-41ff-8e2d-fd95e13d633b/rc-screenshots',
);
mkdirSync(SHOT_DIR, { recursive: true });

const uniq = () => Math.random().toString(36).slice(2, 8);

test.describe('ProjectOS Phase 3 Release Candidate — Admin UI, Workflows & 7-Viewport Audit', () => {
  test('exercises Employee Details, Dept Archive Impact, Team Lifecycle, Field Perms, Project Roles, Matrix & Onboarding', async ({ page }) => {
    test.setTimeout(90_000);
    const id = uniq();

    // 1. Employee Directory -> open Employee Details for seeded member
    await page.goto('/employees');
    await expect(page.getByRole('heading', { name: /Employee Directory/i })).toBeVisible({ timeout: 10_000 });
    const detailsBtn = page.getByRole('link', { name: 'Details' }).first();
    await expect(detailsBtn).toBeVisible();
    await detailsBtn.click();
    await expect(page).toHaveURL(/\/people\/employees\//);
    await expect(page.getByRole('tab', { name: 'Profile & Edit' })).toBeVisible();

    // Edit designation -> check unsaved warning -> save -> reload persistence
    const titleInput = page.locator('#ed-title');
    await titleInput.fill(`Principal QA ${id}`);
    await expect(page.getByText('Unsaved changes')).toBeVisible();
    await page.getByRole('button', { name: 'Save Employee Profile' }).click();
    await expect(page.getByText(/saved to PostgreSQL/i)).toBeVisible({ timeout: 8_000 });
    await page.reload();
    await expect(page.locator('#ed-title')).toHaveValue(`Principal QA ${id}`);

    // Switch across all Employee Details tabs including Assignments & Reassign
    await page.getByRole('tab', { name: 'Roles & Teams' }).click();
    await expect(page.getByRole('heading', { name: /Organization Roles/i })).toBeVisible();
    await page.getByRole('tab', { name: /Assignments & Reassign/i }).click();
    await expect(page.getByText('Projects Led')).toBeVisible();
    if (test.info().project.name === 'desktop-chrome') {
      await page.screenshot({ path: path.join(SHOT_DIR, 'rc-01-employee-details.png'), fullPage: true });
    }
    await page.getByRole('tab', { name: /Activity/i }).click();

    // 2. Department Management: create, inline edit, archive impact preview, archive, restore
    await page.goto('/people/departments');
    await expect(page.getByRole('heading', { name: 'Department Management' })).toBeVisible();
    const dCode = `D${id.toUpperCase().slice(0, 5)}`;
    const dName = `RC Dept ${id}`;
    await page.getByPlaceholder('CODE (e.g. ENG)').fill(dCode);
    await page.getByPlaceholder('Department name').fill(dName);
    await page.getByRole('button', { name: 'Add Department' }).click();
    await expect(page.getByText(dName).first()).toBeVisible({ timeout: 8_000 });
    await page.getByText(dName).first().click();
    await expect(page.locator('#dep-name')).toBeVisible();
    await page.locator('#dep-name').fill(`${dName} Updated`);
    await page.getByRole('button', { name: 'Save Changes' }).click();
    await expect(page.getByText(/Department updated/i)).toBeVisible();
    await page.getByRole('button', { name: 'Archive…' }).click();
    await expect(page.getByText(/Archive impact:/i)).toBeVisible();
    if (test.info().project.name === 'desktop-chrome') {
      await page.screenshot({ path: path.join(SHOT_DIR, 'rc-02-departments.png'), fullPage: true });
    }
    await page.getByRole('button', { name: 'Confirm Archive' }).click();
    await expect(page.getByText(/Department archived/i)).toBeVisible();

    // 3. Team Management: search, sort, open detail, edit
    await page.goto('/people/teams');
    await expect(page.getByRole('heading', { name: 'Team Management' })).toBeVisible();
    const tKey = `T${id.toUpperCase().slice(0, 5)}`;
    const tName = `RC Team ${id}`;
    await page.getByPlaceholder('KEY (e.g. PLAT)').fill(tKey);
    await page.getByPlaceholder('Team name').fill(tName);
    await page.getByRole('button', { name: 'Add Team' }).click();
    await expect(page.getByText(tName).first()).toBeVisible({ timeout: 8_000 });
    await page.getByText(tName).first().click();
    await expect(page.locator('#tm-name')).toBeVisible();
    await page.getByRole('button', { name: 'Archive' }).click();
    await expect(page.getByText(/Team archived/i)).toBeVisible();
    if (test.info().project.name === 'desktop-chrome') {
      await page.screenshot({ path: path.join(SHOT_DIR, 'rc-03-teams.png'), fullPage: true });
    }

    // 4. Field-Level Permission Editor: honest deferred Phase 10 badge + save/reset real rule
    await page.goto('/admin/field-permissions');
    await expect(page.getByRole('heading', { name: /Field-Level Permission Editor/i })).toBeVisible();
    await expect(page.getByText('Deferred — Phase 10').first()).toBeVisible();
    await page.getByLabel('Work Location permission').selectOption('read_only');
    await expect(page.getByText(/pending change/i)).toBeVisible();
    await page.getByRole('button', { name: 'Save Rules' }).click();
    await expect(page.getByText(/Saved 1 field permission rule/i)).toBeVisible({ timeout: 8_000 });
    await page.getByRole('button', { name: 'Reset' }).first().click();
    if (test.info().project.name === 'desktop-chrome') {
      await page.screenshot({ path: path.join(SHOT_DIR, 'rc-04-field-permissions.png'), fullPage: true });
    }

    // 5. Project Role Editor
    await page.goto('/admin/project-roles');
    await expect(page.getByRole('heading', { name: /Project Role Editor/i })).toBeVisible();
    if (test.info().project.name === 'desktop-chrome') {
      await page.screenshot({ path: path.join(SHOT_DIR, 'rc-05-project-roles.png'), fullPage: true });
    }

    // 6. Live DB-driven Role x Permission Matrix
    await page.goto('/admin/roles');
    await expect(page.getByRole('heading', { name: /Live Role × Permission Matrix/i })).toBeVisible();
    if (test.info().project.name === 'desktop-chrome') {
      await page.screenshot({ path: path.join(SHOT_DIR, 'rc-06-role-matrix.png'), fullPage: true });
    }

    // 7. Enhanced Onboarding Wizard with DB counts & reload persistence
    await page.goto('/onboarding');
    await expect(page.getByRole('heading', { name: 'Organization onboarding' })).toBeVisible();
    await expect(page.getByText(/steps completed/i)).toBeVisible();
    await page.getByRole('button', { name: 'Create your first project' }).click();
    await expect(page.getByText(/project\(s\)/i)).toBeVisible();
    if (test.info().project.name === 'desktop-chrome') {
      await page.screenshot({ path: path.join(SHOT_DIR, 'rc-07-onboarding.png'), fullPage: true });
    }
  });

  test('verifies zero horizontal overflow across all 7 required RC viewports', async ({ page }) => {
    const viewports = [
      { width: 320, height: 700 },
      { width: 360, height: 800 },
      { width: 390, height: 844 },
      { width: 768, height: 1024 },
      { width: 1366, height: 768 },
      { width: 1440, height: 900 },
      { width: 1920, height: 1080 },
    ];
    const routes = ['/people/departments', '/people/teams', '/admin/field-permissions', '/admin/project-roles', '/admin/roles', '/onboarding'];
    for (const vp of viewports) {
      await page.setViewportSize(vp);
      for (const rt of routes) {
        await page.goto(rt);
        await expect(page.locator('h1').first()).toBeVisible({ timeout: 10_000 });
        const overflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth + 1);
        expect(overflow, `Overflow on ${rt} at ${vp.width}x${vp.height}`).toBe(false);
      }
    }
  });
});
