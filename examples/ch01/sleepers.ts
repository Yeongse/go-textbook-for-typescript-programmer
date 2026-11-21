const sleep = (ms: number) =>
  new Promise((resolve) => setTimeout(resolve, ms));

async function main() {
  const start = Date.now();

  const tasks = Array.from({ length: 1000 }, () => sleep(100));
  await Promise.all(tasks); // 1000個が終わるのを待つ

  const ms = Math.round((Date.now() - start) / 10) * 10;
  console.log(`1000個が約${ms}ミリ秒で終わった`);
}
main();
