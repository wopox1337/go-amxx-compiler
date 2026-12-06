import { readFile } from "node:fs/promises";
import { WASI } from "node:wasi";

const [, , modulePath] = process.argv;
if (!modulePath) {
  console.error("Usage: node scripts/test-wasi-vfs.mjs compiler.test.wasm");
  process.exitCode = 2;
} else {
  const wasi = new WASI({
    version: "preview1",
    args: ["compiler.test", "-test.v", "-test.run", "^Test(Virtual(Workspace|DeterministicDiagnostics|PathsAndCancellation|AMXXGolden|Reproducible)|ParallelVirtualInvocations)$"],
    preopens: {},
  });
  const wasm = await WebAssembly.instantiate(await readFile(modulePath), wasi.getImportObject());
  process.exitCode = wasi.start(wasm.instance);
}
