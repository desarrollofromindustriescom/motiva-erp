const INTERVAL_MS = 5000;

document.querySelectorAll<HTMLElement>('[data-carousel]').forEach((carousel) => {
   const track = carousel.querySelector<HTMLElement>('[data-carousel-track]');
   const dots = carousel.querySelectorAll<HTMLButtonElement>('[data-carousel-dot]');

   if (!track || dots.length < 2) return;

   const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)');
   const slides = Array.from(track.children) as HTMLElement[];

   // scroll position that leaves a slide centered, whether it takes the whole width or not
   const positionOf = (slide: HTMLElement) => slide.offsetLeft - (track.clientWidth - slide.clientWidth) / 2;
   const distanceTo = (index: number) => Math.abs(positionOf(slides[index]!) - track.scrollLeft);
   const current = () =>
      slides.reduce((closest, _, index) => (distanceTo(index) < distanceTo(closest) ? index : closest), 0);
   const goTo = (index: number) =>
      track.scrollTo({ left: positionOf(slides[index]!), behavior: reducedMotion.matches ? 'auto' : 'smooth' });

   dots.forEach((dot, index) => dot.addEventListener('click', () => goTo(index)));

   // the scroll is the source of truth: it also covers the swipe on touch screens
   track.addEventListener('scroll', () => {
      const active = current();
      dots.forEach((dot, index) => dot.setAttribute('aria-current', String(index === active)));
   });

   if (!carousel.hasAttribute('data-carousel-autoplay')) return;

   // the automatic advance stops while the person is using the carousel
   let paused = false;
   carousel.addEventListener('pointerenter', () => (paused = true));
   carousel.addEventListener('pointerleave', () => (paused = false));
   carousel.addEventListener('focusin', () => (paused = true));
   carousel.addEventListener('focusout', () => (paused = false));

   window.setInterval(() => {
      if (!paused && !reducedMotion.matches) goTo((current() + 1) % dots.length);
   }, INTERVAL_MS);
});
