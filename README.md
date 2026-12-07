# gosh

gosh (go script) is a dumb [esolang](https://esolangs.org/wiki/Esoteric_programming_language)
written in [go](https://go.dev) that [transpiles](https://en.wikipedia.org/wiki/Source-to-source_compiler)
to go

## How to build
> [!NOTE]
> Go is required

```sh
go build -ldflags='-s -w' -o gosh .
```

## How to use

```
Dumb esolang written in go, transcompiled to go

Usage: ./gosh [-f <path>] <file>

  -o string
    	File to write the transcompiled go file to. Default out.go (default "out.go")
  --help -h
	Print this text
```

## Sample

```sh
./gosh sample.go
```

> [!NOTE]
> This just outputs a go file which has to be further compiled by the go compiler

This will output a valid go file at `./out.go`

## What works so far
- Variables
- Multiple oprators in one line

And thats it.. not very many features

## Looks like it just adds a few line before and after the source code?
I promise its doing the whole lexer -> parser -> codegen pipeline.
Its just that it does not have enough features to really see that
