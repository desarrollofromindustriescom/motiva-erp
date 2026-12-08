import { send } from './api';
import { openRequest, type LoanTerms } from './loan-request';
import { DEFAULTS, TERMS, termLabel, type TermType } from './quoter-terms';

const MAX_AMOUNT = 100_000;

const FREQUENCY: Record<TermType, string> = { weekly: 'semanal', biweekly: 'quincenal', monthly: 'mensual' };

interface Quotation {
   payment: number;
   total: number;
   no_payments: number;
}

const money = new Intl.NumberFormat('es-MX', { style: 'currency', currency: 'MXN' });
const decimal = new Intl.NumberFormat('es-MX', { minimumFractionDigits: 2, maximumFractionDigits: 2 });

const form = document.querySelector<HTMLFormElement>('[data-quoter]');
const result = document.querySelector<HTMLElement>('[data-quoter-result]');

if (form && result) {
   const amount = form.elements.namedItem('amount') as HTMLInputElement;
   const type = form.elements.namedItem('type') as HTMLSelectElement;
   const payments = form.elements.namedItem('payments') as HTMLSelectElement;
   const button = form.querySelector<HTMLButtonElement>('button[type="submit"]')!;
   const request = form.querySelector<HTMLButtonElement>('[data-quoter-request]')!;

   const text = (part: string, value: string) => (result.querySelector(`[data-quoter-${part}]`)!.textContent = value);

   const amountValue = () => Number(amount.value.replaceAll(',', ''));

   const showError = (message: string) => {
      text('caption', 'No pudimos cotizar');
      text('payment', '—');
      text('detail', message);
   };

   // Apple devices (mac, iphone & ipad) keep their native selects
   if (!/Mac|iPhone|iPad|iPod/.test(navigator.userAgent)) form.setAttribute('data-styled-select', '');

   // only positive money: digits, one point & two decimals
   amount.addEventListener('input', () => {
      const [whole = '', ...rest] = amount.value.replace(/[^\d.]/g, '').split('.');

      amount.value = rest.length ? `${whole}.${rest.join('').slice(0, 2)}` : whole;
   });
   amount.addEventListener('focus', () => (amount.value = amount.value.replaceAll(',', '')));
   amount.addEventListener('blur', () => {
      if (amountValue() > 0) amount.value = decimal.format(amountValue());
   });

   // every type has its own number of payments
   type.addEventListener('change', () => {
      const selected = type.value as TermType;
      const current = Math.min(Number(payments.value), TERMS[selected].max);

      payments.replaceChildren(
         ...Array.from({ length: TERMS[selected].max }, (_, index) => {
            const count = index + 1;

            return new Option(termLabel(selected, count), String(count), false, count === current);
         }),
      );
   });

   // returns the quoted loan, none when it couldn't be quoted
   const quote = async (): Promise<LoanTerms | null> => {
      const value = amountValue();
      const selected = type.value as TermType;

      if (!(value > 0 && value <= MAX_AMOUNT)) {
         showError(`Escribe un monto mayor a cero y de hasta ${money.format(MAX_AMOUNT)}.`);

         return null;
      }

      button.disabled = request.disabled = true;

      try {
         const terms = { amount: value, type: selected, no_payments: Number(payments.value) };
         const response = await send('/quotation', 'QUERY', terms);

         if (!response.ok) throw new Error(String(response.status));

         const { data } = (await response.json()) as { data: Quotation };

         text('caption', `Tu pago ${FREQUENCY[selected]}`);
         text('payment', money.format(data.payment));
         text(
            'detail',
            `${money.format(value)} a ${termLabel(selected, data.no_payments)} · Total ${money.format(data.total)}`,
         );

         return {
            ...terms,
            summary: `Solicitas ${money.format(value)} a ${termLabel(selected, data.no_payments)}, con un pago ${FREQUENCY[selected]} de ${money.format(data.payment)}.`,
         };
      } catch {
         showError('Intenta de nuevo en unos minutos o contáctanos.');

         return null;
      } finally {
         button.disabled = request.disabled = false;
      }
   };

   form.addEventListener('submit', (event) => {
      event.preventDefault();
      // on small screens the result is below the button
      void quote().then(() => result.scrollIntoView({ block: 'nearest' }));
   });

   // the request is made with exactly what is in the form, so it is quoted again
   request.addEventListener('click', async () => {
      const loan = await quote();

      if (loan) openRequest(loan);
      else result.scrollIntoView({ block: 'nearest' });
   });

   // the browser can keep what was selected before a reload: the page always opens with the defaults
   form.reset();
   amount.value = decimal.format(DEFAULTS.amount);
   void quote();
}
