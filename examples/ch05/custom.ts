class ValidationError extends Error {
  field: string;
  constructor(field: string, reason: string) {
    super(`${field}: ${reason}`);
    this.field = field;
  }
}

function validate(age: number) {
  if (age < 0) {
    throw new ValidationError("age", "must not be negative");
  }
}

try {
  validate(-1);
} catch (e) {
  if (e instanceof ValidationError) {
    console.log("入力エラー:", e.field);
  } else {
    throw e;
  }
}
