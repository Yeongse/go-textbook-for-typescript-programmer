function slowOp(ms: number, signal: AbortSignal): Promise<string> {
  return new Promise((resolve, reject) => {
    const timer = setTimeout(() => resolve("done"), ms);
    signal.addEventListener("abort", () => {
      clearTimeout(timer);
      reject(signal.reason);
    });
  });
}

async function main() {
  const signal = AbortSignal.timeout(100); // 100ミリ秒で打ち切る

  console.log(await slowOp(20, signal));

  try {
    await slowOp(500, signal);
  } catch (e) {
    console.log((e as Error).name);
  }
}

main();
