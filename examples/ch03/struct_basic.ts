type Point = { x: number; y: number };

const p: Point = { x: 1, y: 2 };
const q = p; // 同じオブジェクトを指す
q.x = 100;
console.log(p, q);

const r = { ...p }; // コピーは自分で作る
r.x = 0;
console.log(p.x, r.x);

const same = { x: 100, y: 2 };
console.log(p === same); // 中身が同じでも false
