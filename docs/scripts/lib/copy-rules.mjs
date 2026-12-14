// The design system's character rules for long-form prose: no em dash, no en dash, no `%`,
// no emoji. Only copy is checked: the frontmatter's top-level `title` and `description` values
// are kept, while the rest of the frontmatter, fenced code, inline code and link URLs are
// blanked first, keeping line numbers.

const FORBIDDEN = /[—–%]|\p{Extended_Pictographic}/gu;
const FENCE = /^ {0,3}(`{3,}|~{3,})/;
const COPY_KEY = /^(?:title|description):\s*(.*)$/;

/** Blank frontmatter (except title and description values) and fenced code, line for line. */
function blankBlocks(lines) {
  const out = [...lines];
  let i = 0;
  if (out[0]?.trim() === '---') {
    const end = out.findIndex((line, n) => n > 0 && line.trim() === '---');
    if (end > 0) {
      for (; i <= end; i++) out[i] = out[i].match(COPY_KEY)?.[1] ?? '';
    }
  }
  let fence = null; // the opening marker while inside a fenced block
  for (; i < out.length; i++) {
    const marker = out[i].match(FENCE)?.[1];
    if (fence) {
      const closes = marker && marker[0] === fence[0] && marker.length >= fence.length && out[i].trim() === marker;
      out[i] = '';
      if (closes) fence = null;
    } else if (marker) {
      fence = marker;
      out[i] = '';
    }
  }
  return out;
}

/** Blank inline code spans and link URLs on one line. */
function blankInline(line) {
  return line
    .replace(/(`+)[\s\S]*?\1/g, '')
    .replace(/\]\([^)]*\)/g, ']')
    .replace(/<https?:[^>\s]*>/g, '');
}

/** Every forbidden character in the prose of a Markdown or MDX document, as { line, char }. */
export function copyViolations(text) {
  const violations = [];
  blankBlocks(text.split('\n')).forEach((line, i) => {
    for (const [char] of blankInline(line).matchAll(FORBIDDEN)) violations.push({ line: i + 1, char });
  });
  return violations;
}
