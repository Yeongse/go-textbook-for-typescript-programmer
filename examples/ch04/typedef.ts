type UserID = number;
type OrderID = number;

function find(id: UserID): string {
  return `user ${id}`;
}

const uid: UserID = 1;
const oid: OrderID = 2;

console.log(find(uid));
console.log(find(oid)); // 型が同じ形なので通ってしまう
