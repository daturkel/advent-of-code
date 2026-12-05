import sys
from collections import defaultdict
from time import perf_counter

Point = tuple[int, int, int]

class Grid:
    def __init__(self):
        self._grid = {}
        self.z_max = {}

class Brick:
    def __init__(self, start: Point, end: Point):
        self.start = start
        self.end = end
        self.zmin = min(start[2], end[2])
        self.points = []
        for x in range(min(start[0], end[0]), max(start[0], end[0]) + 1):
            for y in range(min(start[1], end[1]), max(start[1], end[1]) + 1):
                for z in range(self.zmin, max(start[2], end[2]) + 1):
                    self.points.append((x, y, z))
    
    def drop(self):
        return Brick((self.start[0], self.start[1], self.start[2]-1),(self.end[0],self.end[1],self.end[2]-1))


def solve(lines: list[str]) -> tuple[int, int]:
    bricks_in_air = defaultdict(list)
    grid = {}
    for line in lines:
        start, end = line.split("~")
        start = tuple(int(char) for char in start.split(","))  # type: ignore
        end = tuple(int(char) for char in end.split(","))  # type: ignore
        brick = Brick(start, end)  # type: ignore
        bricks_in_air[brick.zmin].append((start, end))
    for z in sorted(bricks_in_air):
        for brick in bricks_in_air[z]:
            can_drop = True
            for point in brick.points:
                x, y, current_z = point
                if (x,y,current_z) in grid:
                    can_drop=False
                    break
                while True:
                    if all([()])
                grid[point] = brick
                
                

    return 0, 0


if __name__ == "__main__":
    input_file = sys.argv[1] if len(sys.argv) > 1 else "./test.txt"
    tic = perf_counter()
    with open(input_file, "r") as file:
        lines = file.read().splitlines()

    spots_after_64, spots_after_26501365 = solve(lines)
    toc = perf_counter()
    time_us = round((toc - tic) * 1000)

    print(f"{spots_after_64=}, {spots_after_26501365=} ({time_us}ms)")
