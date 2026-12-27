# Error return trace tests

All tests in this file run with `ErrorTracing` enabled. They pin the behavior of
the automatic error return trace, including its limitations.

## Basics

**a `try` chain records one frame per function the error leaves**

`deep` returns `AppErr.not_found`, and `middle`, `top` and `main` each pass it
on with `try`. `main` fails with the error's name followed by one trace line per
function the error left, deepest first, each at the line it left from.

```metall
enum AppErr Err = not_found

fun deep() !Int {
    return AppErr.not_found
}

fun middle() !Int {
    try deep()
}

fun top() !Int {
    let n = try middle()
    n
}

fun main() !void {
    let n = try top()
    DebugIntern.print_int(n)
}
```

```panic
failed: test.AppErr.not_found
error trace:
  test.met:4:5 in test.deep
  test.met:8:5 in test.middle
  test.met:12:13 in test.top
  test.met:17:13 in test.main
```

**successful error-union chain records nothing**

When no error is returned, the happy path produces no trace and exits cleanly.

```metall
enum AppErr Err = not_found

fun deep(fail Bool) !Int {
    if fail { return AppErr.not_found }
    7
}

fun main() !void {
    let n = try deep(false)
    DebugIntern.print_int(n)
}
```

```output
7
```

## Nested error carriers

**an error nested inside a `?!Int` is still recorded where it was returned**

`produce` returns a `Result<Int>` holding `AppErr.boom`, which wraps into the
`Option` of its `?!Int` return type. The trace still names `produce`, so an
error carried inside another carrier keeps the frame it was returned from.

```metall
enum AppErr Err = boom

fun produce() ?!Int {
    return Result<Int>(AppErr.boom)
}

fun consume() !Int {
    match produce() {
        case None: return AppErr.boom
        else r: try r
    }
}

fun main() !void {
    let n = try consume()
    DebugIntern.print_int(n)
}
```

```panic
failed: test.AppErr.boom
error trace:
  test.met:4:5 in test.produce
  test.met:10:17 in test.consume
  test.met:15:13 in test.main
```

```panic:self-host
failed: test.AppErr.boom
error trace:
  test.met:10:17 in test.consume
  test.met:15:13 in test.main
```

## Printing the trace yourself

**errors.dump() prints a caught error's trace without main failing**

`caught` handles `deep`'s error in a `try ... else` block and calls
`errors.dump()`, which prints the trace of the error being handled. `main`
returns `void` and exits cleanly, so printing a trace does not require failing.

```metall
use std.errors

enum AppErr Err = boom

fun deep() !Int {
    return AppErr.boom
}

fun caught() Int {
    try deep() else {
        errors.dump()
        return -1
    }
}

fun main() void {
    DebugIntern.print_int(caught())
}
```

```output
error trace:
  test.met:6:5 in test.deep
-1
```

## Reset between error chains

A trace belongs to one error. Returning an error starts its trace over, and
`try` adds a frame to the trace of the error it is passing on, so frames from an
earlier error never appear in a later one's trace.

**two independent caught errors each show only their own trace**

`first` and `second` each return an error, handle it, and dump. `AppErr.b`
starts its own trace, so the second dump shows `do_second` alone and not the
frame recorded for `AppErr.a`.

```metall
use std.errors

enum AppErr Err = a | b

fun do_first() !Int {
    return AppErr.a
}

fun first() Int {
    try (do_first()) else {
        errors.dump()
        return -1
    }
}

fun do_second() !Int {
    return AppErr.b
}

fun second() Int {
    try (do_second()) else {
        errors.dump()
        return -2
    }
}

fun main() void {
    _ = first()
    _ = second()
}
```

```output
error trace:
  test.met:6:5 in test.do_first
error trace:
  test.met:17:5 in test.do_second
```

**an error that was handled adds nothing to a later error's trace**

`caught` handles `AppErr.a` and returns -1 without dumping it. `main` then fails
with the unrelated `AppErr.b`, whose trace holds `bad` and `main` only, so
handling an error leaves no frames behind for the next one.

```metall
enum AppErr Err = a | b

fun do_a() !Int {
    return AppErr.a
}

fun caught() Int {
    try (do_a()) else {
        return -1
    }
}

fun bad() !Int {
    return AppErr.b
}

fun main() !void {
    _ = caught()
    let n = try bad()
    DebugIntern.print_int(n)
}
```

```panic
failed: test.AppErr.b
error trace:
  test.met:14:5 in test.bad
  test.met:19:13 in test.main
```

**returning a different error from a handler starts a new trace**

`middle` handles `deep`'s `AppErr.first` and returns `AppErr.second` instead.
The trace names `middle` and `main` and not `deep`, because the frames belong to
the error being returned, not to the one that caused it.

```metall
enum AppErr Err = first | second

fun deep() !Int {
    return AppErr.first
}

fun middle() !Int {
    try deep() else {
        return AppErr.second
    }
}

fun main() !void {
    let n = try middle()
    DebugIntern.print_int(n)
}
```

```panic
failed: test.AppErr.second
error trace:
  test.met:9:9 in test.middle
  test.met:14:13 in test.main
```

**errors.dump() is re-printable, not draining**

Calling `errors.dump()` twice prints the same trace twice. Dumping reads the
current trace and leaves it in place, so a handler can print it as often as it
likes.

```metall
use std.errors

enum AppErr Err = boom

fun deep() !Int {
    return AppErr.boom
}

fun caught() Int {
    try (deep()) else {
        errors.dump()
        errors.dump()
        return -1
    }
}

fun main() void {
    DebugIntern.print_int(caught())
}
```

```output
error trace:
  test.met:6:5 in test.deep
error trace:
  test.met:6:5 in test.deep
-1
```

## Truncation

**deep recursion truncates at 32 frames and reports how many were dropped**

`rec` recurses 40 deep, so the error passes 42 frames on its way out and only
the first 32 are kept. Truncation keeps the earliest frames, the ones nearest
the origin, and drops the latest, `main` among them. The last line reports how
many were dropped.

```metall
enum AppErr Err = boom

fun rec(n Int) !Int {
    if n == 0 { return AppErr.boom }
    let r = try rec(n - 1)
    r
}

fun main() !void {
    let n = try rec(40)
    DebugIntern.print_int(n)
}
```

```panic
failed: test.AppErr.boom
error trace:
  test.met:4:17 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  test.met:5:13 in test.rec
  ... 10 more frames elided
```

## Recorded location

**an error yielded by a `match` arm is recorded at the `match`, not the arm**

A frame records where the error leaves the function. `case Sel.a` yields
`AppErr.boom` as the tail expression of `pick`, so the error leaves through the
function's implicit return of the whole `match`, and that is the line recorded.
An error leaving through `return` or `try` is recorded at that statement, so
those stay arm-precise.

```metall
enum Sel U8 = a | b
enum AppErr Err = boom

fun pick(s Sel) !Int {
    match s {
        case Sel.a: AppErr.boom
        case Sel.b: 7
    }
}

fun main() !void {
    let n = try pick(Sel.a)
    DebugIntern.print_int(n)
}
```

```panic
failed: test.AppErr.boom
error trace:
  test.met:5:5 in test.pick
  test.met:12:13 in test.main
```

**an error is recorded where it is returned, not where it is built**

`produce` builds two `AppErr.boom` values and returns one of them two lines
later. Only the `return` line appears in the trace. Building an error value
records nothing, so an error kept in a variable or never returned costs no
frame.

```metall
enum AppErr Err = boom

fun produce() !Int {
    let e = AppErr.boom
    let other = AppErr.boom
    return e
}

fun main() !void {
    let n = try produce()
    DebugIntern.print_int(n)
}
```

```panic
failed: test.AppErr.boom
error trace:
  test.met:6:5 in test.produce
  test.met:10:13 in test.main
```

**a bare tail call passes the callee's error on and keeps its frames**

`forward`'s body is `deep()` with no `try`, so the value it returns is the error
`deep` already returned. The trace holds `deep`, `forward` and `main`, because
passing an error on is not returning a new one and the earlier frames stay.

```metall
enum AppErr Err = boom

fun deep() !Int {
    return AppErr.boom
}

fun forward() !Int {
    deep()
}

fun main() !void {
    let n = try forward()
    DebugIntern.print_int(n)
}
```

```panic
failed: test.AppErr.boom
error trace:
  test.met:4:5 in test.deep
  test.met:8:5 in test.forward
  test.met:12:13 in test.main
```

## Threads

**a spawned thread's error trace survives the join**

`work` fails inside the closure `thread.spawn` runs. `t.join()` hands `main`
both the error and the frames recorded on the worker, so the trace starts at
`work` rather than at the join.

```metall !wasm
use std.thread
use std.errors

enum WorkErr Err = boom

fun work() !Int {
    return WorkErr.boom
}

fun main() !void {
    let @a = Arena()
    let t = try thread.spawn(@a, fun() !Int { try work() })
    let n = try (try t.join())
    DebugIntern.print_int(n)
}
```

```panic
failed: test.WorkErr.boom
error trace:
  test.met:7:5 in test.work
  test.met:12:47 in test.main.__fun_lit_0
  test.met:13:13 in test.main
```

**a successful thread leaves no trace**

```metall !wasm
use std.thread
use std.errors

fun work() !Int {
    7
}

fun main() !void {
    let @a = Arena()
    let t = try thread.spawn(@a, fun() !Int { try work() })
    let n = try (try t.join())
    DebugIntern.print_int(n)
}
```

```output
7
```

**a worker's error, joined inside a handler, brings its own trace**

`attempt` handles `AppErr.primary` by spawning a worker, and the worker returns
`AppErr.worker`. `main` fails with the worker's error, and the trace is the
worker's, because `AppErr.primary` was handled and never leaves `attempt`.

```metall !wasm
use std.thread
use std.errors

enum AppErr Err = primary | worker

fun primary_work() !Int {
    return AppErr.primary
}

fun worker_work() !Int {
    return AppErr.worker
}

fun attempt(@a Arena) !Int {
    try primary_work() else {
        let t = try thread.spawn(@a, fun() !Int { try worker_work() })
        return try (try t.join())
    }
}

fun main() !void {
    let @a = Arena()
    let n = try attempt(@a)
    DebugIntern.print_int(n)
}
```

```panic
failed: test.AppErr.worker
error trace:
  test.met:11:5 in test.worker_work
  test.met:16:51 in test.attempt.__fun_lit_0
  test.met:17:16 in test.attempt
  test.met:23:13 in test.main
```
