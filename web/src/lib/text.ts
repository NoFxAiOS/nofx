/**
 * Text utilities
 *
 * stripLeadingIcons: removes decorative emoji/symbols at the start of a
 * translated string or title, so components can place their own icon without
 * showing a duplicate.
 */

/**
 * Strip leading decorative emoji/symbols and any following separators (spaces/colons/dots, etc.).
 */
export function stripLeadingIcons(input: string | undefined | null): string {
  if (!input) return ''
  let s = String(input)

  // 1) Strip common emoji/symbol blocks:
  //    - BMP symbol ranges (arrows, misc symbols, geometric shapes, dingbats, misc technical, etc.)
  //    - Astral-plane emoji ranges (U+1F000–U+1FAFF) written with braces so the
  //      engine parses them as full code points rather than \u1F00 + "0".
  //    - ZWJ (U+200D), variation selectors (U+FE0E/U+FE0F), and common text-presented symbols
  //      (© ® ™ ℹ ‼ ⁉ 〰 〽 ㊗ ㊙) so compound emoji like ⚠️, ❤️, 👨‍👩‍👧, 🏳️‍🌈, ©️
  //      are removed whole instead of leaving invisible leftovers.
  //    - Keycap sequences (digit/#/* + optional VS16 + U+20E3) handled via alternation
  //      so 1️⃣ etc. are removed whole.
  s = s.replace(
    /^(?:[\s\u2190-\u21FF\u2300-\u23FF\u2460-\u24FF\u25A0-\u25FF\u2600-\u27BF\u2B00-\u2BFF\u200D\uFE0E\uFE0F\u00A9\u00AE\u2122\u2139\u203C\u2049\u3030\u303D\u3297\u3299\u{1F000}-\u{1FAFF}]|[0-9#*]\uFE0F?\u20E3)+/u,
    ''
  )

  // 2) Strip any leading separators that may remain (spaces, hyphens, colons, middle dots, etc.)
  s = s.replace(/^[\s\-:•·]+/, '')

  return s.trim()
}

export default { stripLeadingIcons }
