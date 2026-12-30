// Run src/check_videos.met on wasm. Give the module as the argument.
import * as fs from "node:fs"
import {instantiateMetall, MetallExit} from "../thumbnail.ts"
import {openNodeFile} from "./node_files.mts"
import {fileImports} from "./thumbnail.mts"

const {instance} = await instantiateMetall(fs.readFileSync(process.argv[2]), {
    write: (fd, text) => fs.writeSync(fd, text),
    imports: fileImports(() => instance.exports.memory as WebAssembly.Memory, openNodeFile),
})
try {
    process.exitCode = (instance.exports.main as (argc: number, argv: number) => number)(0, 0)
} catch (e) {
    if (!(e instanceof MetallExit)) {
        throw e
    }
    process.exitCode = e.code
}
