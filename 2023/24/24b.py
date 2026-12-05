import sys
from time import perf_counter

import numpy as np


def solve(lines: list[str]) -> tuple[int, int]:
    points = []
    tmax = len(lines)
    for line in lines:
        point, velocity = line.split(" @ ")
        x, y, z = tuple(int(num) for num in point.split(", "))
        vx, vy, vz = tuple(int(num) for num in velocity.split(", "))
        this_point = [[x + vx * t, y + vy * t, z + vz * t] for t in range(1, tmax + 1)]
        points.append(this_point)

    points = np.array(points)
    print(points)

    return 0, 0


if __name__ == "__main__":
    input_file = sys.argv[1] if len(sys.argv) > 1 else "./test.txt"
    tic = perf_counter()
    with open(input_file, "r") as file:
        lines = file.read().splitlines()

    number_intersections, initial_position = solve(lines)
    toc = perf_counter()
    time_us = round((toc - tic) * 1000)

    print(f"{number_intersections=}, {initial_position=} ({time_us}ms)")
