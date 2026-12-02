A nice problem. For part 1, all we need to do is handle some modulos to figure out the distance to the next move. During part 1, I build up a count of how many of each move we make. For part 2, since we need to always make the longest move, we reuse those counts we made, checking to see if the longest move is possible: if it is, decrement the count, if it's not, try the *next* longest move etc. 

Originally I had the map charToNum and the array numToChar, but I realized that by making counts an array indexed on position rather than a map (from rune to count), we no longer needed numToChar.

Runs in about 30µs.
