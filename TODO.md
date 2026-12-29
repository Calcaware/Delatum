# TODO

Audit notes for the Delatum project. Items below are follow-ups found while reviewing the documentation and implementation.

## Documentation

- [x] Corrected the documented `tw` workflow to the actual `delatum build` / `delatum run` commands.
- [x] Corrected the default tape size and startup tape layout to match the implementation (argc/argv only; bytecode is not stored on the tape).
- [x] Removed `putc` out-of-range from the runtime error list because the implementation writes the low byte without validating.
- [x] Corrected `halt` examples to require an exit code; the implementation does not accept a bare `halt`.
- [x] Corrected the bytecode-spec include example from `.tw` to `.twi`.
- [x] Removed the "bytecode lives on the tape" model from the docs. The implementation keeps the bytecode in a separate code array, so the model was not restored.
- [x] Documented that reaching the end of the bytecode stops the program with exit code 0 instead of raising a runtime error.
- [x] Add tests that exercise every example in `README.md`, `delatum-spec.md`, and `doc.go`.
- [x] Mention the `@250`-`@255` scratch convention in `README.md` and `delatum-spec.md` as well, so it does not hide behind the `doc` command.
- [x] Documented that `argv[0]` is the program path and that the first user argument follows it.
- [x] Add a short CONTRIBUTING guide that collects the build, format, vet, and test commands now that CI enforces formatting.
- [x] Add a test that exercises the `doc` command output so the instruction list stays in sync with the implementation. `TestCLIDocListsAllInstructions` checks the built CLI output against the assembler opcode map and directives, and `TestCLIDocForEachInstruction` checks every instruction and directive detail view.
- [x] Add CLI tests for the no-argument usage path and unknown command handling. `TestCLIUsageWithoutArguments` checks the full usage block, `TestCLIMissingSubcommandArgument` covers `run` and `build` without a file, and `TestCLIUnknownCommand` covers a missing file and a directory.

## Implementation

- [x] Rename `Tape.ReadByte` to `Tape.ReadByteAt` to clear `go vet`.
- [x] Make operand endianness consistent with the host platform.
- [x] Decide whether `putc` should validate character range and update docs accordingly.
- [x] Decide whether a bare `halt` and implicit halt at end-of-bytecode should be supported.
- [x] Add Go tests for assembly, VM execution, file I/O, includes, and error paths.
- [x] Add a GitHub Actions workflow for build, vet, and test.
- [x] Added a formatting job to CI that runs `gofmt -l .` and fails when Go files need formatting.
- [x] Review the built-in "register" conventions (`@250`-`@255`) and ensure they are clearly documented as conventions only.
- [x] Add tests for the command line paths (`build`, `run`, and running a `.twb` file) so the argument handling is covered as well.
- [x] Inline includes at the include directive instead of appending them to the end of the file. Repeated includes of the same library are now allowed while true cycles still fail.
- [x] Make conditional jumps read a cell or indirect target as a byte offset, matching `jmp`.
- [x] Detect `mul` overflow when the minimum signed value is the second operand.
- [x] Report out-of-bounds tape writes from every instruction. Arithmetic, bitwise, `getc`, and `open` used to drop the write error and continue.
- [x] Exercise the built command line tool's `build` and direct `.twb` execution paths, not only its `run` path. `TestBuiltCLIBuildsBytecode` checks the written header and bytecode, then runs the file with an argument and a nonzero halt code.
- [x] Reject malformed `.twb` files at the CLI instead of falling through to source assembly. `TestBuiltCLIRejectsInvalidBytecode` covers the error, and `isBytecodeFile` uses `io.ReadFull`.
- [x] Reject `.twb` files with an unsupported segment byte at the CLI. The invalid bytecode test now covers a bad magic, a short header, and a wrong segment.
- [x] Make `build` use a `.twb` output name for `.twi` sources too. Building a `.twi` file used to produce a double extension, and `TestBuiltCLIBuildsTwiSource` covers the fix.

## Examples

- [x] Add a cross platform endian test using golden bytecode. `TestDocumentedBytecode` compares the documented dump with the assembler output and normalises the operand byte order.
- [x] Decided against static analysis for self-modifying bytecode. The code array is separate from the tape and no instruction can write to it.

- [x] Verify and refresh `example.tw`, `example.twi`, and `test_inc.tw` after documentation changes. The stale `example.twb` was rebuilt from `example.tw`.
- [x] Keep the committed `example.twb` in sync with `example.tw` in a test, so the bytecode artifact cannot drift again. `TestCommittedExampleBytecode` assembles the source and compares the result with the committed file.
- [x] Add Windows and macOS CI runners.
- [x] Add a minimal "hello world" example that uses `halt`. `hello.tw` prints a greeting and exits explicitly, and `TestHelloWorldExample` checks the output and exit code.
- [x] Add a test that runs `example.tw` with a filename argument and checks that the named file is read from `argv[1]`. `TestExampleReadsArgumentFile` checks the argv layout, the first argument pointer, the file contents, and the exit code while it runs the committed example.
- [x] Run `hello.tw` through the built command line tool in a test so the explicit `halt 0` exit status is covered from the CLI as well. `TestHelloWorldCLI` builds the tool, checks the greeting, and checks the exit status; `TestCLIExitCodeFromHalt` checks a nonzero status too.
- [x] Cover the `example.tw` no-argument path in a test so the "No arguments given." message and the skipped file section stay verified. `TestExampleWithoutArguments` checks the whole output and the exit code when only the program path is passed.
- [x] Reject assembly operands that do not fit in the 32-bit operand field. Numeric literals, `@` addresses, and indirect addresses now fail assembly with a line number instead of wrapping through `int32`. The tests cover both limits, the string expansion path, and the boundary values that still assemble. Label byte offsets are checked as well.
- [x] Remove the unused `checkOverflow` helper in `tape.go`. It compared against 32-bit limits even though tape cells are signed 64-bit, so it would have been misleading if it were ever wired in.
- [ ] Add tests for `install`, `uninstall`, and `self-install`. They write to `/proc/sys/fs/binfmt_misc` and `/etc/binfmt.d`, so the tests need to skip on systems where those paths are missing instead of touching the host.
