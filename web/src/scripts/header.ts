// two thresholds: shrinking the header changes the height of the page, with a single one it could flicker around it
const SHRINK_AT = 80;
const RESTORE_AT = 20;

const header = document.querySelector<HTMLElement>('[data-header]');

const update = () => {
   if (window.scrollY > SHRINK_AT) header?.setAttribute('data-scrolled', '');
   else if (window.scrollY < RESTORE_AT) header?.removeAttribute('data-scrolled');
};

window.addEventListener('scroll', update, { passive: true });

// the browser can restore the scroll position on reload
update();

// a module of its own: its constants are not shared with the other scripts
export {};
