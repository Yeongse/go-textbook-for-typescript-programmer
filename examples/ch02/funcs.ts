function divmod(a: number, b: number): [number, number] {
  if (b === 0) {
    throw new Error("division by zero");
  }
  return [Math.trunc(a / b), a % b];
}

try {
  const [q, r] = divmod(17, 5);
  console.log(q, r);
  divmod(1, 0);
} catch (e) {
  console.log((e as Error).message);
}
