// The command line of src/main.met for the wasm module.
import * as fs from "node:fs"
import {parseArgs} from "node:util"
import {loadVideoTools} from "./thumbnail.mts"
import {openNodeFile} from "./node_files.mts"

const {values, positionals} = parseArgs({
    options: {at: {type: "string", default: "0"}, size: {type: "string", default: "320"}},
    allowPositionals: true,
})
const [video, output] = positionals
const at = Number(values.at)
const size = Number(values.size)
if (positionals.length !== 2 || !(at >= 0 && at < Infinity) || !(Number.isInteger(size) && size >= 1)) {
    console.error("Usage: main.mts <video> <image.jpg> [--at <seconds>] [--size <pixels>]")
    console.error("       main.mts <video> <new video.mp4>")
    process.exit(1)
}
const wasm = fs.readFileSync(new URL("../thumbnail.wasm", import.meta.url))
const tools = await loadVideoTools(wasm, openNodeFile)
try {
    if (output.endsWith(".mp4")) {
        const {video: converted, width, height, seconds, sound} = tools.convert(video)
        fs.writeFileSync(output, await converted.bytes())
        console.log(`${width}x${height}, ${seconds}s, sound: ${sound}`)
    } else {
        const {jpeg, width, height, seconds} = tools.thumbnail(video, {at, size})
        fs.writeFileSync(output, jpeg)
        console.log(`${width}x${height} at ${seconds === undefined ? "an unknown time" : `${seconds}s`}`)
    }
} catch (e) {
    console.error((e as Error).message)
    process.exit(1)
}
