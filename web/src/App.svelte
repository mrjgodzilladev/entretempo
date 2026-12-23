<script lang="ts">
  import { onMount } from 'svelte';

  import * as api from './api';
  import { detectLocale, t } from './messages';

  const locale = detectLocale();

  let me = $state<api.Me | null>(null);
  let email = $state('admin@bench.test');
  let password = $state('');
  let mfaChallenge = $state('');
  let mfaCode = $state('');
  let mfaInfo = $state<api.MFAStatus | null>(null);
  let mfaSecret = $state('');
  let mfaUri = $state('');
  let mfaActivateCode = $state('');
  let mfaRecoveryCodes = $state<string[]>([]);
  let mfaPassword = $state('');
  let mfaManageCode = $state('');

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

  // Admin console state.
  let adminFrom = $state('2027-01-01');
  let adminTo = $state('2027-01-31');
  let agendaView = $state<'list' | 'week' | 'month'>('list');
  let anchorDate = $state(new Date().toISOString().slice(0, 10));
  let bookings = $state<api.BookingView[]>([]);
  let selected = $state<api.BookingView | null>(null);
  let history = $state<api.HistoryEvent[]>([]);
  let rescheduleStart = $state('');
  let adminServices = $state<api.ServiceItem[]>([]);
  let adminProviders = $state<api.Professional[]>([]);
  let adminResources = $state<api.Resource[]>([]);
  let newResourceName = $state('Sala 1');
  let newResourceKind = $state('room');
  let assignResource = $state('');
  let recurrenceRule = $state('FREQ=WEEKLY;BYDAY=TU;COUNT=8');
  let recurrenceStart = $state('2027-01-05T09:00');
  let recurrenceTZ = $state('America/Sao_Paulo');
  let recurrencePreview = $state<api.Occurrence[]>([]);
  let recurrenceTruncated = $state(false);
  let newServiceName = $state('Consulta 45');
  let newServiceDuration = $state(45);
  let newProfName = $state('Profissional Exemplo');
  let newProfTZ = $state('America/Sao_Paulo');
  let assignService = $state('');
  let assignProvider = $state('');
  let ruleProvider = $state('');
  let ruleWeekday = $state(1);
  let ruleStart = $state('09:00');
  let ruleEnd = $state('12:00');
  let rules = $state<api.AvailabilityRule[]>([]);
  let exceptionDate = $state('2027-01-15');
  let exceptionKind = $state<'unavailable' | 'extra'>('unavailable');
  let exceptionStart = $state('');
  let exceptionEnd = $state('');
  let blockProvider = $state('');
  let blockStart = $state('2027-01-15T09:00:00-03:00');
  let blockEnd = $state('2027-01-15T10:00:00-03:00');
  let blockReason = $state('Manutenção');
  let settings = $state<api.OrganizationSettings | null>(null);
  let diagnostics = $state<api.Diagnostics | null>(null);
  let customerQuery = $state('');
  let customerResults = $state<api.Customer[]>([]);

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
      const res = await api.login(email, password);
      if (res.mfa_required) {
        mfaChallenge = res.challenge ?? '';
        mfaCode = '';
        notice = t(locale, 'mfaCode');
        return;
      }
      me = await api.me();
    });

  const doVerifyMfa = () =>
    guard(async () => {
      await api.verifyMfa(mfaChallenge, mfaCode);
      mfaChallenge = '';
      mfaCode = '';
      me = await api.me();
    });

  const loadMfaStatus = () =>
    guard(async () => {
      mfaInfo = await api.mfaStatus();
    });

  const enrollMfaAction = () =>
    guard(async () => {
      const res = await api.enrollMfa();
      mfaSecret = res.secret;
      mfaUri = res.otpauth_url;
      mfaRecoveryCodes = [];
    });

  const activateMfaAction = () =>
    guard(async () => {
      const res = await api.activateMfa(mfaActivateCode);
      mfaRecoveryCodes = res.recovery_codes;
      mfaActivateCode = '';
      mfaInfo = await api.mfaStatus();
    });

  const disableMfaAction = () =>
    guard(async () => {
      await api.disableMfa(mfaPassword, mfaManageCode);
      mfaPassword = '';
      mfaManageCode = '';
      mfaRecoveryCodes = [];
      mfaInfo = await api.mfaStatus();
    });

  const regenerateCodesAction = () =>
    guard(async () => {
      const res = await api.regenerateRecoveryCodes(mfaPassword, mfaManageCode);
      mfaRecoveryCodes = res.recovery_codes;
      mfaInfo = await api.mfaStatus();
    });

  const doLogout = () =>
    guard(async () => {
      await api.logout();
      me = null;
      mfaChallenge = '';
      mfaInfo = null;
      mfaRecoveryCodes = [];
    });

  const loadCatalog = () =>
    guard(async () => {
      services = (await api.services(orgSlug)) ?? [];
      serviceId = services[0] ? String(services[0].id) : '';
      providers = [];
      providerId = '';
      slots = [];
      selectedStart = '';
      if (serviceId) {
        providers = (await api.providers(orgSlug, Number(serviceId))) ?? [];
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
      providers = (await api.providers(orgSlug, Number(serviceId))) ?? [];
      providerId = providers[0] ? String(providers[0].id) : '';
    });

  const loadSlots = () =>
    guard(async () => {
      selectedStart = '';
      if (!serviceId || !providerId) {
        return;
      }
      const result = await api.availability(orgSlug, Number(serviceId), Number(providerId), date);
      slots = result.slots ?? [];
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
      newSlots = result.slots ?? [];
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

  const dayStart = (day: string): string => new Date(`${day}T00:00:00`).toISOString();
  const dayEnd = (day: string): string => new Date(`${day}T23:59:59`).toISOString();
  const weekdayLabel = (wd: number): string =>
    new Intl.DateTimeFormat(locale, { weekday: 'long', timeZone: 'UTC' }).format(new Date(Date.UTC(2024, 0, 7 + wd)));

  const pad = (n: number): string => String(n).padStart(2, '0');
  const dayKey = (d: Date): string => `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
  const parseDay = (s: string): Date => new Date(`${s}T00:00:00`);
  const addDays = (s: string, n: number): string => {
    const d = parseDay(s);
    d.setDate(d.getDate() + n);
    return dayKey(d);
  };
  const startOfWeek = (s: string): string => addDays(s, -parseDay(s).getDay());
  const startOfMonth = (s: string): string => `${s.slice(0, 8)}01`;
  const rangeFor = (): { from: string; to: string } => {
    if (agendaView === 'week') {
      const start = startOfWeek(anchorDate);
      return { from: start, to: addDays(start, 6) };
    }
    if (agendaView === 'month') {
      const start = startOfWeek(startOfMonth(anchorDate));
      return { from: start, to: addDays(start, 41) };
    }
    return { from: adminFrom, to: adminTo };
  };
  const refreshAgenda = async (): Promise<void> => {
    const { from, to } = rangeFor();
    bookings = (await api.listBookings({ from: dayStart(from), to: dayEnd(to) })) ?? [];
  };
  const setView = (view: 'list' | 'week' | 'month') =>
    guard(async () => {
      agendaView = view;
      await refreshAgenda();
    });
  const shiftPeriod = (delta: number) =>
    guard(async () => {
      if (agendaView === 'month') {
        const d = parseDay(anchorDate);
        d.setMonth(d.getMonth() + delta);
        anchorDate = dayKey(d);
      } else {
        anchorDate = addDays(anchorDate, delta * (agendaView === 'week' ? 7 : 1));
      }
      await refreshAgenda();
    });
  const goToday = () =>
    guard(async () => {
      anchorDate = dayKey(new Date());
      await refreshAgenda();
    });
  const bookingsForDay = (day: string): api.BookingView[] =>
    bookings.filter((b) => dayKey(new Date(b.start_at)) === day);
  const weekDays = (): string[] => {
    const start = startOfWeek(anchorDate);
    return Array.from({ length: 7 }, (_, i) => addDays(start, i));
  };
  const monthDays = (): string[] => {
    const start = startOfWeek(startOfMonth(anchorDate));
    return Array.from({ length: 42 }, (_, i) => addDays(start, i));
  };
  const timeOf = (iso: string): string =>
    new Intl.DateTimeFormat(undefined, { hour: '2-digit', minute: '2-digit' }).format(new Date(iso));

  const refreshCatalog = async (): Promise<void> => {
    const [svcList, profList, resList] = await Promise.all([api.listServices(), api.listProfessionals(), api.listResources()]);
    adminServices = svcList ?? [];
    adminProviders = profList ?? [];
    adminResources = resList ?? [];
    if (!assignService && adminServices[0]) assignService = String(adminServices[0].id);
    if (!assignProvider && adminProviders[0]) assignProvider = String(adminProviders[0].id);
    if (!assignResource && adminResources[0]) assignResource = String(adminResources[0].id);
    if (!ruleProvider && adminProviders[0]) ruleProvider = String(adminProviders[0].id);
  };
  const refreshSelected = async (): Promise<void> => {
    if (!selected) return;
    selected = await api.getBooking(selected.id);
    history = (await api.bookingHistory(selected.id)) ?? [];
  };

  const loadAgenda = () => guard(refreshAgenda);
  const loadCatalogAdmin = () => guard(refreshCatalog);
  const loadSettingsAction = () => guard(async () => { settings = await api.getSettings(); });
  const loadDiagnosticsAction = () => guard(async () => { diagnostics = await api.getDiagnostics(); });

  const openBooking = (id: number) =>
    guard(async () => {
      selected = await api.getBooking(id);
      history = (await api.bookingHistory(id)) ?? [];
      rescheduleStart = '';
    });

  const actBooking = (action: 'cancel' | 'complete' | 'no-show') =>
    guard(async () => {
      if (!selected) return;
      if (action === 'cancel') await api.cancelBooking(selected.id, 'painel administrativo');
      else if (action === 'complete') await api.completeBooking(selected.id);
      else await api.noShowBooking(selected.id);
      await refreshSelected();
      await refreshAgenda();
      notice = `${t(locale, 'details')}: ${action}`;
    });

  const rescheduleSelected = () =>
    guard(async () => {
      if (!selected || !rescheduleStart) return;
      await api.rescheduleBooking(selected.id, rescheduleStart);
      await refreshSelected();
      rescheduleStart = '';
      notice = t(locale, 'reschedule');
    });

  const createServiceAction = () =>
    guard(async () => {
      await api.createService({
        name: newServiceName,
        duration_minutes: Number(newServiceDuration),
        buffer_before_minutes: 0,
        buffer_after_minutes: 0,
      });
      await refreshCatalog();
      notice = t(locale, 'create');
    });

  const createProfessionalAction = () =>
    guard(async () => {
      await api.createProfessional({ display_name: newProfName, timezone: newProfTZ });
      await refreshCatalog();
      notice = t(locale, 'create');
    });

  const assignAction = () =>
    guard(async () => {
      if (!assignService || !assignProvider) return;
      await api.assignServiceProvider(Number(assignService), Number(assignProvider));
      notice = t(locale, 'assign');
    });

  const createResourceAction = () =>
    guard(async () => {
      await api.createResource({ name: newResourceName, kind: newResourceKind });
      await refreshCatalog();
      notice = t(locale, 'create');
    });

  const assignResourceAction = () =>
    guard(async () => {
      if (!assignService || !assignResource) return;
      await api.assignServiceResource(Number(assignService), Number(assignResource));
      notice = t(locale, 'assignResource');
    });

  const previewRecurrenceAction = () =>
    guard(async () => {
      const res = await api.previewRecurrence({
        rrule: recurrenceRule,
        start_local: recurrenceStart,
        timezone: recurrenceTZ,
      });
      recurrencePreview = res.occurrences ?? [];
      recurrenceTruncated = res.truncated;
    });

  const loadRulesAction = () =>
    guard(async () => {
      if (!ruleProvider) return;
      rules = (await api.listRules(Number(ruleProvider))) ?? [];
    });

  const addRuleAction = () =>
    guard(async () => {
      if (!ruleProvider) return;
      await api.createRule({
        provider_id: Number(ruleProvider),
        weekday: Number(ruleWeekday),
        start_local: ruleStart,
        end_local: ruleEnd,
      });
      rules = (await api.listRules(Number(ruleProvider))) ?? [];
      notice = t(locale, 'addRule');
    });

  const addExceptionAction = () =>
    guard(async () => {
      if (!ruleProvider) return;
      const input: Parameters<typeof api.createException>[0] = {
        provider_id: Number(ruleProvider),
        date: exceptionDate,
        kind: exceptionKind,
        reason: 'painel administrativo',
      };
      if (exceptionStart) input.start_local = exceptionStart;
      if (exceptionEnd) input.end_local = exceptionEnd;
      await api.createException(input);
      notice = t(locale, 'exception');
    });

  const addBlockAction = () =>
    guard(async () => {
      await api.createBlock({
        provider_id: blockProvider ? Number(blockProvider) : undefined,
        start: blockStart,
        end: blockEnd,
        reason: blockReason,
      });
      notice = t(locale, 'block');
    });

  const saveSettingsAction = () =>
    guard(async () => {
      if (!settings) return;
      settings = await api.updateSettings({ ...settings });
      notice = t(locale, 'save');
    });

  const searchCustomersAction = () =>
    guard(async () => {
      customerResults = (await api.searchCustomers(customerQuery)) ?? [];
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
      {#if mfaChallenge}
        <div class="row">
          <label>{t(locale, 'mfaCode')}<input inputmode="numeric" autocomplete="one-time-code" bind:value={mfaCode} /></label>
          <button onclick={doVerifyMfa}>{t(locale, 'verify')}</button>
        </div>
      {/if}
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
        <a href={`/api/v1/public/${encodeURIComponent(orgSlug)}/manage/${encodeURIComponent(manageToken)}/booking.ics`} download>{t(locale, 'exportIcs')}</a>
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

  {#if me}
    <section aria-labelledby="admin-title">
      <h2 id="admin-title">{t(locale, 'admin')}</h2>

      <h3>{t(locale, 'agenda')}</h3>
      <div class="row">
        <button class={agendaView === 'list' ? 'selected' : ''} onclick={() => setView('list')}>{t(locale, 'viewList')}</button>
        <button class={agendaView === 'week' ? 'selected' : ''} onclick={() => setView('week')}>{t(locale, 'viewWeek')}</button>
        <button class={agendaView === 'month' ? 'selected' : ''} onclick={() => setView('month')}>{t(locale, 'viewMonth')}</button>
      </div>
      {#if agendaView === 'list'}
        <div class="row">
          <label>{t(locale, 'from')}<input type="date" bind:value={adminFrom} /></label>
          <label>{t(locale, 'to')}<input type="date" bind:value={adminTo} /></label>
          <button onclick={loadAgenda}>{t(locale, 'refresh')}</button>
        </div>
      {:else}
        <div class="row">
          <button onclick={() => shiftPeriod(-1)} aria-label={t(locale, 'previous')}>←</button>
          <button onclick={goToday}>{t(locale, 'today')}</button>
          <button onclick={() => shiftPeriod(1)} aria-label={t(locale, 'next')}>→</button>
          <span class="mono">{anchorDate}</span>
        </div>
      {/if}

      {#if agendaView === 'week'}
        <div class="calendar-week">
          {#each weekDays() as day (day)}
            <div class="cal-col">
              <h4>{day.slice(5)}</h4>
              {#each bookingsForDay(day) as b (b.id)}
                <button class="link" onclick={() => openBooking(b.id)}>{timeOf(b.start_at)} · {b.provider_name}</button>
              {/each}
            </div>
          {/each}
        </div>
      {:else if agendaView === 'month'}
        <div class="calendar-month">
          {#each monthDays() as day (day)}
            <div class={day.slice(0, 7) !== anchorDate.slice(0, 7) ? 'cal-cell muted-day' : 'cal-cell'}>
              <strong>{Number(day.slice(8))}</strong>
              {#each bookingsForDay(day) as b (b.id)}
                <button class="link" onclick={() => openBooking(b.id)}>{timeOf(b.start_at)} {b.provider_name}</button>
              {/each}
            </div>
          {/each}
        </div>
      {:else if bookings.length === 0}
        <p class="muted">{t(locale, 'noBookings')}</p>
      {:else}
        <ul class="admin-list">
          {#each bookings as b (b.id)}
            <li>
              <button class="link" onclick={() => openBooking(b.id)}>
                {fmt(b.start_at)} · {b.provider_name} · {b.service_name} · <span class="mono">{b.status}</span>
              </button>
            </li>
          {/each}
        </ul>
      {/if}

      {#if selected}
        <dl class="booking">
          <dt>#</dt><dd>{selected.id}</dd>
          <dt>{t(locale, 'bookingStatus')}</dt><dd>{selected.status}</dd>
          <dt>{t(locale, 'customer')}</dt><dd>{selected.customer_name} · {selected.customer_email}</dd>
          <dt>{t(locale, 'service')}</dt><dd>{selected.service_name}</dd>
          <dt>{t(locale, 'provider')}</dt><dd>{selected.provider_name}</dd>
          <dt>{t(locale, 'date')}</dt><dd>{fmt(selected.start_at)} – {fmt(selected.end_at)}</dd>
          <dt>{t(locale, 'providerTime')}</dt><dd>{selected.provider_timezone}</dd>
        </dl>
        <div class="row">
          <button onclick={() => actBooking('cancel')} disabled={selected.status !== 'confirmed'}>{t(locale, 'cancel')}</button>
          <button onclick={() => actBooking('complete')} disabled={selected.status !== 'confirmed'}>{t(locale, 'complete')}</button>
          <button onclick={() => actBooking('no-show')} disabled={selected.status !== 'confirmed'}>{t(locale, 'noShow')}</button>
        </div>
        <div class="row">
          <label>{t(locale, 'rescheduleTo')}<input bind:value={rescheduleStart} placeholder="2027-01-06T12:00:00-03:00" /></label>
          <button onclick={rescheduleSelected} disabled={!rescheduleStart}>{t(locale, 'reschedule')}</button>
        </div>
        <h3>{t(locale, 'history')}</h3>
        {#if history.length === 0}
          <p class="muted">{t(locale, 'historyEmpty')}</p>
        {:else}
          <ul class="admin-list">
            {#each history as e (e.id)}
              <li class="mono">{e.created_at} · {e.action} · {e.actor_kind}</li>
            {/each}
          </ul>
        {/if}
      {/if}

      <h3>{t(locale, 'catalog')}</h3>
      <div class="row">
        <button onclick={loadCatalogAdmin}>{t(locale, 'refresh')}</button>
      </div>
      <div class="row">
        <label>{t(locale, 'newService')}<input bind:value={newServiceName} /></label>
        <label>{t(locale, 'duration')}<input type="number" min="1" bind:value={newServiceDuration} /></label>
        <button onclick={createServiceAction}>{t(locale, 'create')}</button>
      </div>
      <div class="row">
        <label>{t(locale, 'newProfessional')}<input bind:value={newProfName} /></label>
        <label>{t(locale, 'timezone')}<input bind:value={newProfTZ} /></label>
        <button onclick={createProfessionalAction}>{t(locale, 'create')}</button>
      </div>
      <div class="row">
        <label>
          {t(locale, 'serviceId')}
          <select bind:value={assignService}>
            {#each adminServices as item (item.id)}
              <option value={String(item.id)}>{item.id} · {item.name}</option>
            {/each}
          </select>
        </label>
        <label>
          {t(locale, 'providerId')}
          <select bind:value={assignProvider}>
            {#each adminProviders as item (item.id)}
              <option value={String(item.id)}>{item.id} · {item.display_name}</option>
            {/each}
          </select>
        </label>
        <button onclick={assignAction}>{t(locale, 'assign')}</button>
      </div>
      <div class="row">
        <label>{t(locale, 'newResource')}<input bind:value={newResourceName} /></label>
        <label>
          {t(locale, 'kind')}
          <select bind:value={newResourceKind}>
            <option value="room">room</option>
            <option value="equipment">equipment</option>
            <option value="other">other</option>
          </select>
        </label>
        <button onclick={createResourceAction}>{t(locale, 'create')}</button>
      </div>
      <div class="row">
        <label>
          {t(locale, 'resource')}
          <select bind:value={assignResource}>
            {#each adminResources as item (item.id)}
              <option value={String(item.id)}>{item.id} · {item.name} · {item.kind}</option>
            {/each}
          </select>
        </label>
        <button onclick={assignResourceAction}>{t(locale, 'assignResource')}</button>
      </div>

      <h3>{t(locale, 'availability')}</h3>
      <div class="row">
        <label>
          {t(locale, 'provider')}
          <select bind:value={ruleProvider}>
            {#each adminProviders as item (item.id)}
              <option value={String(item.id)}>{item.id} · {item.display_name}</option>
            {/each}
          </select>
        </label>
        <label>
          {t(locale, 'weekday')}
          <select bind:value={ruleWeekday}>
            {#each [0, 1, 2, 3, 4, 5, 6] as wd}
              <option value={wd}>{wd} · {weekdayLabel(wd)}</option>
            {/each}
          </select>
        </label>
        <label>{t(locale, 'startTime')}<input bind:value={ruleStart} placeholder="09:00" /></label>
        <label>{t(locale, 'endTime')}<input bind:value={ruleEnd} placeholder="18:00" /></label>
        <button onclick={addRuleAction}>{t(locale, 'addRule')}</button>
        <button onclick={loadRulesAction}>{t(locale, 'refresh')}</button>
      </div>
      {#if rules.length > 0}
        <ul class="admin-list">
          {#each rules as rule (rule.id)}
            <li class="mono">#{rule.id} · {weekdayLabel(rule.weekday)} · {rule.start_local}–{rule.end_local}</li>
          {/each}
        </ul>
      {/if}
      <div class="row">
        <label>{t(locale, 'date')}<input type="date" bind:value={exceptionDate} /></label>
        <label>
          {t(locale, 'kind')}
          <select bind:value={exceptionKind}>
            <option value="unavailable">unavailable</option>
            <option value="extra">extra</option>
          </select>
        </label>
        <label>{t(locale, 'startTime')}<input bind:value={exceptionStart} placeholder="opcional" /></label>
        <label>{t(locale, 'endTime')}<input bind:value={exceptionEnd} placeholder="opcional" /></label>
        <button onclick={addExceptionAction}>{t(locale, 'exception')}</button>
      </div>

      <h3>{t(locale, 'recurrence')}</h3>
      <div class="row">
        <label>RRULE<input bind:value={recurrenceRule} placeholder="FREQ=WEEKLY;BYDAY=TU;COUNT=8" /></label>
        <label>{t(locale, 'startTime')}<input bind:value={recurrenceStart} placeholder="2027-01-05T09:00" /></label>
        <label>{t(locale, 'timezone')}<input bind:value={recurrenceTZ} /></label>
        <button onclick={previewRecurrenceAction}>{t(locale, 'preview')}</button>
      </div>
      {#if recurrencePreview.length > 0}
        <ul class="admin-list">
          {#each recurrencePreview as occ (occ.start_at)}
            <li class="mono">{occ.start_local} → {occ.start_at}</li>
          {/each}
        </ul>
      {/if}
      {#if recurrenceTruncated}
        <p class="muted">{t(locale, 'truncated')}</p>
      {/if}

      <h3>{t(locale, 'block')}</h3>
      <div class="row">
        <label>
          {t(locale, 'provider')}
          <select bind:value={blockProvider}>
            <option value="">{t(locale, 'globalBlock')}</option>
            {#each adminProviders as item (item.id)}
              <option value={String(item.id)}>{item.id} · {item.display_name}</option>
            {/each}
          </select>
        </label>
        <label>{t(locale, 'blockStart')}<input bind:value={blockStart} /></label>
        <label>{t(locale, 'blockEnd')}<input bind:value={blockEnd} /></label>
        <label>{t(locale, 'reason')}<input bind:value={blockReason} /></label>
        <button onclick={addBlockAction}>{t(locale, 'create')}</button>
      </div>

      <h3>{t(locale, 'settings')}</h3>
      <div class="row">
        <button onclick={loadSettingsAction}>{t(locale, 'refresh')}</button>
      </div>
      {#if settings}
        <div class="row">
          <label>{t(locale, 'timezone')}<input bind:value={settings.timezone} /></label>
          <label>{t(locale, 'date')} · min notice<input type="number" bind:value={settings.min_notice_minutes} /></label>
          <label>max advance (d)<input type="number" bind:value={settings.max_advance_days} /></label>
          <label>slot increment<input type="number" bind:value={settings.slot_increment_minutes} /></label>
          <label>cancel window (h)<input type="number" bind:value={settings.cancel_window_hours} /></label>
          <label>reschedule limit<input type="number" bind:value={settings.reschedule_limit} /></label>
          <button onclick={saveSettingsAction}>{t(locale, 'save')}</button>
        </div>
      {/if}

      <h3>{t(locale, 'diagnostics')}</h3>
      <div class="row">
        <button onclick={loadDiagnosticsAction}>{t(locale, 'refresh')}</button>
      </div>
      {#if diagnostics}
        <ul class="admin-list">
          <li>{t(locale, 'outboxPending')}: <span class="mono">{diagnostics.outbox_pending}</span></li>
          <li>{t(locale, 'outboxDead')}: <span class="mono">{diagnostics.outbox_dead}</span></li>
          <li>{t(locale, 'worker')}: <span class="mono">{diagnostics.worker_last_seen ?? '—'}</span></li>
        </ul>
      {/if}

      <h3>{t(locale, 'mfa')}</h3>
      <div class="row">
        <button onclick={loadMfaStatus}>{t(locale, 'refresh')}</button>
        <button onclick={enrollMfaAction}>{t(locale, 'enrollMfa')}</button>
      </div>
      {#if mfaInfo}
        <p class="muted">
          {mfaInfo.enabled ? t(locale, 'mfaEnabled') : t(locale, 'mfaDisabled')} ·
          {t(locale, 'recoveryRemaining')}: <span class="mono">{mfaInfo.recovery_codes_remaining}</span>
        </p>
      {/if}
      {#if mfaSecret}
        <p class="mono">{t(locale, 'mfaSecret')}: {mfaSecret}</p>
        <p class="mono">{t(locale, 'mfaUri')}: {mfaUri}</p>
        <div class="row">
          <label>{t(locale, 'mfaCode')}<input inputmode="numeric" bind:value={mfaActivateCode} /></label>
          <button onclick={activateMfaAction}>{t(locale, 'activateMfa')}</button>
        </div>
      {/if}
      {#if mfaRecoveryCodes.length > 0}
        <p class="notice">{t(locale, 'mfaShowOnce')}</p>
        <ul class="admin-list">
          {#each mfaRecoveryCodes as code}
            <li class="mono">{code}</li>
          {/each}
        </ul>
      {/if}
      <div class="row">
        <label>{t(locale, 'mfaPassword')}<input type="password" autocomplete="current-password" bind:value={mfaPassword} /></label>
        <label>{t(locale, 'mfaCode')}<input inputmode="numeric" bind:value={mfaManageCode} /></label>
        <button onclick={disableMfaAction}>{t(locale, 'disableMfa')}</button>
        <button onclick={regenerateCodesAction}>{t(locale, 'regenerateCodes')}</button>
      </div>

      <h3>{t(locale, 'customers')}</h3>
      <div class="row">
        <label>{t(locale, 'search')}<input bind:value={customerQuery} /></label>
        <button onclick={searchCustomersAction}>{t(locale, 'search')}</button>
      </div>
      {#if customerResults.length > 0}
        <ul class="admin-list">
          {#each customerResults as c (c.id)}
            <li class="mono">#{c.id} · {c.name} · {c.email ?? ''}</li>
          {/each}
        </ul>
      {/if}
    </section>
  {/if}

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
