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
