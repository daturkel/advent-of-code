import sys
from time import perf_counter

NUM_COORDS = {
    "7": (0, 0),
    "8": (1, 0),
    "9": (2, 0),
    "4": (0, 1),
    "5": (1, 1),
    "6": (2, 1),
    "1": (0, 2),
    "2": (1, 2),
    "3": (2, 2),
    "0": (1, 3),
    "A": (2, 3),
}
DIR_COORDS = {"<": (0, 1), "v": (1, 1), ">": (2, 1), "^": (1, 0), "A": (2, 0)}


def get_num_keys(num: str) -> str:
    x, y = NUM_COORDS["A"]
    code = []
    for char in num:
        xx, yy = NUM_COORDS[char]
        dx, dy = xx - x, yy - y
        # ensure we always go right before up, and up before left to avoid the blank
        # spots on the keypad
        if dx > 0:
            code += [">"] * dx
        if dy < 0:
            code += ["^"] * abs(dy)
        elif dy > 0:
            code += ["v"] * dy
        if dx < 0:
            code += ["<"] * abs(dx)

        code += ["A"]
        x, y = xx, yy
    return "".join(code)


def get_dir_keys(num: str) -> str:
    x, y = DIR_COORDS["A"]
    code = []
    for char in num:
        xx, yy = DIR_COORDS[char]
        dx, dy = xx - x, yy - y
        # ensure we always go right before up, and up before left to avoid the blank
        # spots on the keypad
        if dx > 0:
            code += [">"] * dx
        elif dx < 0:
            code += ["<"] * abs(dx)
        if dy < 0:
            code += ["^"] * abs(dy)
        elif dy > 0:
            code += ["v"] * dy

        code += ["A"]
        x, y = xx, yy
    return "".join(code)


def solve(lines: list[str]) -> tuple[int, int]:
    complexity = 0
    for line in lines:
        keys_for_num = get_num_keys(line)
        keys_for_dirs_1 = get_dir_keys(keys_for_num)
        keys_for_dirs_2 = get_dir_keys(keys_for_dirs_1)
        this_complexity = len(keys_for_dirs_2 * int(line[:-1]))
        print(keys_for_num)
        print(keys_for_dirs_1)
        print(keys_for_dirs_2)
        print(len(keys_for_dirs_2))
        complexity += this_complexity
    return 0, 0


if __name__ == "__main__":
    input_file = sys.argv[1] if len(sys.argv) > 1 else "./test.txt"
    tic = perf_counter()
    with open(input_file, "r") as file:
        lines = file.read().splitlines()

    part_one, part_two = solve(lines)
    toc = perf_counter()
    time_us = round((toc - tic) * 1000)

    print(f"{part_one=}, {part_two=} ({time_us}ms)")
