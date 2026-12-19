// Hydrates <skellig-island> elements: when the island's strategy says so, its
// module is imported and mount(el, props) is called.
const when = {
  load: (_el, run) => run(),
  idle: (_el, run) =>
    "requestIdleCallback" in window ? requestIdleCallback(run) : setTimeout(run, 200),
  visible: (el, run) => {
    const io = new IntersectionObserver((entries) => {
      if (entries.some((e) => e.isIntersecting)) {
        io.disconnect();
        run();
      }
    });
    io.observe(el);
  },
};

customElements.define(
  "skellig-island",
  class extends HTMLElement {
    connectedCallback() {
      if (this.hydrating) return;
      this.hydrating = true;
      const schedule = when[this.getAttribute("hydrate")] ?? when.load;
      schedule(this, () => this.mount());
    }

    async mount() {
      const name = this.getAttribute("name");
      try {
        const mod = await import(this.getAttribute("src"));
        if (typeof mod.mount !== "function") {
          throw new Error(`islands/${name} does not export mount(el, props)`);
        }
        await mod.mount(this, JSON.parse(this.getAttribute("props") ?? "null"));
        this.setAttribute("hydrated", "");
      } catch (err) {
        console.error(`skellig: island ${name}`, err);
      }
    }
  },
);
