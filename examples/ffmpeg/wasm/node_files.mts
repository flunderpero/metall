import * as fs from "node:fs"
import type {OpenFile} from "./thumbnail.mts"

/** Open a file of this computer. A directory reads as the names in it, one per line. */
export const openNodeFile: OpenFile = (path) => {
    const stat = fs.statSync(path, {throwIfNoEntry: false})
    if (!stat) {
        return undefined
    }
    if (stat.isDirectory()) {
        const names = Buffer.from(fs.readdirSync(path).join("\n"))
        return {size: names.length, read: (offset, len) => names.subarray(offset, offset + len)}
    }
    const file = fs.openSync(path, "r")
    return {
        size: stat.size,
        read: (offset, len) => {
            const buf = Buffer.alloc(len)
            return buf.subarray(0, fs.readSync(file, buf, 0, len, offset))
        },
        close: () => fs.closeSync(file),
    }
}
