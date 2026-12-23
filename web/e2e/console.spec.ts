import { expect, test } from '@playwright/test';

import { totp } from './totp';

const ADMIN_EMAIL = process.env.E2E_ADMIN_EMAIL ?? 'admin@example.test';
const ADMIN_PASSWORD = process.env.E2E_ADMIN_PASSWORD ?? 'E2E-senha-longa-123';
const ORG_SLUG = process.env.E2E_ORG_SLUG ?? 'demo';

// One database, ordered flows: calendar → public booking → MFA (which changes
// the admin login for every later test).
test.describe.serial('Entretempo console', () => {
  test('login and calendar views', async ({ page }) => {
    await page.goto('/');
    await page.getByLabel('E-mail').fill(ADMIN_EMAIL);
    await page.getByLabel('Senha').fill(ADMIN_PASSWORD);
    await page.getByRole('button', { name: 'Entrar' }).click();
    await expect(page.getByText(`${ADMIN_EMAIL} · admin · org 1`)).toBeVisible();

    await page.getByRole('button', { name: 'Semana' }).click();
    await expect(page.locator('.calendar-week')).toBeVisible();
    const next = page.getByRole('button', { name: 'Próximo' });
    const before = await page.locator('span.mono').filter({ hasText: /^\d{4}-\d{2}-\d{2}$/ }).innerText();
    await next.click();
    const after = await page.locator('span.mono').filter({ hasText: /^\d{4}-\d{2}-\d{2}$/ }).innerText();
    expect(after).not.toBe(before);

    await page.getByRole('button', { name: 'Mês' }).click();
    await expect(page.locator('.cal-cell')).toHaveCount(42);

    await page.getByRole('button', { name: 'Prévia' }).click();
    await expect(page.locator('.admin-list li').filter({ hasText: '→' }).first()).toBeVisible();
  });

  test('public booking, manage and cancel', async ({ page }) => {
    await page.goto('/');
    const booking = page.getByRole('region', { name: 'Reservar' });
    await booking.getByLabel('Organização (slug)').fill(ORG_SLUG);
    await booking.getByRole('button', { name: 'Carregar catálogo' }).click();

    const selects = booking.locator('select');
    await expect(selects).toHaveCount(2);
    await selects.nth(0).selectOption({ index: 0 });
    await selects.nth(1).selectOption({ index: 0 });

    const day = new Date(Date.now() + 10 * 86_400_000).toISOString().slice(0, 10);
    await booking.getByLabel('Data').fill(day);
    await booking.getByRole('button', { name: 'Ver horários' }).click();
    const slot = booking.locator('.slots button').first();
    await expect(slot).toBeVisible();
    await slot.click();

    await booking.getByRole('button', { name: /^Reservar / }).click();
    await expect(page.locator('.notice')).toContainText('Reserva criada');

    const manage = page.getByRole('region', { name: 'Gerenciar reserva' });
    const token = manage.getByLabel('Token de gerenciamento');
    await expect(token).not.toHaveValue('');
    await manage.getByRole('button', { name: 'Carregar reserva' }).click();
    await expect(manage.locator('dl.booking')).toContainText('confirmed');
    await manage.getByRole('button', { name: 'Cancelar reserva' }).click();
    await expect(manage.locator('dl.booking')).toContainText('cancelled');
  });

  test('MFA enrollment, logout and challenge login', async ({ page }) => {
    await page.goto('/');
    await page.getByLabel('E-mail').fill(ADMIN_EMAIL);
    await page.getByLabel('Senha').fill(ADMIN_PASSWORD);
    await page.getByRole('button', { name: 'Entrar' }).click();
    await expect(page.getByText(`${ADMIN_EMAIL} · admin · org 1`)).toBeVisible();

    const admin = page.getByRole('region', { name: 'Administração' });
    await admin.getByRole('button', { name: 'Iniciar inscrição MFA' }).click();
    const secretLine = admin.locator('p.mono', { hasText: 'Segredo TOTP:' });
    await expect(secretLine).toBeVisible();
    const secret = (await secretLine.innerText()).split(':')[1].trim();

    await admin.getByLabel('Código MFA').first().fill(totp(secret));
    await admin.getByRole('button', { name: 'Ativar MFA', exact: true }).click();
    await expect(admin.getByText(/MFA ativado/)).toBeVisible();
    await expect(admin.locator('.admin-list li').first()).toContainText('-');

    await page.getByRole('button', { name: 'Sair' }).click();
    await page.getByLabel('E-mail').fill(ADMIN_EMAIL);
    await page.getByLabel('Senha').fill(ADMIN_PASSWORD);
    await page.getByRole('button', { name: 'Entrar' }).click();

    const challenge = page.getByLabel('Código MFA');
    await expect(challenge).toBeVisible();
    await challenge.fill(totp(secret, 1));
    await page.getByRole('button', { name: 'Verificar' }).click();
    await expect(page.getByText(`${ADMIN_EMAIL} · admin · org 1`)).toBeVisible();
  });
});
