class Entity {
  id: string;
  constructor(id: string) {
    this.id = id;
  }
  describe(): string {
    return `id=${this.id}`;
  }
}

class User extends Entity {
  name: string;
  constructor(id: string, name: string) {
    super(id);
    this.name = name;
  }
}

function show(e: Entity) {
  console.log(e.describe());
}

const u = new User("u1", "alice");
console.log(u.id, u.describe());
show(u); // User は Entity の一種として渡せる
