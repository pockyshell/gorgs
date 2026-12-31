<p align="center">
  <img src="logo.png" alt="gorgs logo" width="512">
</p>
<p align="center">
	A lightweight and flexible command-line argument parser for Go.
</p>


---

`gorgs` is a small, dependency-free command-line flag parser for Go. It allows applications to register typed flags, parse command-line arguments, validate required options, and read parsed values through a simple API.

### Features

- Typed flags: `bool`, `int`, and `string`
- Long options (`--name value`) and short options (`-n value`)
- Explicit default values stored in `Flag.Value`
- Required flag validation after parsing
- Built-in `--help` output
- Simple getters for reading parsed values
- Zero external dependencies

### Installation

```bash
go get github.com/pockyshell/gorgs
```

### Quick Start

```go
package main

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/pockyshell/gorgs"
)

func main() {
	p := gorgs.NewParser()

	if err := p.Register(gorgs.Flag{
		Name:        "name",
		ShortName:   "n",
		Type:        gorgs.StringFlag,
		Description: "who to greet",
		Required:    true,
	}); err != nil {
		log.Fatal(err)
	}

	if err := p.Register(gorgs.Flag{
		Name:        "count",
		ShortName:   "c",
		Type:        gorgs.IntFlag,
		Description: "how many times to greet",
		Value:       1,
	}); err != nil {
		log.Fatal(err)
	}

	if err := p.Register(gorgs.Flag{
		Name:        "verbose",
		ShortName:   "v",
		Type:        gorgs.BoolFlag,
		Description: "print extra information",
	}); err != nil {
		log.Fatal(err)
	}

	err := p.Parse(os.Args[1:])
	if errors.Is(err, gorgs.ErrHelp) {
		return
	}
	if err != nil {
		log.Fatal(err)
	}

	name, _ := p.GetString("name")
	count, _ := p.GetInt("count")
	verbose, _ := p.GetBool("verbose")

	if verbose {
		fmt.Fprintf(os.Stderr, "name=%q count=%d\n", name, count)
	}

	for i := 0; i < count; i++ {
		fmt.Printf("Hello, %s!\n", name)
	}
}
```

Run it with:

```bash
go run . --name World --count 2 --verbose
```

### Flag Types

| Type | Constant | Example | Behavior |
| --- | --- | --- | --- |
| Boolean | `gorgs.BoolFlag` | `--verbose`, `-v` | Becomes `true` when present; takes no value |
| Integer | `gorgs.IntFlag` | `--count 5`, `-c -5` | Parsed with `strconv.Atoi` |
| String | `gorgs.StringFlag` | `--name World`, `-n World` | Stored as-is |

### Registering Flags

Flags are registered with `Parser.Register`, which validates the flag definition before adding it to the parser.

| Field | Description |
| --- | --- |
| `Name` | Required long option name, used as `--Name` |
| `ShortName` | Optional short alias, used as `-ShortName` |
| `Type` | `BoolFlag`, `IntFlag`, or `StringFlag` |
| `Value` | Default or current value; `nil` is replaced with the type's zero value |
| `Description` | Text displayed in `--help` output |
| `Required` | Makes parsing fail if the flag was not provided |
| `Changed` | Set by the parser when the user passes the flag |

`Register` returns an error when:

- `Name` is empty;
- the type is unsupported;
- `Value` does not match the declared type;
- another flag already uses the same long name or short name.

### Parsing Rules

`Parser.Parse` accepts the argument slice, typically `os.Args[1:]`.

- Long flags use the form `--name value`.
- Short flags use the form `-n value`.
- Boolean flags use only `--verbose` or `-v` and do not consume the next argument.
- Values are always separated from the flag by whitespace; `--name=value` is not supported.
- Passing the same flag multiple times keeps the last value.
- `--` stops option parsing, so all remaining arguments are ignored.
- Positional arguments and a standalone `-` are ignored.
- Passing `--help` prints help to standard output and returns `gorgs.ErrHelp`.
- Unknown flags, missing values, and invalid integer values return an error.
- `Validate` is called automatically at the end of parsing.

### Reading Values

After parsing, use the typed getters on the parser. Flags can be looked up by either their long or short name.

```go
name, err := p.GetString("name")   // or p.GetString("n")
count, err := p.GetInt("count")    // or p.GetInt("c")
verbose, err := p.GetBool("verbose")
set, err := p.IsSet("verbose")     // true if the user passed the flag
```

Each getter returns an error if the flag is not registered or has a different type.

### Required Flags

Set `Required: true` on a flag to make it mandatory. `Parse` calls `Validate` automatically, which returns an error listing every missing required flag:

```go
p.Register(gorgs.Flag{
	Name:     "name",
	Type:     gorgs.StringFlag,
	Required: true,
})
```

```text
required flags not set: name
```

`Validate` can also be called directly when needed.

### Help Output

Passing `--help` prints generated help and returns `ErrHelp`:

```go
err := p.Parse(os.Args[1:])
if errors.Is(err, gorgs.ErrHelp) {
	return
}
if err != nil {
	log.Fatal(err)
}
```

Help can also be generated or written manually:

```go
text := p.Help()

if err := p.PrintHelp(os.Stdout); err != nil {
	log.Fatal(err)
}
```

Example output:

```text
Usage: [options]

Flags:
  -n, --name <string>  who to greet (required)
  -c, --count <int>    how many times to greet
  -v, --verbose        print extra information
```

### Error Handling

`Parse` returns regular errors for invalid input and the sentinel `ErrHelp` for help requests:

```go
err := p.Parse(os.Args[1:])
switch {
case errors.Is(err, gorgs.ErrHelp):
	return
case err != nil:
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
```

### Project Structure

| File | Purpose |
| --- | --- |
| `doc.go` | Package-level documentation |
| `flag.go` | Flag types, constants, and the `Flag` structure |
| `parser.go` | Parser construction, flag lookup, and argument parsing |
| `register.go` | Flag registration and definition validation |
| `validation.go` | Required flag validation |
| `getters.go` | Typed getters and `IsSet` helpers |
| `help.go` | Help formatting and `ErrHelp` |
| `*_test.go` | Unit tests for all library functions |

### Testing

Run the test suite with:

```bash
go test ./...
```

Run static checks and formatting checks with:

```bash
go vet ./...
gofmt -l .
```

### Contributing

If you find any errors, please submit an 'issue' or a 'pull request' (which includes its correction). <br>
If you would like to suggest a feature, please submit a 'pull request'.

### License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.
