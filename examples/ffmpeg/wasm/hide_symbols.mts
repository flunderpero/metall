// Make every symbol of a wasm object file local, except for the given ones.
//
//     node hide_symbols.mts <in.o> <out.o> <symbol>...
//
// FFmpeg needs a C library. That library and the runtime of Metall both define
// `write`, `exit`, `fflush` and more, and they do not take the same arguments.
// `llvm-objcopy --keep-global-symbol` does this for other object files, but it
// does not support wasm.
//
// The format is at https://github.com/WebAssembly/tool-conventions/blob/main/Linking.md
import * as fs from "node:fs"

const [input, output, ...keep] = process.argv.slice(2)
const bytes = fs.readFileSync(input)
let at = 8

function readNumber(): number {
    let value = 0
    for (let shift = 0; ; shift += 7) {
        const byte = bytes[at++]
        value += (byte & 0x7f) * 2 ** shift
        if (byte < 0x80) {
            return value
        }
    }
}

function readName(): string {
    const len = readNumber()
    at += len
    return bytes.toString("utf8", at - len, at)
}

const customSection = 0
const symbolTable = 8
const [kindData, kindSection] = [1, 3]
const [bindingMask, bindingLocal, isUndefined, hasName] = [0x03, 0x02, 0x10, 0x40]

const missing = new Set(keep)
while (at < bytes.length) {
    const id = bytes[at++]
    const len = readNumber()
    const end = at + len
    if (id === customSection && readName() === "linking") {
        readNumber() // The version.
        while (at < end) {
            const type = bytes[at++]
            const typeLen = readNumber()
            const typeEnd = at + typeLen
            if (type === symbolTable) {
                hideSymbols()
            }
            at = typeEnd
        }
    }
    at = end
}
if (missing.size > 0) {
    throw new Error(`${input} does not define ${[...missing].join(", ")}`)
}
fs.writeFileSync(output, bytes)

function hideSymbols() {
    const count = readNumber()
    for (let i = 0; i < count; i++) {
        const kind = bytes[at++]
        const flagsAt = at
        const flags = readNumber()
        const isDefined = (flags & isUndefined) === 0
        if (kind === kindSection) {
            readNumber()
            continue
        }
        let name = ""
        if (kind === kindData) {
            name = readName()
            if (isDefined) {
                readNumber()
                readNumber()
                readNumber()
            }
        } else {
            readNumber()
            if (isDefined || (flags & hasName) !== 0) {
                name = readName()
            }
        }
        if (isDefined && !missing.delete(name)) {
            bytes[flagsAt] = (bytes[flagsAt] & ~bindingMask) | bindingLocal
        }
    }
}
