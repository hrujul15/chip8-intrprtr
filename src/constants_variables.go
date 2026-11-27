package main

// ---- CONSTANTS AND VARIABLES ----
// no. of instructions executed per second
const INSTRUCTION_SPEED = 700

// 4 KB memory
const MEMORY_SIZE = 4096

// starting address of any program
const STARTING_ADDR = 0x200

// for beep sound
const BEEP_FREQUENCY = 440
const SAMPLE_RATE = 48000

// timers
var delayTimer = float64(0.00)
var soundTimer = float64(0.00)

// program counter to track which instruction are we on
var PC uint16
var stack []uint16

// memory array to represent ram
var memory [MEMORY_SIZE]byte

// standard chip 8 registers
var register [16]uint8
var Iregister uint16

// CHIP INTERPRETER VERSION, 
// 0 default chip8
// 1 for chip48 and super chip
// affects how certain instructions are done
// ONLY Change if your program breaks for chip8
var CHIP_VERSION uint8

// ---- ----- ----
