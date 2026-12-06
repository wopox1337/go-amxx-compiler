import { readFile } from "node:fs/promises";
import { resolve } from "node:path";
import { WASI } from "node:wasi";

const [, , modulePath, ...args] = process.argv;
if (!modulePath) {
  console.error("Usage: node run-wasi.mjs amxxpc.wasm [compiler arguments]");
  process.exitCode = 2;
} else {
  const preopens = { "/": process.cwd() };
  if (process.env.AMXX_WASI_SDK) {
    const sdk = resolve(process.env.AMXX_WASI_SDK);
    preopens[sdk] = sdk;
  }
  const wasi = new WASI({
    version: "preview1",
    args: ["/amxxpc", ...args],
    env: { PWD: "/" },
    preopens,
    returnOnExit: true,
  });
  const wasm = await WebAssembly.instantiate(await readFile(modulePath), wasi.getImportObject());
  process.exitCode = wasi.start(wasm.instance);
}
