// An island is a module that exports mount(el, props). This one is plain
// TypeScript; Preact, Solid and the like mount the same way.
export function mount(el: HTMLElement, props: { start: number }) {
  let n = props.start;
  const button = document.createElement("button");
  const render = () => (button.textContent = String(n));
  button.addEventListener("click", () => {
    n++;
    render();
  });
  render();
  el.replaceChildren(button);
}
