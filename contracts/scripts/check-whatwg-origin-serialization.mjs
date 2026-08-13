const fixtures = [
  { input: "https://0x7f.0.0.1", expected: "https://127.0.0.1" },
  { input: "https://0177.0.0.1", expected: "https://127.0.0.1" },
  { input: "https://127.1", expected: "https://127.0.0.1" },
  { input: "https://127.0.1", expected: "https://127.0.0.1" },
  { input: "https://2130706433", expected: "https://127.0.0.1" },
  {
    input: "https://api0x7f.example.com",
    expected: "https://api0x7f.example.com",
  },
];

let failures = 0;
for (const { input, expected } of fixtures) {
  const actual = new URL(input).origin;
  if (actual !== expected) {
    failures += 1;
    console.error(
      `WHATWG URL.origin mismatch\n  input:    ${input}\n  expected: ${expected}\n  actual:   ${actual}`,
    );
  }
}

if (failures > 0) {
  console.error(
    `WHATWG Origin contract failed: ${failures} fixture(s) mismatched.`,
  );
  process.exitCode = 1;
} else {
  console.log(`WHATWG Origin contract passed: ${fixtures.length} fixtures.`);
}
