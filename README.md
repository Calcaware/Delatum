# Delatum
### A Turing Mudpit - Segment 1

Delatum is a minimal assembly-style virtual machine language. It takes the core idea of brainfuck - a tape, simple operations, nothing else - and makes it actually usable without losing the spirit. You can write real programs. It just requires you to think carefully about memory.

The tape is the only data storage. There is no heap, no call stack, and no symbol table at runtime. Programs are assembled to bytecode, which the virtual machine executes from a separate code array. The interpreter is intentionally small and easy to reimplement in another language.

---

## Files

| Extension | Purpose |
|-----------|---------|
| `.tw` | Assembly source - write this |
| `.twi` | Include library - included by `.tw` files |
| `.twb` | Bytecode - assembled from `.tw`, run directly |

---

## The `delatum` Tool

```bash
delatum build source.tw              # assemble to source.twb
delatum run source.tw [args...]      # assemble in memory and run immediately
delatum doc [instruction]            # show instruction reference
./program.twb                        # run bytecode directly
delatum program.twb [args...]        # run bytecode directly
./source.tw                          # assemble in memory and run
```

`.twi` files are include libraries. They are not normally entry points, but the tool will assemble and run one if asked.

A `.twb` file must start with the `TWORM` header and segment byte `01`. The tool reports an error for malformed bytecode or an unsupported segment instead of trying to assemble it as source.

Running `delatum` with no arguments, or with a word that is neither a command nor a file, prints the usage block on stderr and exits with status 1. The same applies to a missing `run` or `build` file argument, an assembly error, and a runtime error. Otherwise the status comes from `halt`, clamped to 1 when the code is outside 0-255, and is 0 when the bytecode simply ends.

---

## The Tape

A flat array of signed 64-bit integers (Go `int64` in this implementation). The tape is the tapeworm. Each cell is a segment.

**Default size:** argc/argv area plus 256 cells of working space

**Tape layout at startup:**
```
@0        = argc
@1...     = argv strings, null terminated, packed back to back
(free memory starts after the last argv string - use alloc to grow the tape)
```

`argv[0]` is the path used to start the program. The first user argument is the string after the first null terminator.

---

## Addressing

```
@5          ; value at cell 5
@[@0]       ; value at cell whose address is stored in cell 0
```

**Scratch convention:** Cells `@250`-`@255` are conventionally used as scratch registers by example programs. `@253` is commonly used as a return address for manual routines, and `@250`-`@252`, `@255` as caller/callee scratch. These are not reserved by the VM; any cells may be used freely.

---

## Instruction Format

```
opcode arg1 arg2 arg3    ; comment
```

One instruction per line. Arguments are literals, `@n`, or `@[@n]`. Literal values and addresses must fit in a signed 32-bit integer; the assembler rejects values that do not instead of wrapping them.

---

## Opcodes

### Memory
```
set 10 @0           ; @0 = 10
set 'A' @0          ; @0 = 65
set "hello" @0      ; write null terminated string to tape from @0
mov @0 @1           ; @1 = @0
alloc 256 @0        ; grow tape by 256 cells, @0 = start index
```

### Arithmetic
```
add @0 @1 @2        ; @2 = @0 + @1
sub @0 @1 @2
mul @0 @1 @2
div @0 @1 @2
mod @0 @1 @2
abs @0 @1           ; @1 = |@0|
```

### Bitwise
```
and @0 @1 @2
or  @0 @1 @2
xor @0 @1 @2
not @0 @1
shl @0 @1 @2        ; @2 = @0 << @1
ashr @0 @1 @2       ; arithmetic right shift (preserves sign)
lshr @0 @1 @2       ; logical right shift (shifts in zeros)
```

### Control Flow
```
label myloop        ; assembler only, resolved to byte offset
jmp myloop          ; unconditional jump
jmp @0              ; jump to byte offset stored in @0
jeq @0 @1 myloop    ; jump if @0 == @1
jne @0 @1 myloop    ; jump if @0 != @1
jlt @0 @1 myloop    ; jump if @0 < @1
jgt @0 @1 myloop    ; jump if @0 > @1
jle @0 @1 myloop    ; jump if @0 <= @1
jge @0 @1 myloop    ; jump if @0 >= @1
```

Jump targets are labels, literal byte offsets, or a cell or indirect operand that holds a byte offset.

### Halt
```
halt                ; exit with code 0
halt 0              ; exit with code 0
halt @0             ; exit with code in @0
halt 1              ; exit with literal code 1
```

### Special
```
len @0              ; @0 = total number of cells on the tape
```

### I/O
```
putc 1 @0           ; write low byte of @0 to fd 1 (stdout)
getc 0 @0           ; read byte from fd 0 (stdin) into @0, -1 on EOF
open 0 @100 @1        ; open file named by string at @100 with mode 0, handle in @1
open @0 @1 @2         ; open file named by @1 with mode from @0, handle in @2
close @0            ; close handle
```

**Reserved file descriptors:** `0` stdin, `1` stdout, `2` stderr

---

## Routines

There is no `call` or `ret`. Store a return address manually and jump back to it:

```
set after @0        ; @0 = byte offset to return to
jmp myroutine

label myroutine
; ... do work ...
jmp @0              ; return

label after
```

Nested calls require a manual call stack in tape cells. This is intentional.

---

## Includes

```
include "mylib.twi"
```

Assembler only. The contents of the included file are inlined at that point. Included files may include other files. Circular includes are a fatal error.

Inlined instructions run in the order they appear, so place library routines after the program entry point or jump over them.

---

## Error Conditions

All errors halt the program immediately with a message:

- Integer overflow on `add`, `sub`, and `mul`
- Division by zero
- Invalid file descriptor
- Tape address out of bounds
- Allocation failure
- Circular include (assembler)
- Operand outside the signed 32-bit range (assembler)
- Unknown opcode (corrupt bytecode)

Reaching the end of the bytecode is not an error. Execution simply stops there and the program exits with code 0. Use `halt` when you want an explicit exit code.

---

## Running as an Executable

### Linux
```bash
echo ':twb:M::TWORM::/usr/bin/delatum:' > /proc/sys/fs/binfmt_misc/register
echo ':tw:E::tw::/usr/bin/delatum:' > /proc/sys/fs/binfmt_misc/register
chmod +x program.twb && ./program.twb
```

### macOS
Register `.tw` and `.twb` with Launch Services pointing to `delatum`.

### Windows
Associate `.tw` and `.twb` with `delatum.exe` in the registry.

---

## Examples

See `hello.tw` for a minimal program that prints a greeting and exits with an explicit `halt`.

See `example.tw` for a complete program demonstrating string output, file I/O, CLI args, and manual routines. Pass a filename as the first argument to have the example read and print it.

See `example.twi` for a reusable include library with common string utilities.

---

## Development

Format, build, vet, and test the project with Go 1.26 or later:

```bash
gofmt -l .
go vet ./...
go test ./...
go build ./...
```

`gofmt -l .` lists files that need formatting and prints nothing when the tree is clean. Use `gofmt -w .` to fix them. CI runs the same check and fails when the list is not empty. See `CONTRIBUTING.md` for the same local checks.

The tests assemble and run the examples in this file and `delatum-spec.md`, check the committed `example.twb` against `example.tw`, and exercise `hello.tw` and `example.tw` directly. The assembler tests also check the include handling, the label resolution, and the signed 32-bit operand range. `example.tw` is covered both with a file argument and without arguments, so the fallback message and the skipped file section stay verified. The tests also build the command line tool and run `hello.tw` through it to check the greeting and the exit status. The built tool is used to assemble a source file, run the resulting `.twb` directly, and reject a malformed `.twb`. The CLI tests also check the usage block printed with no arguments, the missing `run` and `build` file arguments, and the unknown command path.

---

## Bytecode Format

`.twb` files begin with a 6-byte header:
```
54 57 4F 52 4D    TWORM
01                Segment number
```

Each operand is 5 bytes: 1 type byte + 4 byte signed integer.
```
00 XX XX XX XX    literal
01 XX XX XX XX    cell address @n
02 XX XX XX XX    indirect @[@n]
```

See `delatum-spec.md` for the full bytecode specification and `delatum-hexref.md` for the hex editing cheat sheet.

---

## Philosophy

Delatum is not a Turing tarpit. It is a Turing mudpit. You can write real programs. It is just a bit grimy. That is the point.
