/**
 * The JavaScript side of `std.test.panics`.
 *
 * A panic ends a wasm program, and wasm has no fork to panic in a copy. So the first run that
 * arrives at a call of `test.panics` calls the function itself and ends there. We remember what
 * happened and start the program again. The next run gets that result and goes on.
 *
 * This only works if the program takes the same path in each run.
 */

import {MetallExit, runMetall as runOnce} from "./wasm_harness.ts"
import type {RunOptions, Source} from "./wasm_harness.ts"

/** How the function ended and what it printed. */
type Result = {
    panicked: boolean
    output: Uint8Array
}

/** Thrown to end a run when the function returned or called `exit`. */
const FUNCTION_RETURNED = {}

/** Like `runMetall` of the harness, but the program can call `test.panics`. */
export async function runMetall(src: Source, options: RunOptions = {}): Promise<number> {
    const write = options.write
    if (!write) {
        throw new Error("test.panics: `options.write` is missing")
    }
    // There is one entry for each call of `test.panics` that a run has reached so far. "pending"
    // means that the run has to call the function. If that function calls `test.panics` as well,
    // more entries follow a pending one.
    const calls: ("pending" | Result)[] = []
    for (;;) {
        let reached = 0
        let pending = calls.lastIndexOf("pending")
        // Up to here, the run only repeats what an earlier run has printed.
        const repeated = pending >= 0 ? pending + 1 : calls.length
        let last: Result
        let output = ""
        const imports = {
            ...options.imports,
            exit: (code: number) => {
                throw pending >= 0 ? FUNCTION_RETURNED : new MetallExit(code)
            },
            // Return 0 if the program has to call the function, 1 if it returned and 2 if it panicked.
            __test_panics_begin: (): bigint => {
                if (reached === calls.length) {
                    pending = reached
                    calls.push("pending")
                    output = ""
                }
                const call = calls[reached]
                reached += 1
                if (call === "pending") {
                    return 0n
                }
                last = call
                return call.panicked ? 2n : 1n
            },
            __test_panics_end: () => {
                throw FUNCTION_RETURNED
            },
            __test_panics_output_len: (): bigint => BigInt(last.output.length),
            __test_panics_output_byte: (i: bigint): bigint => BigInt(last.output[Number(i)]),
        }
        const writeOrCollect = (fd: number, text: string) => {
            if (reached < repeated) {
                return
            }
            if (pending >= 0) {
                output += text
            } else {
                write(fd, text)
            }
        }
        let code = 1
        let panicked = true
        try {
            code = await runOnce(src, {imports, write: writeOrCollect})
        } catch (e) {
            if (e === FUNCTION_RETURNED) {
                panicked = false
            } else if (pending < 0 || !(e instanceof RangeError)) { // A stack overflow is a RangeError.
                throw e
            }
        }
        if (reached < calls.length) {
            throw new Error(
                "test.panics: The program runs again after each test.panics(), " +
                "but this time it took a different path and never arrived at the same call.",
            )
        }
        if (pending < 0) {
            return code
        }
        // The next run does not call the function again, so it never sees the calls inside of it.
        calls.length = pending
        calls.push({panicked, output: new TextEncoder().encode(output)})
    }
}
