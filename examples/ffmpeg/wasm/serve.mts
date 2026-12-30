// Serve src/index.html and the files it needs, for this computer only.
//
// A browser cannot run TypeScript, so this removes the types on the way.
import * as fs from "node:fs"
import * as http from "node:http"
import {stripTypeScriptTypes} from "node:module"

const files: Record<string, string> = {
    "/": "src/index.html",
    "/thumbnail.ts": "thumbnail.ts",
    "/thumbnail.wasm": "thumbnail.wasm",
    "/wasm/thumbnail.mts": "wasm/thumbnail.mts",
    "/wasm/worker.mts": "wasm/worker.mts",
}
const port = Number(process.argv[2] ?? 8000)

http.createServer((request, response) => {
    const file = files[request.url ?? ""]
    if (!file) {
        response.writeHead(404).end()
        return
    }
    const content = fs.readFileSync(new URL(`../${file}`, import.meta.url))
    if (file.endsWith("ts")) {
        response.writeHead(200, {"Content-Type": "text/javascript"})
        response.end(stripTypeScriptTypes(content.toString()))
        return
    }
    response.writeHead(200, {"Content-Type": file.endsWith(".wasm") ? "application/wasm" : "text/html"})
    response.end(content)
}).listen(port, "127.0.0.1", () => console.log(`http://localhost:${port}`))
