function parsePort(s: string): number {
  const n = Number.parseInt(s, 10); // 失敗しても例外にならず NaN を返す
  if (Number.isNaN(n)) {
    throw new Error(`invalid port "${s}"`);
  }
  return n;
}

for (const s of ["8080", "http"]) {
  try {
    console.log(parsePort(s));
  } catch (e) {
    console.log("失敗:", (e as Error).message);
  }
}
