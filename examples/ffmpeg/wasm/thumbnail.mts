// Make thumbnails and convert videos with the wasm module, in Node or in a web worker.
//
// src/wasm.met and wasm/host.c declare the functions that the module imports.
import {instantiateMetall} from "../thumbnail.ts"
import type {MetallImports, Source} from "../thumbnail.ts"

/** A file that the module reads in pieces. A `Blob` in a worker can be one with `FileReaderSync`. */
export type VideoFile = {
    size: number
    /** Return at most `len` bytes from `offset`, and none at the end of the file. */
    read(offset: number, len: number): Uint8Array
    close?(): void
}

/** Return the file, or `undefined` if there is none with this path. */
export type OpenFile = (path: string) => VideoFile | undefined

export type Thumbnail = {
    jpeg: Uint8Array
    width: number
    height: number
    /** Where the keyframe is in the video, or `undefined` if the file does not say it. */
    seconds?: number
}

export type Options = {
    /** Take the last keyframe up to this time in seconds. The default is 0. */
    at?: number
    /** The length of the longer side in pixels. The default is 320. */
    size?: number
}

export type Conversion = {
    /** An MP4 file. */
    video: Blob
    width: number
    height: number
    seconds: number
    /** `unsupported` means that the video has sound, but FFmpeg cannot decode it. */
    sound: "kept" | "none" | "unsupported"
}

/** A file that the module writes. It stays in memory. */
export class CreatedFile implements VideoFile {
    size = 0
    // One large array would have to be copied each time it grows.
    #pieces: Uint8Array<ArrayBuffer>[] = []
    static readonly #pieceSize = 1024 * 1024

    write(offset: number, data: Uint8Array): void {
        this.size = Math.max(this.size, offset + data.length)
        while (this.#pieces.length * CreatedFile.#pieceSize < this.size) {
            this.#pieces.push(new Uint8Array(CreatedFile.#pieceSize))
        }
        for (let done = 0; done < data.length;) {
            const {piece, at} = this.#find(offset + done)
            const part = data.subarray(done, done + piece.length - at)
            piece.set(part, at)
            done += part.length
        }
    }

    read(offset: number, len: number): Uint8Array {
        const end = Math.min(offset + len, this.size)
        if (offset >= end) {
            return new Uint8Array()
        }
        const {piece, at} = this.#find(offset)
        return piece.subarray(at, at + end - offset)
    }

    toBlob(type: string): Blob {
        return new Blob(this.#pieces, {type}).slice(0, this.size, type)
    }

    #find(offset: number): {piece: Uint8Array<ArrayBuffer>, at: number} {
        const at = offset % CreatedFile.#pieceSize
        return {piece: this.#pieces[(offset - at) / CreatedFile.#pieceSize], at}
    }
}

/**
 * The imports that give files to the module. `memory` returns the memory of the instance.
 *
 * The files that the module writes go into `created`. The module can also read them again.
 */
export function fileImports(
    memory: () => WebAssembly.Memory, open: OpenFile, created = new Map<string, CreatedFile>(),
): MetallImports {
    const files = new Map<number, VideoFile>()
    let nextHandle = 1
    const pathAt = (path: number, len: number) => new TextDecoder().decode(new Uint8Array(memory().buffer, path, len))
    return {
        host_open: (path: number, len: number) => {
            const name = pathAt(path, len)
            const file = created.get(name) ?? open(name)
            if (!file) {
                return -1
            }
            files.set(nextHandle, file)
            return nextHandle++
        },
        host_create: (path: number, len: number) => {
            const file = new CreatedFile()
            created.set(pathAt(path, len), file)
            files.set(nextHandle, file)
            return nextHandle++
        },
        host_move: (from: number, fromLen: number, to: number, toLen: number) => {
            const file = created.get(pathAt(from, fromLen))
            if (!file) {
                return -1
            }
            created.delete(pathAt(from, fromLen))
            created.set(pathAt(to, toLen), file)
            return 0
        },
        host_delete: (path: number, len: number) => {
            created.delete(pathAt(path, len))
        },
        host_write_at: (handle: number, data: number, len: number, offset: bigint) => {
            (files.get(handle) as CreatedFile).write(Number(offset), new Uint8Array(memory().buffer, data, len))
        },
        host_close: (handle: number) => {
            files.get(handle)!.close?.()
            files.delete(handle)
        },
        host_size: (handle: number) => BigInt(files.get(handle)!.size),
        host_read: (handle: number, buf: number, len: number, offset: bigint) => {
            const data = files.get(handle)!.read(Number(offset), len)
            new Uint8Array(memory().buffer).set(data, buf)
            return data.length
        },
    }
}

function concat(pieces: Uint8Array[]): Uint8Array {
    const all = new Uint8Array(pieces.reduce((len, piece) => len + piece.length, 0))
    let at = 0
    for (const piece of pieces) {
        all.set(piece, at)
        at += piece.length
    }
    return all
}

export type VideoTools = {
    /** Return a keyframe of the video as a JPEG image. */
    thumbnail(path: string, options?: Options): Thumbnail
    /** Return a 720p version that every browser can play. */
    convert(path: string): Conversion
    /**
     * Do a part of `convert()`, and return `undefined` if there is more to do. Call it again then.
     *
     * It takes about `seconds`, and up to one piece of 8 seconds of the video longer. The finished
     * pieces stay in memory until the end, so they are lost with the page.
     */
    convertWithin(path: string, seconds: number): Conversion | undefined
}

/**
 * Load `thumbnail.wasm`. The returned functions can be called many times. They throw an error
 * if they cannot do it for a video.
 *
 * Metall does not free memory on wasm yet, so each call keeps some hundred kilobytes.
 * Load the module again after some thousand calls.
 */
export async function loadVideoTools(wasm: Source, open: OpenFile): Promise<VideoTools> {
    const created = new Map<string, CreatedFile>()
    let conversion: Omit<Conversion, "video"> | undefined
    let video = ""
    let pieces: Uint8Array[] = []
    let done: Omit<Thumbnail, "jpeg"> | undefined
    let failure = ""
    const memory = () => instance.exports.memory as WebAssembly.Memory
    const {instance} = await instantiateMetall(wasm, {imports: {
        ...fileImports(memory, open, created),
        host_video_path: (buf: number, capacity: number) =>
            new TextEncoder().encodeInto(video, new Uint8Array(memory().buffer, buf, capacity)).written,
        host_write: (data: number, len: number) => {
            pieces.push(new Uint8Array(memory().buffer, data, len).slice())
        },
        host_done: (width: number, height: number, hasTime: number, nanoseconds: bigint) => {
            done = {width, height, seconds: hasTime ? Number(nanoseconds) / 1e9 : undefined}
        },
        host_converted: (width: number, height: number, nanoseconds: bigint, sound: number) => {
            const names = {1: "kept", 2: "none", 3: "unsupported"} as const
            conversion = {width, height, seconds: Number(nanoseconds) / 1e9, sound: names[sound as 1 | 2 | 3]}
        },
        host_failed: (name: number, len: number) => {
            failure = new TextDecoder().decode(new Uint8Array(memory().buffer, name, len))
        },
    }})
    const extract = instance.exports.extract as (microseconds: bigint, size: bigint) => void
    const convert = instance.exports.convert as () => void
    const convertWithin = instance.exports.convert_within as (microseconds: bigint) => void
    const takeConversion = (path: string): Conversion => {
        // This is the name in src/wasm.met.
        const file = created.get(`${path}.mp4`)!
        created.delete(`${path}.mp4`)
        return {video: file.toBlob("video/mp4"), ...(conversion as Omit<Conversion, "video">)}
    }
    return {
        thumbnail(path, options = {}) {
            video = path
            pieces = []
            done = undefined
            extract(BigInt(Math.trunc((options.at ?? 0) * 1e6)), BigInt(options.size ?? 320))
            if (!done) {
                throw new Error(`${path}: ${failure}`)
            }
            return {jpeg: concat(pieces), ...(done as Omit<Thumbnail, "jpeg">)}
        },
        convert(path) {
            video = path
            conversion = undefined
            convert()
            if (!conversion) {
                throw new Error(`${path}: ${failure}`)
            }
            return takeConversion(path)
        },
        convertWithin(path, seconds) {
            video = path
            conversion = undefined
            failure = ""
            convertWithin(BigInt(Math.trunc(seconds * 1e6)))
            if (failure) {
                throw new Error(`${path}: ${failure}`)
            }
            return conversion ? takeConversion(path) : undefined
        },
    }
}
