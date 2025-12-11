export default async function header(context = {}) {
    const { title = 'Default Title', subtitle } = context;
    return Esc`
        <div id="content">
            <h1>${title}</h1>
            ${subtitle ? Esc`<h2>${subtitle}</h2>` : ''}
            ${await Include('nav')}
        </div>
    `;
}
