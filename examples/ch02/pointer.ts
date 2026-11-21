function incValue(n: number) {
  n++;
}
function incObject(o: { n: number }) {
  o.n++;
}

let x = 1;
incValue(x);
console.log(x); // 数値はコピーされる

const box = { n: 1 };
incObject(box);
console.log(box.n); // オブジェクトは共有される
