/** Counts CJK characters and alphanumeric words, mirroring the Go sidebar count. */
export function countWords(text: string): number {
  let words = 0;
  let inWord = false;
  for (const ch of text) {
    if (/[㐀-䶿一-鿿]/.test(ch)) {
      words++;
      inWord = false;
    } else if (/[A-Za-z0-9]/.test(ch)) {
      if (!inWord) {
        words++;
        inWord = true;
      }
    } else {
      inWord = false;
    }
  }
  return words;
}

export function readingMinutes(words: number): number {
  return Math.max(1, Math.ceil(words / 300));
}
