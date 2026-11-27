# chip8-intrprtr

CHIP-8 was created back in 1977 for the COSMIC VIP computer. Intended to create simpler programs for the machine by writing code in hexadecimal instructions rather than straight machine language. 

## Key Bindings  

CHIP-8 supports hexadecimal (0 to F) keypads, so use 0 to 9 and A to F key for input

## Screenshots

* Key Mapping w.r.t. original COSMAC VIP keypad

<img src="screenshots/cosmac-vip-keypad.png" width="300">

* Space Invaders

![alt text](screenshots/space_invaders.gif)

* Tetris

![alt text](screenshots/tetris.gif)

## Usage

```text
Usage: ./chip8 -rom="path_to_rom"
```

### Optional Arguments

* `ips`: Set instructions executed per second, default 700
* `ver`: 0 for original chip-8 behavior, 1 for chip-48, default 1
* Note: Only use if some program is not working properly

## Resource

https://tobiasvl.github.io/blog/write-a-chip-8-emulator/#history