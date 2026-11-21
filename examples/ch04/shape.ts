interface Shape {
  area(): number;
}

class Rect {
  w: number;
  h: number;
  constructor(w: number, h: number) {
    this.w = w;
    this.h = h;
  }
  area(): number {
    return this.w * this.h;
  }
}

// implements と書いていないが、形が合うので Shape として渡せる
const shapes: Shape[] = [new Rect(2, 3), { area: () => 10 }];

let total = 0;
for (const s of shapes) {
  total += s.area();
}
console.log(total);
