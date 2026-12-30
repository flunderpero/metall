// The web worker of src/index.html. Only a worker can read a file synchronously.
import {loadVideoTools} from "./thumbnail.mts"
import type {OpenFile} from "./thumbnail.mts"

type Request = {id: number, file: File, at: number, size: number}

let file: File
const reader = new FileReaderSync()

const openFile: OpenFile = (path) => {
    // A playlist also asks for its other files, and the page does not have them.
    if (path !== file.name) {
        return undefined
    }
    const opened = file
    return {
        size: opened.size,
        read: (offset, len) => new Uint8Array(reader.readAsArrayBuffer(opened.slice(offset, offset + len))),
    }
}

const load = () => loadVideoTools(new URL("../thumbnail.wasm", import.meta.url).href, openFile)
let loading = load()

self.onmessage = async ({data}: MessageEvent<Request>) => {
    try {
        const tools = await loading
        file = data.file
        const start = performance.now()
        const result = tools.thumbnail(file.name, {at: data.at, size: data.size})
        self.postMessage({id: data.id, thumbnail: result, milliseconds: performance.now() - start})
    } catch (e) {
        // A module that has crashed cannot be used again.
        if (e instanceof WebAssembly.RuntimeError) {
            loading = load()
        }
        self.postMessage({id: data.id, error: (e as Error).message})
    }
}
