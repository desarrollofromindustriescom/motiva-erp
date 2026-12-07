const button = document.querySelector<HTMLButtonElement>('[data-scroll-top]');

const update = () => button?.toggleAttribute('data-visible', window.scrollY > 0);

// the smoothness comes from the css `scroll-behavior`, which respects the reduced motion preference
button?.addEventListener('click', () => window.scrollTo({ top: 0 }));

window.addEventListener('scroll', update, { passive: true });

// the browser can restore the scroll position on reload
update();

// a module of its own: its constants are not shared with the other scripts
export {};
