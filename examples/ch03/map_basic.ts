const ages = new Map<string, number>([
  ["alice", 30],
  ["bob", 25],
]);
ages.set("carol", 41);

console.log(ages.get("alice"));
console.log(ages.get("nobody")); // undefined
console.log(ages.has("nobody"));

ages.delete("bob");
console.log(ages.size);
console.log([...ages.keys()].sort());
