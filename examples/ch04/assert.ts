function describe(v: unknown): string {
  if (v === null) return "null";
  if (typeof v === "number") return `number ${v}`;
  if (typeof v === "string") return `string "${v}"`;
  if (v instanceof Error) return `error ${v.message}`;
  return "other";
}

console.log(describe(null));
console.log(describe(42));
console.log(describe("go"));
console.log(describe(new Error("boom")));
console.log(describe([1, 2]));
