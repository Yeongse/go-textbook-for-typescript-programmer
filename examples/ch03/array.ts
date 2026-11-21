const a = [1, 2, 3];
const b = a; // 同じ配列を指す
b[0] = 9;

console.log(a, b);
console.log(a === b);
