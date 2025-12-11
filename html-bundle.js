// deno:https://jsr.io/@hono/hono/4.10.7/src/utils/html.ts
var HtmlEscapedCallbackPhase = {
  Stringify: 1,
  BeforeStream: 2,
  Stream: 3
};
var raw = (value, callbacks) => {
  const escapedString = new String(value);
  escapedString.isEscaped = true;
  escapedString.callbacks = callbacks;
  return escapedString;
};
var escapeRe = /[&<>'"]/;
var stringBufferToString = async (buffer, callbacks) => {
  let str = "";
  callbacks ||= [];
  const resolvedBuffer = await Promise.all(buffer);
  for (let i = resolvedBuffer.length - 1; ; i--) {
    str += resolvedBuffer[i];
    i--;
    if (i < 0) {
      break;
    }
    let r = resolvedBuffer[i];
    if (typeof r === "object") {
      callbacks.push(...r.callbacks || []);
    }
    const isEscaped = r.isEscaped;
    r = await (typeof r === "object" ? r.toString() : r);
    if (typeof r === "object") {
      callbacks.push(...r.callbacks || []);
    }
    if (r.isEscaped ?? isEscaped) {
      str += r;
    } else {
      const buf = [
        str
      ];
      escapeToBuffer(r, buf);
      str = buf[0];
    }
  }
  return raw(str, callbacks);
};
var escapeToBuffer = (str, buffer) => {
  const match = str.search(escapeRe);
  if (match === -1) {
    buffer[0] += str;
    return;
  }
  let escape;
  let index;
  let lastIndex = 0;
  for (index = match; index < str.length; index++) {
    switch (str.charCodeAt(index)) {
      case 34:
        escape = "&quot;";
        break;
      case 39:
        escape = "&#39;";
        break;
      case 38:
        escape = "&amp;";
        break;
      case 60:
        escape = "&lt;";
        break;
      case 62:
        escape = "&gt;";
        break;
      default:
        continue;
    }
    buffer[0] += str.substring(lastIndex, index) + escape;
    lastIndex = index + 1;
  }
  buffer[0] += str.substring(lastIndex, index);
};
var resolveCallbackSync = (str) => {
  const callbacks = str.callbacks;
  if (!callbacks?.length) {
    return str;
  }
  const buffer = [
    str
  ];
  const context = {};
  callbacks.forEach((c) => c({
    phase: HtmlEscapedCallbackPhase.Stringify,
    buffer,
    context
  }));
  return buffer[0];
};

// deno:https://jsr.io/@hono/hono/4.10.7/src/helper/html/index.ts
var html = (strings, ...values) => {
  const buffer = [
    ""
  ];
  for (let i = 0, len = strings.length - 1; i < len; i++) {
    buffer[0] += strings[i];
    const children = Array.isArray(values[i]) ? values[i].flat(Infinity) : [
      values[i]
    ];
    for (let i2 = 0, len2 = children.length; i2 < len2; i2++) {
      const child = children[i2];
      if (typeof child === "string") {
        escapeToBuffer(child, buffer);
      } else if (typeof child === "number") {
        ;
        buffer[0] += child;
      } else if (typeof child === "boolean" || child === null || child === void 0) {
        continue;
      } else if (typeof child === "object" && child.isEscaped) {
        if (child.callbacks) {
          buffer.unshift("", child);
        } else {
          const tmp = child.toString();
          if (tmp instanceof Promise) {
            buffer.unshift("", tmp);
          } else {
            buffer[0] += tmp;
          }
        }
      } else if (child instanceof Promise) {
        buffer.unshift("", child);
      } else {
        escapeToBuffer(child.toString(), buffer);
      }
    }
  }
  buffer[0] += strings.at(-1);
  return buffer.length === 1 ? "callbacks" in buffer ? raw(resolveCallbackSync(raw(buffer[0], buffer.callbacks))) : raw(buffer[0]) : stringBufferToString(buffer, buffer.callbacks);
};

// html.js
function getTemplateBasePath() {
  return globalThis.__templateBasePath || "/templates";
}
async function Include(fragmentName, context = {}) {
  const templatePath = `${getTemplateBasePath()}/${fragmentName}.js`;
  const { default: templateFn } = await import(templatePath);
  return templateFn(
    typeof context === "object" && Object.keys(context).length === 0 ? void 0 : context
  );
}
function Super(childContent, { beforeParent = true, separator = "" } = {}) {
  return { __combine: true, childContent, options: { beforeParent, separator } };
}
async function Extend(parentName, context = {}) {
  const parent = await Include(parentName);
  const parentDoc = parent.toString();
  const processedContext = {};
  for (const [key, value] of Object.entries(context)) {
    if (value && value.__combine) {
      const sectionMatch = parentDoc.match(new RegExp(`<section class="${key}">(.*?)</section>`, "s"));
      const parentContent = sectionMatch ? sectionMatch[1] : "";
      const { beforeParent, separator } = value.options;
      const parts = beforeParent ? [value.childContent, separator, parentContent] : [parentContent, separator, value.childContent];
      processedContext[key] = Raw(parts.join(""));
    } else {
      processedContext[key] = value;
    }
  }
  return Include(parentName, processedContext);
}
export {
  html as Esc,
  Extend,
  Include,
  raw as Raw,
  Super
};
