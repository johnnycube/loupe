// The film on the home page. The same answers as in the app (frontend/src/lib/SwipeCard.svelte and +page.svelte):
// right keeps, left passes, up and Backspace take the last answer back, a drag counts from 100 px on. As in the app, the
// last picture cannot be undone. A button that has nothing to do keeps the focus, so it is aria-disabled, not disabled.
(() => {
  const table = document.querySelector('.table');
  if (!table) return;
  const films = [...table.querySelectorAll('.film')].map((film) => [...film.children]);
  const frames = films[0];
  const glass = table.querySelector('.glass');
  const count = table.querySelector('.table-count');
  const buttons = Object.fromEntries([...table.querySelectorAll('[data-do]')].map((b) => [b.dataset.do, b]));
  let at = Number(table.dataset.start);

  const set = (i, mark) => films.forEach((film) => (film[i].dataset.mark = mark));

  function show(said = '') {
    const left = frames.length - at;
    const kept = frames.filter((f) => f.dataset.mark === 'keep').length;
    table.style.setProperty('--i', Math.min(at, frames.length - 1));
    table.classList.toggle('done', !left);
    buttons.undo.ariaDisabled = !at || !left;
    buttons.pass.ariaDisabled = buttons.keep.ariaDisabled = !left;
    count.textContent = (said ? said + ' ' : '') + (left ? `${left} to review` : `All caught up. You kept ${kept} of ${frames.length}.`);
  }
  function decide(mark) {
    if (at >= frames.length) return;
    const title = frames[at].dataset.title;
    set(at++, mark);
    show(`${title}: ${mark === 'keep' ? 'kept' : 'passed'}.`);
  }
  function undo() {
    if (!at || at >= frames.length) return;
    set(--at, '');
    show();
  }
  function restart() {
    for (at = frames.length; at; ) set(--at, '');
    show();
    buttons.keep.focus({ preventScroll: true }); // the button that was pressed is gone
  }

  buttons.undo.onclick = undo;
  buttons.pass.onclick = () => decide('pass');
  buttons.keep.onclick = () => decide('keep');
  buttons.again.onclick = restart;

  // Left and right work from anywhere on the page while the film is in view. Up scrolls the page, so it undoes only
  // straight after an answer by key, or when the focus is on the table.
  let armed = false;
  addEventListener('pointerdown', () => (armed = false));
  addEventListener('keydown', (e) => {
    const inside = table.contains(document.activeElement);
    const free = document.activeElement === document.body || document.activeElement?.id === 'content';
    const box = table.getBoundingClientRect();
    const seen = box.bottom > 120 && box.top < innerHeight - 120;
    if (e.ctrlKey || e.altKey || e.metaKey || e.shiftKey || !seen || !(inside || free)) return;
    if (e.key === 'ArrowRight' || e.key === 'ArrowLeft') {
      if (at >= frames.length) return;
      decide(e.key === 'ArrowRight' ? 'keep' : 'pass');
      armed = true;
    } else if ((e.key === 'ArrowUp' || e.key === 'Backspace') && at && at < frames.length && (armed || inside)) {
      undo();
    } else {
      if (e.key !== 'Tab') armed = false;
      return;
    }
    e.preventDefault();
  });

  // Drag the loupe.
  let from = null;
  const pull = (dx) => {
    glass.style.setProperty('--dx', dx);
    glass.style.setProperty('--keep', Math.max(0, Math.min(dx / 100, 1)));
    glass.style.setProperty('--pass', Math.max(0, Math.min(-dx / 100, 1)));
  };
  const drop = (e) => {
    if (from === null) return;
    const dx = e.type === 'pointerup' ? e.clientX - from : 0;
    from = null;
    glass.classList.remove('held');
    pull(0);
    if (Math.abs(dx) > 100) decide(dx > 0 ? 'keep' : 'pass');
  };
  glass.addEventListener('pointerdown', (e) => {
    if (e.button || at >= frames.length) return;
    from = e.clientX;
    glass.setPointerCapture(e.pointerId);
    glass.classList.add('held');
  });
  glass.addEventListener('pointermove', (e) => from !== null && pull(e.clientX - from));
  glass.addEventListener('pointerup', drop);
  glass.addEventListener('pointercancel', drop);

  table.classList.add('live');
  show();
})();
