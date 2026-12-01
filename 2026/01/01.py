import sys
from collections import defaultdict
from functools import reduce
from operator import mul
from time import perf_counter


def solve(lines: list[str]) -> tuple[int, int]:
    counts = defaultdict(int)

    for line in lines:
        counts[int(line)] += 1

    sorted_counts = sorted(counts, key=lambda x: counts[x])

    return reduce(mul, sorted_counts[-3:]), reduce(mul, sorted_counts[:3])


if __name__ == "__main__":
    input_file = sys.argv[1] if len(sys.argv) > 1 else "./test.txt"
    tic = perf_counter()
    with open(input_file, "r") as file:
        lines = file.read().splitlines()

    part_one, part_two = solve(lines)
    toc = perf_counter()
    time_us = round((toc - tic) * 1000000)

    print(f"{part_one=}, {part_two=} ({time_us}µs)")
