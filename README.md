# gochip-8

A simple CHIP-8 emulator written in Go using Ebitengine. It includes a collection of embedded ROMs and can also run local `.ch8` files.

## Run

Requires Go 1.26 or later.

```sh
go run .
```

Run an embedded ROM by name or a local ROM by path:

```sh
go run . pong
go run . path/to/rom.ch8
```

List the embedded ROMs:

```sh
go run . -list
```

## Controls

The CHIP-8 keypad is mapped to the keyboard as follows:

```text
CHIP-8    Keyboard
1 2 3 C   1 2 3 4
4 5 6 D   Q W E R
7 8 9 E   A S D F
A 0 B F   Z X C V
```

Use the arrow keys and Enter to navigate the ROM menu. Press Escape while running a ROM to return to the menu.
