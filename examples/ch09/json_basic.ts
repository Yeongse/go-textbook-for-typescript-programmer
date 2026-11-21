type User = { id: number; name: string };

// idが文字列になっているJSON
const text = '{"id": "abc", "name": "alice"}';

const user = JSON.parse(text) as User; // 型を付けるが、中身は確かめない

console.log(typeof user.id);
console.log(user.id + 1);
