# Advent of Code 2026

My solutions for [Advent of Code 2026](https://adventofcode.com/2026), written
in Go.

## Leaderboard

There is a private leaderboard for this year, and anyone is welcome to join.
To join, enter the code `5975157-d2812efe` on the [private leaderboard page](https://adventofcode.com/2026/leaderboard/private).

## Usage

Each day lives in its own folder as a separate `main` package, and the input is
read from stdin.

```bash
make new DAY=01    # create day01/ from the template and empty input files
make test DAY=01   # run with the example input
make run DAY=01    # run with the real input
```

Puzzle inputs are not included in this repository, as requested by Advent of
Code. To run a solution, put your own input in `inputs/dayXX.txt` and the
example input from the puzzle in `inputs/dayXX_test.txt`.
