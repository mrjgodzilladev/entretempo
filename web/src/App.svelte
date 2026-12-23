<script lang="ts">
  import { onMount } from 'svelte';

  import * as api from './api';
  import { detectLocale, t } from './messages';

  const locale = detectLocale();

  let me = $state<api.Me | null>(null);
  let email = $state('admin@bench.test');
  let password = $state('');

  let orgSlug = $state('bench-a');
  let services = $state<api.ServiceItem[]>([]);
  let providers = $state<api.Professional[]>([]);
  let serviceId = $state('');
  let providerId = $state('');
  let date = $state('2027-01-05');
  let slots = $state<api.Slot[]>([]);
  let selectedStart = $state('');
  let customerName = $state('Cliente Fictício');
  let customerEmail = $state('cliente-ficticio@example.test');

  let manageToken = $state('');
  let managed = $state<api.Booking | null>(null);
  let newDate = $state('2027-01-06');
  let newSlots = $state<api.Slot[]>([]);
  let selectedNewStart = $state('');

  let busy = $state(false);
  let error = $state('');
  let notice = $state('');

  onMount(async () => {
    try {
      me = await api.me();
    } catch {
      me = null;
    }
  });

  async function guard(fn: () => Promise<void>): Promise<void> {
    busy = true;
    error = '';
    notice = '';
    try {
      await fn();
    } catch (e) {
      if (e instanceof api.ApiError && e.status === 409) {
        error = `${t(locale, 'conflict')} (${e.message})`;
      } else {
        error = e instanceof Error ? e.message : String(e);
      }
    } finally {
      busy = false;
    }
  }

  const doLogin = () =>
    guard(async () => {
      await api.login(email, password);
      me = await api.me();
    });

  const doLogout = () =>
    guard(async () => {
      await api.logout();
      me = null;
    });

  const loadCatalog = () =>
    guard(async () => {
      services = await api.services(orgSlug);
      serviceId = services[0] ? String(services[0].id) : '';
      providers = [];
      providerId = '';
      slots = [];
      selectedStart = '';
      if (serviceId) {
        providers = await api.providers(orgSlug, Number(serviceId));
        providerId = providers[0] ? String(providers[0].id) : '';
      }
    });

  const onServiceChange = () =>
    guard(async () => {
      slots = [];
      selectedStart = '';
      providerId = '';
      if (!serviceId) {
        providers = [];
        return;
      }
      providers = await api.providers(orgSlug, Number(serviceId));
      providerId = providers[0] ? String(providers[0].id) : '';
    });

  const loadSlots = () =>
    guard(async () => {
      selectedStart = '';
      if (!serviceId || !providerId) {
        return;
      }
      const result = await api.availability(orgSlug, Number(serviceId), Number(providerId), date);
      slots = result.slots;
    });

  const book = () =>
    guard(async () => {
      if (!selectedStart) {
        return;
      }
      const result = await api.createBooking(orgSlug, {
        serviceId: Number(serviceId),
        providerId: Number(providerId),
        start: selectedStart,
        name: customerName,
        email: customerEmail,
      });
      if (result.manage_token) {
        manageToken = result.manage_token;
      }
      notice = `${t(locale, 'booked')}: #${result.booking.id}${result.replayed ? ' (replay)' : ''}`;
      slots = [];
    });

  const loadManaged = () =>
    guard(async () => {
      managed = await api.manage(orgSlug, manageToken);
      newSlots = [];
    });

  const cancelManaged = () =>
    guard(async () => {
      managed = await api.cancelManaged(orgSlug, manageToken);
      notice = `${t(locale, 'cancel')}: ${managed.status}`;
    });

  const loadNewSlots = () =>
    guard(async () => {
      if (!managed) {
        return;
      }
      const result = await api.availability(orgSlug, managed.service_id, managed.provider_id, newDate);
      newSlots = result.slots;
    });

  const reschedule = () =>
    guard(async () => {
      if (!selectedNewStart) {
        return;
      }
      const result = await api.rescheduleManaged(orgSlug, manageToken, selectedNewStart);
      managed = result.booking;
      if (result.manage_token) {
        manageToken = result.manage_token;
      }
      newSlots = [];
      selectedNewStart = '';
      notice = `${t(locale, 'reschedule')}: ${managed.start_at}`;
    });

  const fmt = (iso: string): string =>
    new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(iso));
</script>

<main>
  <header>
    <p class="eyebrow">{t(locale, 'foundation')}</p>
    <h1>{t(locale, 'title')}</h1>
    <p class="tagline">
      {t(locale, 'yourTime')} · <span class="mono">{Intl.DateTimeFormat().resolvedOptions().timeZone}</span>
    </p>
  </header>

  <section aria-labelledby="auth-title">
    <h2 id="auth-title">{t(locale, 'loggedAs')}</h2>
    {#if me}
      <p>
        <span class="mono">{me.email}</span> · {me.role} · org {me.organization_id}
        <button onclick={doLogout}>{t(locale, 'logout')}</button>
      </p>
    {:else}
      <div class="row">
        <label>{t(locale, 'email')}<input type="email" bind:value={email} autocomplete="username" /></label>
        <label>{t(locale, 'password')}<input type="password" bind:value={password} autocomplete="current-password" /></label>
        <button onclick={doLogin}>{t(locale, 'login')}</button>
      </div>
    {/if}
  </section>

  <section aria-labelledby="book-title">
    <h2 id="book-title">{t(locale, 'book')}</h2>
    <div class="row">
      <label>{t(locale, 'org')}<input bind:value={orgSlug} /></label>
      <button onclick={loadCatalog}>{t(locale, 'loadCatalog')}</button>
    </div>

    {#if services.length > 0}
      <div class="row">
        <label>
          {t(locale, 'service')}
          <select bind:value={serviceId} onchange={onServiceChange}>
            {#each services as item (item.id)}
              <option value={String(item.id)}>{item.name} · {item.duration_minutes} min</option>
            {/each}
          </select>
        </label>
        <label>
          {t(locale, 'provider')}
          <select bind:value={providerId}>
            {#each providers as item (item.id)}
              <option value={String(item.id)}>{item.display_name} · {item.timezone}</option>
            {/each}
          </select>
        </label>
        <label>{t(locale, 'date')}<input type="date" bind:value={date} /></label>
        <button onclick={loadSlots}>{t(locale, 'loadSlots')}</button>
      </div>

      {#if slots.length > 0}
        <h3>{t(locale, 'slots')}</h3>
        <ul class="slots">
          {#each slots as slot (slot.start)}
            <li>
              <button aria-pressed={selectedStart === slot.start} class={selectedStart === slot.start ? "selected" : ""} onclick={() => (selectedStart = slot.start)}>
                {fmt(slot.start)}
              </button>
            </li>
          {/each}
        </ul>
      {:else}
        <p class="muted">{t(locale, 'noSlots')}</p>
      {/if}

      {#if selectedStart}
        <div class="row">
          <label>{t(locale, 'name')}<input bind:value={customerName} /></label>
          <label>{t(locale, 'email')}<input type="email" bind:value={customerEmail} /></label>
          <button onclick={book}>{t(locale, 'book')} {fmt(selectedStart)}</button>
        </div>
      {/if}
    {/if}
  </section>

  <section aria-labelledby="manage-title">
    <h2 id="manage-title">{t(locale, 'manage')}</h2>
    <div class="row">
      <label>{t(locale, 'token')}<input class="mono" bind:value={manageToken} /></label>
      <button onclick={loadManaged}>{t(locale, 'loadBooking')}</button>
    </div>

    {#if managed}
      <dl class="booking">
        <dt>#</dt><dd>{managed.id}</dd>
        <dt>status</dt><dd>{managed.status}</dd>
        <dt>início</dt><dd>{fmt(managed.start_at)}</dd>
        <dt>{t(locale, 'providerTime')}</dt><dd>{managed.provider_timezone}</dd>
      </dl>
      <div class="row">
        <button onclick={cancelManaged} disabled={managed.status !== 'confirmed'}>{t(locale, 'cancel')}</button>
        <label>{t(locale, 'newDate')}<input type="date" bind:value={newDate} /></label>
        <button onclick={loadNewSlots}>{t(locale, 'loadNewSlots')}</button>
      </div>
      {#if newSlots.length > 0}
        <ul class="slots">
          {#each newSlots as slot (slot.start)}
            <li>
              <button aria-pressed={selectedNewStart === slot.start} class={selectedNewStart === slot.start ? "selected" : ""} onclick={() => (selectedNewStart = slot.start)}>
                {fmt(slot.start)}
              </button>
            </li>
          {/each}
        </ul>
        <button onclick={reschedule} disabled={!selectedNewStart}>{t(locale, 'reschedule')}</button>
      {/if}
    {/if}
  </section>

  {#if busy}
    <p aria-live="polite" class="muted">{t(locale, 'loading')}</p>
  {/if}
  {#if error}
    <p class="error" role="alert">{error}</p>
  {/if}
  {#if notice}
    <p class="notice" aria-live="polite">{notice}</p>
  {/if}
</main>
