const s = "Go言語";

console.log(s.length); // UTF-16 のコード単位の数
console.log(s[2]);
console.log(new TextEncoder().encode(s).length); // UTF-8 のバイト数

for (const ch of s) {
  console.log(ch);
}
