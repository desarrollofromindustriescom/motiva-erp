import { send } from './api';

// the quoter opens the modal with the loan that was quoted
export interface LoanTerms {
   amount: number;
   type: string;
   no_payments: number;
   summary: string;
}

const RESULTS = {
   success: {
      title: '¡Solicitud enviada!',
      text: 'Todo salió correctamente. Nuestros agentes se contactarán contigo una vez evaluado el caso.',
      contact: false,
   },
   exists: {
      title: 'Ya tenemos tu registro',
      text: 'Comunícate con el administrador para poder solicitar un préstamo.',
      contact: true,
   },
   error: {
      title: 'No pudimos enviar tu solicitud',
      text: 'Algo salió mal. Contacta a los administradores para solicitar tu préstamo.',
      contact: true,
   },
};

const modal = document.querySelector<HTMLDialogElement>('[data-request-modal]')!;
const form = modal.querySelector<HTMLFormElement>('[data-request-form]')!;
const result = modal.querySelector<HTMLElement>('[data-request-result]')!;
const button = form.querySelector<HTMLButtonElement>('button[type="submit"]')!;
const field = (name: string) => form.elements.namedItem(name) as HTMLInputElement;
const part = (name: string) => modal.querySelector<HTMLElement>(`[data-request-${name}]`)!;

let terms: LoanTerms | null = null;
let sending = false;

const refresh = () => (button.disabled = sending || !form.checkValidity());

field('phone_number').addEventListener('input', () => {
   field('phone_number').value = field('phone_number').value.replace(/\D/g, '').slice(0, 10);
});
field('curp').addEventListener('input', () => {
   field('curp').value = field('curp')
      .value.toUpperCase()
      .replace(/[^A-Z0-9]/g, '');
});
form.addEventListener('input', refresh);

modal.querySelectorAll('[data-request-close]').forEach((close) => close.addEventListener('click', () => modal.close()));

const show = (outcome: keyof typeof RESULTS) => {
   const { title, text, contact } = RESULTS[outcome];

   part('result-title').textContent = title;
   part('result-text').textContent = text;
   part('result-contact').hidden = !contact;
   form.hidden = true;
   result.hidden = false;

   // what was already registered isn't asked again, an error can be retried with the same data
   if (outcome !== 'error') form.reset();
};

form.addEventListener('submit', async (event) => {
   event.preventDefault();

   if (sending || !terms || !form.checkValidity()) return;

   sending = true;
   refresh();
   button.textContent = 'Enviando…';

   const { summary, ...loan } = terms;
   const data = Object.fromEntries(Array.from(new FormData(form), ([name, value]) => [name, String(value).trim()]));

   try {
      const response = await send('/loan-requests', 'POST', { ...data, ...loan });

      show(response.ok ? 'success' : response.status === 409 ? 'exists' : 'error');
   } catch {
      show('error');
   } finally {
      sending = false;
      button.textContent = 'Pedir préstamo';
      refresh();
   }
});

export const openRequest = (loan: LoanTerms) => {
   terms = loan;
   part('summary').textContent = loan.summary;
   form.hidden = false;
   result.hidden = true;
   refresh();
   modal.showModal();
};
