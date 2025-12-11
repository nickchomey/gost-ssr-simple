// List template using Hono's html helper (via html-bundle.js)
// Esc and Raw are set as globals by the test runner

export function renderList(data) {
  // Use Raw() around array results to prevent double-escaping
  const itemsHtml = data.items.map(item => Esc`<li>${item}</li>`);

  return Esc`
    <div class="list-page">
      <h1>${data.heading}</h1>
      <ul>
        ${itemsHtml}
      </ul>
    </div>
  `;
}
