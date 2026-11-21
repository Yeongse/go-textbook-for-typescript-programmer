const xs = [3, 1, 2];

const doubled = xs.map((x) => x * 2);
const evens = xs.filter((x) => x % 2 === 0);
const sorted = [...xs].sort((a, b) => a - b);

console.log(doubled, evens, sorted);
console.log(xs.includes(2), xs.indexOf(2));
console.log(Math.max(...xs));
