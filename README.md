# Advent of Code 2026

https://adventofcode.com/2026

## Day 1

For part 1, started with a map indexed by id with a struct containing the id and count. I then had a secondary 3 item list to keep track of the top 3 items. As each ID was incremented, I rearranged the list as needed. This allowed me to achieve an O(n)

Part 2 was much more annoying, it couldn't use a similar solution as any ID can always be promoted out of the list, we would then need to do an additional O(n) operation to backfill it.

I instead opted to switch out my 3 item list from Part 1 into a doubley linked list. The idea was that I could keep an ongoing sorted linked list based on the counts. Making it doubley linked was annoying but that was the only way to have the list solve both part 1 and 2 for me.

As I counted each item, I would use the map to lookup its struct. The struct's count would then be incremented by one. After which I'd check if I could move the struct further up the linked list. With that, I ended up with an O(n) solution which solved both Part 1 and 2.

## Day 2

I could tell initially this was going to be a mod operation of some kind. Part 1 was quite simple to implement.

For Part 2, it took a hot min for me to recognise that the pattern was very simple. I started with a solution which just applied a sort to the program based on the cmd indexes. I then reconsidered as it would be much more efficient and simpler to do a full pass of the commands - counting each one. I then recreated the program based on those counts. Took my solution from O(n log n) to O(n)

## Day 3

I started this first with the converting the string to a two-dimensional array. Halfway through that implementation, I realised I could drop a whole pass over th e list by reading the string indexes directly. I established the hasTree method as a quick helper

Then I got to the meat, of the checking tree square functionality. Pretty quickly I noticed that I didn't need to check in all directions for each point, I only needed to check to the bottom right of each point i.e checking for squares where it was the top-left-most point. This reduced quite a bit of complexity in the solution. With my `hasTree` method, I made short work of it. For part 1, I was also able to add an optimisation for doing the smallest search based on the remaining cols/rows.

For part 2, I was able to reuse most of the existing functionality; just had to reimplement the grid checking. The search now needed to be much more broad, checking the rows and cols to the bottom right of the chosen point. This added more searching, but the broad idea was the same.

After finding the first point, I just needed to determine the delta x/y to calculate the bottom-left and bottom-right points of the square. Ended up passing the tests for it first go

## Day 4

Took me a couple goes to get this one right. I ended up getting caught up by a couple bugs.

1. When checking the sequences, I was updating the wildcards in place with their new constraints. After I'd updated the sequences, I needed to reset this assumption of the wildcards
2. I'd made an assumption that if the sequence differed, we could add all the chars to the current seq. In reality we just needed to add chars until we found a wildcard or char equal to start of sequence which took my answers from 8328 -> 7999 -> 7971

Part 2 was a piece of piss, just removing the newline chars and plugging into the same func
