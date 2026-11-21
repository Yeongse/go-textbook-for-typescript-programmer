class Account {
  readonly id: string;
  private balance = 0;

  constructor(id: string) {
    this.id = id;
  }

  deposit(amount: number) {
    this.balance += amount;
  }

  getBalance(): number {
    return this.balance;
  }
}

const a = new Account("acc-1");
a.deposit(100);
console.log(a.id, a.getBalance());
