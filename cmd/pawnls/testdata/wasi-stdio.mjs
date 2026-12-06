import { readFile } from "node:fs/promises";
import { WASI } from "node:wasi";

// Test-only launcher: unlike the compiler's WASI runner, pawnls needs no
// preopened directory, environment, filesystem access, or SDK.
const [, , modulePath] = process.argv;
const wasi = new WASI({
  version: "preview1",
  args: ["pawnls"],
  env: {},
  preopens: {},
  returnOnExit: true,
});
const module = await WebAssembly.instantiate(await readFile(modulePath), wasi.getImportObject());
process.exitCode = wasi.start(module.instance);
