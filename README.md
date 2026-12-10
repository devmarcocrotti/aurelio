# aurelio

[![Go Reference](https://pkg.go.dev/badge/github.com/devmarcocrotti/aurelio.svg)](https://pkg.go.dev/github.com/devmarcocrotti/aurelio)

Random quotes from Marcus Aurelius' *Meditations* in English (default), Italian and Ancient Greek.

## Install

```sh
go get github.com/devmarcocrotti/aurelio
```

## Usage

```go
package main

import (
	"fmt"

	"github.com/devmarcocrotti/aurelio"
)

func main() {
	fmt.Println(aurelio.Quote(aurelio.English))      // English is the zero value of Lang, so it's the default
	fmt.Println(aurelio.Quote(aurelio.Italian))
	fmt.Println(aurelio.Quote(aurelio.AncientGreek))

	// A whole passage, with its book.chapter reference
	e := aurelio.Random()
	fmt.Printf("%s (%s)\n", e.Text(aurelio.AncientGreek), e.Ref)
	// Ἔνδον σκάπτε, ἔνδον ἡ πηγὴ τοῦ ἀγαθοῦ … (7.59)
}
```

All passages are exported in `aurelio.Quotes`.

## Sources

The Greek follows I. H. Leopold's edition (Oxford, 1908), as published by the [Perseus Digital Library](https://github.com/PerseusDL/canonical-greekLit/tree/master/data/tlg0562/tlg001). The English and Italian translations are original, made directly from the Greek.

## License

[MIT](LICENSE)
