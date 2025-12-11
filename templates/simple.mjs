// Simple template using Hono's html helper (via html-bundle.js)
// Esc is set as a global by the test runner

export function renderSimple(data) {
  return Esc`
    <div class="page">
      <h1>${data.heading}</h1>
      <p>${data.message}</p>
    </div>
  `;
}
