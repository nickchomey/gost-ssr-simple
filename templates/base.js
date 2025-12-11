export default function Base(overrides = {}) {
  const context = {
    title: "Default Title",
    header: "Default Header",
    left: "Default Left Content",
    right: "Default Right Content",
    footer: "Default Footer",
    ...overrides
  };

  return Esc`
    <!DOCTYPE html>
    <html>
      <head>
        <title>${context.title}</title>
      </head>
      <body>
        <header>
          ${context.header}
        </header>
        <main>
          <section class="left">
            ${context.left}
          </section>
          <section class="right">
            ${context.right}
          </section>
        </main>
        <footer>
          ${context.footer}
        </footer>
      </body>
    </html>
  `;
}
