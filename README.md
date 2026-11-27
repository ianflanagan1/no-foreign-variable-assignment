# go-analyzer-no-foreign-variable-assignment

A Go analyzer that reports code giving another package's package-level variable a new value, in every package a program builds except the standard library's.

## What it reports

- **An assignment to another package's variable**, by `=`, an operator assignment, `++` or `--`, or a `range` clause that assigns. This includes assigning a field or element of its storage, as in `lib.S.F = 2` or `lib.Arr[0] = 1`.
- **Taking the address of its storage**, through which code could assign it later:
  - `&lib.V` and `&lib.S.F`;
  - slicing an array it holds, `lib.Arr[:]`;
  - selecting a method with a pointer receiver on it when it isn't a pointer, `lib.Counter.Set()`.

A variable's storage is the variable, with the fields and elements it holds as values. A field or element reached through a pointer, slice or map is another value. Writing to one, as `lib.P.F = 1` and `lib.Sl[0] = 1` do, changes that value and not the variable, so this analyzer doesn't report it.

Code can change a variable's storage only through an expression that names the variable, so reading the syntax finds every way. The exceptions are `unsafe` and `//go:linkname`, which [go-analyzer-no-escape-hatches](https://github.com/ianflanagan1/go-analyzer-no-escape-hatches) reports.

The variables the standard library holds for code to change, such as `flag.Usage`, `http.DefaultClient` and `os.Stdout`, are reported too. A program builds its own `flag.FlagSet` and `http.Client` instead. The standard library's own assignments aren't reported, since its code is the language's own implementation.

## Running

```sh
go get -tool github.com/ianflanagan1/go-analyzer-no-foreign-variable-assignment/cmd/go-analyzer-no-foreign-variable-assignment
go tool go-analyzer-no-foreign-variable-assignment -test=false all
```

- **The pattern `all`** reads every package the program builds, its dependencies among them; `./...` reads only the project's own.
- **`-test=false`** leaves out test files, which aren't part of the program.

It reads one build: the platform and build tags it runs with. Run it once for each build the program has.

It exits with status 3 when it reports anything.

## Developing

`devbox run -- task check` runs the type checks, linters and tests.
