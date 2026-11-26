# petrock

Reusable [Bubble Tea](https://github.com/charmbracelet/bubbletea) / Bubbles TUI components in Go.

## Packages

- `rotor`: A slot-machine style cyclic vertical list component (`rotor.Model`) with centered selection, customizable Lip Gloss styles, and optional foreground/background distance shading.

## Installation

```bash
go get github.com/Megatherium/petrock
```

## Usage

```go
items := []rotor.Item{
    rotor.StringItem("Alpha"),
    rotor.StringItem("Beta"),
    rotor.StringItem("Gamma"),
}
r := rotor.New(items, 5)
```

Run the interactive multi-rotor demo (supports filtering and fuzzy search):

```bash
go run ./examples/rotor-demo
```
