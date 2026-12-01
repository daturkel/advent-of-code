Nothing out of the ordinary here: count id frequency and sort the results. Most approaches that solve part 1 will admit a solution for part 2 trivially, which is a little disappointing.

My solution is O(nlogn) where n is number of distinct ids. I tested out an O(n) solution (v2.go) that doesn't rely on a full sort (asked claude for a bit of guidance on this) but it doesn't spark joy and is not consistently much faster. Both versions are double digit microseconds.
