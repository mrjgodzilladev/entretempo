export type Locale = 'pt-BR' | 'en';

const ptBR = {
  title: 'AppointmentHub',
  foundation: 'Fundação M2 · console experimental',
  status: 'Estado do sistema',
  database: 'Banco de dados',
  ok: 'operacional',
  unavailable: 'indisponível',
  loading: 'Carregando…',
  offline: 'Sem conexão com o servidor',
  version: 'Versão',
  login: 'Entrar',
  logout: 'Sair',
  email: 'E-mail',
  password: 'Senha',
  loggedAs: 'Sessão',
  org: 'Organização (slug)',
  loadCatalog: 'Carregar catálogo',
  service: 'Serviço',
  provider: 'Profissional',
  date: 'Data',
  loadSlots: 'Ver horários',
  slots: 'Horários disponíveis',
  pickSlot: 'Escolher',
  customer: 'Cliente',
  name: 'Nome',
  book: 'Reservar',
  booked: 'Reserva criada',
  manage: 'Gerenciar reserva',
  token: 'Token de gerenciamento',
  loadBooking: 'Carregar reserva',
  cancel: 'Cancelar reserva',
  reschedule: 'Reagendar',
  newDate: 'Nova data',
  loadNewSlots: 'Ver horários para reagendar',
  conflict: 'Horário indisponível. Escolha outro.',
  failure: 'Falha na operação',
  noSlots: 'Nenhum horário disponível nesta data.',
  yourTime: 'Horários no seu fuso',
  providerTime: 'Fuso do profissional',
} as const;

export type MessageKey = keyof typeof ptBR;

const en: Record<MessageKey, string> = {
  title: 'AppointmentHub',
  foundation: 'M2 foundation · experimental console',
  status: 'System status',
  database: 'Database',
  ok: 'operational',
  unavailable: 'unavailable',
  loading: 'Loading…',
  offline: 'Cannot reach the server',
  version: 'Version',
  login: 'Sign in',
  logout: 'Sign out',
  email: 'Email',
  password: 'Password',
  loggedAs: 'Session',
  org: 'Organization (slug)',
  loadCatalog: 'Load catalog',
  service: 'Service',
  provider: 'Professional',
  date: 'Date',
  loadSlots: 'Show times',
  slots: 'Available times',
  pickSlot: 'Pick',
  customer: 'Customer',
  name: 'Name',
  book: 'Book',
  booked: 'Booking created',
  manage: 'Manage booking',
  token: 'Management token',
  loadBooking: 'Load booking',
  cancel: 'Cancel booking',
  reschedule: 'Reschedule',
  newDate: 'New date',
  loadNewSlots: 'Show times to reschedule',
  conflict: 'Time unavailable. Pick another.',
  failure: 'Operation failed',
  noSlots: 'No available time on this date.',
  yourTime: 'Times in your timezone',
  providerTime: 'Professional timezone',
};

const catalogs: Record<Locale, Record<MessageKey, string>> = {
  'pt-BR': ptBR,
  en,
};

export function detectLocale(): Locale {
  return navigator.language.toLowerCase().startsWith('pt') ? 'pt-BR' : 'en';
}

export function t(locale: Locale, key: MessageKey): string {
  return catalogs[locale][key];
}
