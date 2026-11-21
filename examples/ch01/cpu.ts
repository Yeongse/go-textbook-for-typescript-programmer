// 待ちのない、CPUを使い続ける計算
function work(): number {
  let n = 0;
  for (let i = 0; i < 400_000_000; i++) {
    n += i % 7;
  }
  return n;
}

async function workAsync(): Promise<number> {
  return work();
}

async function main() {
  let start = Date.now();
  for (let i = 0; i < 4; i++) {
    work();
  }
  const seq = Date.now() - start;

  start = Date.now();
  await Promise.all([workAsync(), workAsync(), workAsync(), workAsync()]);
  const par = Date.now() - start;

  console.log(`順番に4回: ${seq}ミリ秒`);
  console.log(`Promise.allで4つ: ${par}ミリ秒`);
}
main();
