// the types of the loans of the system with their most payments (backend: loans.repository.go)
export const TERMS = {
   weekly: { label: 'Semanal', max: 13, unit: ['semana', 'semanas'] },
   biweekly: { label: 'Quincenal', max: 8, unit: ['quincena', 'quincenas'] },
   monthly: { label: 'Mensual', max: 3, unit: ['mes', 'meses'] },
} as const;

export type TermType = keyof typeof TERMS;

export const DEFAULTS = { amount: 1000, type: 'weekly', payments: 4 } as const;

export const termLabel = (type: TermType, payments: number) =>
   `${payments} ${TERMS[type].unit[payments === 1 ? 0 : 1]}`;
