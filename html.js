export { html as Esc, raw as Raw } from "hono/html";

// Get template base path. Set globalThis.__templateBasePath to use absolute file paths
// (e.g., for Sobek standalone tests). Defaults to '/templates' for browser/HTTP usage.
function getTemplateBasePath() {
    return globalThis.__templateBasePath || '/templates';
}

export async function Include(fragmentName, context = {}) {
    const templatePath = `${getTemplateBasePath()}/${fragmentName}.js`;
    const { default: templateFn } = await import(templatePath);

    return templateFn(
        (typeof context === 'object' && Object.keys(context).length === 0) ? undefined : context
    );
}

// Renamed from withParent to Super
export function Super(childContent, { beforeParent = true, separator = '' } = {}) {
    return { __combine: true, childContent, options: { beforeParent, separator } };
}

export async function Extend(parentName, context = {}) {
    // First get parent defaults
    const parent = await Include(parentName);
    const parentDoc = parent.toString();

    // Process any Super() wrapped content
    const processedContext = {};
    for (const [key, value] of Object.entries(context)) {
        if (value && value.__combine) {
            const sectionMatch = parentDoc.match(new RegExp(`<section class="${key}">(.*?)</section>`, 's'));
            const parentContent = sectionMatch ? sectionMatch[1] : '';
            const { beforeParent, separator } = value.options;
            const parts = beforeParent ?
                [value.childContent, separator, parentContent] :
                [parentContent, separator, value.childContent];
            processedContext[key] = Raw(parts.join(''));
        } else {
            processedContext[key] = value;
        }
    }

    return Include(parentName, processedContext);
}


/* // Truncate with ellipsis (using substring would work too since we only use positive numbers)
export function Truncate(str, length = 100) {
    return str.length > length ? `${str.slice(0, length)}...` : str;
    } */

/*
// Format dates consistently
// Can probably use Temporal API, but leaving this to prompt me later
export function DateFormat(date, format = 'short') {
    const d = date instanceof Date ? date : new Date(date);
    return format === 'short' ? d.toLocaleDateString() :
        format === 'long' ? d.toLocaleString() :
            format === 'relative' ? getRelativeTime(d) :
                d.toISOString();
} */
/*
// Safe number formatting
// Dont need this. But can prompt me how to use Intl.NumberFormat later
export function NumberFormat(num, locale = 'en-US', options = {}) {
    return new Intl.NumberFormat(locale, options).format(num);
} */
/*
// Cache expensive template results
// If i were to do this, it would surely be better to do via Signals
const cache = new Map();
export function Cache(key, ttl, generator) {
    const entry = cache.get(key);
    if (entry && Date.now() - entry.time < ttl) {
        return entry.value;
    }
    const value = generator();
    cache.set(key, { value, time: Date.now() });
    return value;
} */

// GRAVEYARD - OLD CODE

/*
// Discovered that this doesnt really help at all - its not even necessarily cleaner than just using array.map directly in the template, and seems to require using promises, escaping, raw, join etc... in order to properly escape nested templates.
export async function For(context, template) {
    const results = await Promise.all(context.map(template));
    // return Raw(results.join(''));
    // return Raw(results);
    return results;
    // return context.map(template);
    // return context.map(item => fn(item)); // this might be the actual solution, but it is literally the same as just using array.map
}
*/


/*
// Each() was an experiment in abstracting different types of iteration.
// We decided against using it because:
// 1. Native methods (array.map, Object.entries().map, [...Set].map) are more explicit
// 2. Template authors can better understand the data structure they're working with
// 3. Better IDE/tooling support with native methods
// 4. Easier debugging when data types are clear
// 5. One less abstraction to learn/maintain
export function Each(data, fn) {
const items = data instanceof Map || data instanceof Set
    ? [...data]
    : typeof data === 'object' && !Array.isArray(data)
        ? Object.entries(data)
        : Array.isArray(data)
            ? data
            : [];

return items.map(item => fn(item));
}
*/

/*
//from Templeo - seems to allow putting comments in the template literal but not sure if i can use/need it. would need to nest it within a dynamic placeholder  in the template literal
//
// Esc`
// <div>asdf</div>
// ${comment`comment string here`}
// <div>asdf</div>
export function comment() {
    return "";
}
 */


