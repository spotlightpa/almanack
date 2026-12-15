const allowedTags = new Set([
  "A",
  "B",
  "BLOCKQUOTE",
  "BR",
  "EM",
  "H1",
  "H2",
  "H3",
  "H4",
  "I",
  "LI",
  "OL",
  "P",
  "STRONG",
  "UL",
]);

const removedSelector =
  "[style*='color: red'], figure, hr, iframe, img, picture, script, style";

export function stripHTML(html: string): string {
  const doc = new DOMParser().parseFromString(html, "text/html");
  for (const el of doc.body.querySelectorAll(removedSelector)) {
    el.remove();
  }
  for (const el of [...doc.body.querySelectorAll("*")].reverse()) {
    if (!allowedTags.has(el.tagName)) {
      el.replaceWith(...el.childNodes);
      continue;
    }
    for (const attr of [...el.attributes]) {
      if (el.tagName !== "A" || attr.name !== "href") {
        el.removeAttribute(attr.name);
      }
    }
  }
  for (const el of doc.body.querySelectorAll("p, h1, h2, h3, h4, li")) {
    if (!el.textContent?.trim()) {
      el.remove();
    }
  }
  return doc.body.innerHTML;
}
