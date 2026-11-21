function fetchUser(id: number): Promise<string> {
  return new Promise((resolve) => {
    setTimeout(() => resolve(`user${id}`), id * 100);
  });
}

async function main() {
  const start = Date.now();
  const ids = [1, 2, 3];

  const users = await Promise.all(ids.map((id) => fetchUser(id)));

  console.log(users);
  console.log(`${Math.round((Date.now() - start) / 100) * 100}ms`);
}

main();
