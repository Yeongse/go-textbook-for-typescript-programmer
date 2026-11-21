function map<T, U>(xs: T[], f: (x: T) => U): U[] {
  const out: U[] = [];
  for (const x of xs) {
    out.push(f(x));
  }
  return out;
}

console.log(map([1, 2, 3], (n) => n * 2));
console.log(map(["a", "bb"], (s) => s.length));
