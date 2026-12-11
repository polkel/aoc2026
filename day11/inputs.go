package day11

type Day11 struct{}

func (t Day11) Part1Problem() string {
	return `
--- Day 11: Sprawling Warehouse ---

The Elves bring the train to a stop at a massive storage facility that seems to go on forever. Due to its proximity to the North Pole complex, a vast array of useful things have been staged here. Today, the Elves just need to grab the official North Pole hard copy of pi.

You all make your way inside and find the on-duty warehouse manager. He explains that the bad weather recently caused a nearby tree to fall and take out the power lines for the facility. Although they managed to repair the power lines, the brief power outage had given one of the Elves an opportunity to take a walk, during which she found a particularly cool rock. When she brought the rock back, another Elf got a little too excited about it, startling yet another Elf across the warehouse, who spilled his coffee on the only computer old enough to run the warehouse logistics software that tracks where items are located.

They do have a backup copy of the warehouse logistics software (your puzzle input), but no computer to run it on. Fortunately, he does remember that the official North Pole hard copy of pi is item number 2026. You should be able to feed that item number into the software to get the location of pi.

The logistics software runs on a computer that has only a single register called the accumulator, or acc for short. The software is written in a simple but unusual assembly language which only has two instructions:

    acc = acc + X takes the current value of the accumulator, adds X to it, and stores the result back into the accumulator.
    acc = X - acc takes the value X, subtracts the value of the accumulator from it, and stores the result into the accumulator.

So, if the accumulator contains 11, the instruction acc = acc + -3 would change the accumulator to 8. After that, the instruction acc = 93 - acc would change the accumulator to 85.

Optionally, any instruction can be modified by a single conditional expression which appears after the instruction. This condition can be in one of two forms:

    ... if acc < Y means the instruction is only run if the accumulator's value is less than Y.
    ... if acc > Y means the instruction is only run if the accumulator's value is greater than Y.

So, if the accumulator starts with the value 90, running the instruction acc = acc + 10 if acc < 100 would change the accumulator to 100. If the same instruction were run a second time, it would do nothing, leaving 100 in the accumulator.

For example, suppose you had the following logistics software:

acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359

To run the program, initialize the accumulator to the item number of the item you would like to locate, 2026. Then, execute each instruction from top to bottom. Afterward, the accumulator will contain the ID of the location where that item is stored.

In the above example, running the logistics software on item number 2026 produces a location ID of 3545.

What location ID does the logistics software report for item number 2026?
`
}

func (t Day11) Part1TestInput() string {
	return `
acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359	
`
}

func (t Day11) Part1TestSolution() string {
	return solvePart1(t.Part1TestInput())
}

func (t Day11) Part1Input() string {
	return `
acc = acc + 199783990
acc = acc + -81178539101558 if acc > 27914805405234
acc = acc + 5460182188686 if acc > -33493019970922
acc = -19533377818349 - acc
acc = acc + -7041309417553 if acc < -52438054963192
acc = -26574687235728 - acc if acc < -13241529733999
acc = 20069734856309 - acc if acc > 10080140661540
acc = -2944821612849 - acc
acc = acc + 335
acc = -2944821612266 - acc if acc < -1473341163933
acc = acc + -433426879600 if acc < 6298016158518
acc = acc + 632475719293 if acc > -390432473171
acc = 8736079999639 - acc if acc > 4347277662126
acc = acc + -227756111908 if acc < 2871614051125
acc = acc + 41102939772 if acc > -1656799065768
acc = 2293059965346 - acc
acc = 2293059964980 - acc if acc > 1155371028993
acc = acc + 343
acc = acc + 267881199536 if acc > 772109854279
acc = acc + 1748922484037 if acc < -336318892201
acc = 1068532700071 - acc
acc = acc + -65300484106 if acc < 132540067296
acc = 1003232217009 - acc
acc = acc + -116113446214 if acc < 1047327453399
acc = acc + -955861726505 if acc > 445167213516
acc = acc + -832
acc = -68742957101 - acc if acc < -32948593116
acc = acc + -13864904886 if acc < 38917526235
acc = 394807579591 - acc
acc = acc + -21579452870 if acc < 164589271220
acc = acc + 442
acc = 373228128506 - acc if acc > 185577517286
acc = acc + 4389488507 if acc > 153128308386
acc = acc + -887
acc = acc + -128615556654 if acc > 60788557759
acc = acc + 1775469360 if acc > 46533345584
acc = acc + -6875194981 if acc < -59321529650
acc = -11590562419 - acc
acc = acc + 1265280156 if acc > -17818505135
acc = acc + 69252426006 if acc < -5268788901
acc = 58927143954 - acc
acc = 58927143388 - acc if acc > 29344231545
acc = acc + 329
acc = 24611223916 - acc if acc > 12280161230
acc = 7472411930 - acc
acc = acc + -1394771701 if acc < 8933649652
acc = acc + 494
acc = acc + -834473483 if acc < 3971612626
acc = 5243167177 - acc if acc > 2659461134
acc = -4368690527 - acc
acc = acc + 166558684 if acc > -4205407832
acc = acc + -843
acc = acc + 534189887 if acc > -696907552
acc = acc + -844992856 if acc < -652012966
acc = acc + 5520499683 if acc < -2236962196
acc = acc + 450597989 if acc > 194935203
acc = 1458160135 - acc
acc = acc + -118706035 if acc < -1351694658
acc = 1339452823 - acc
acc = acc + -635
acc = 1339450806 - acc if acc > 683511342
acc = -1710787239 - acc if acc < -849163699
acc = -209654021 - acc
acc = acc + 66514127 if acc > 450242741
acc = -143139860 - acc
acc = acc + 301
acc = acc + 773117440 if acc < -74486291
acc = 629976978 - acc
acc = acc + -41871469 if acc < -75727723
acc = acc + 734
acc = acc + 56694076 if acc > -85825199
acc = acc + -64673367 if acc < 262939063
acc = 664126811 - acc if acc > 332063405
acc = acc + 14159317 if acc > 16530138
acc = 247951414 - acc
acc = acc + -34571137 if acc < 346223655
acc = acc + 511
acc = acc + -18369492 if acc < -87573023
acc = acc + -230651155 if acc > 80465183
acc = acc + 115754879 if acc < -35385159
acc = 45871887 - acc
acc = acc + 11576829 if acc > 81328434
acc = 55451549 - acc
acc = acc + 6828901 if acc > 56971779
acc = acc + -66351795 if acc > 31012506
acc = acc + -451
acc = acc + -933059 if acc < 28164927
acc = acc + -33671316 if acc > -2452659
acc = -38677571 - acc
acc = acc + 644603 if acc > -16453629
acc = acc + 180
acc = -38032629 - acc if acc < -19016314
acc = acc + 1684898 if acc > -16547196
acc = -18975071 - acc
acc = acc + -1136669 if acc < -6561591
acc = acc + 10063542 if acc < -10054279
acc = -10048590 - acc
acc = acc + -672803 if acc < -9438066
acc = acc + 5377799 if acc < -5376430
acc = acc + 2701035 if acc < -2666987
acc = -2642370 - acc
acc = acc + 258
acc = acc + -116446 if acc < -2683831
acc = acc + 169
acc = acc + -63061 if acc < -1406652
acc = -2778965 - acc if acc < -1389482
acc = acc + 995
acc = -1344688 - acc
acc = acc + -21102 if acc < -961224
acc = -1364845 - acc if acc < -682422
acc = acc + -785
acc = -640608 - acc
acc = acc + -29584 if acc < -306838
acc = -670376 - acc
acc = acc + 65845 if acc > -514773
acc = acc + 407985 if acc < -302277
acc = -196033 - acc
acc = acc + -32595 if acc < -255273
acc = -228985 - acc
acc = acc + 22227 if acc > -170547
acc = -207397 - acc if acc < -103698
acc = acc + 116202 if acc < 13575
acc = 143966 - acc
acc = acc + 856
acc = acc + -12519 if acc < 69521
acc = acc + -65102 if acc > 67201
acc = acc + 77 if acc > 25252
acc = 69885 - acc
acc = 70719 - acc if acc > 35359
acc = acc + -555
acc = 36207 - acc
acc = acc + -16384 if acc > 17786
acc = acc + 486
acc = 21046 - acc
acc = 21931 - acc if acc > 10965
acc = acc + -847
acc = 12234 - acc
acc = acc + 4096 if acc < 6212
acc = 16519 - acc if acc > 8259
acc = acc + -738
acc = 12241 - acc
acc = acc + -1024 if acc > 5743
acc = acc + 678
acc = 11819 - acc if acc < 5910
acc = 12917 - acc
acc = acc + 244
acc = acc + -256 if acc > 6995
acc = 13735 - acc if acc < 6868
acc = 13071 - acc
acc = acc + -486
acc = 11334 - acc
acc = acc + 302
acc = acc + 64 if acc < 5983
acc = 12868 - acc
acc = acc + -396
acc = 13074 - acc
acc = acc + -831
acc = 11571 - acc if acc < 5786
acc = 11377 - acc
acc = acc + -336
acc = 9587 - acc
acc = 8695 - acc if acc > 4347
acc = acc + 897
acc = 9688 - acc
acc = 8903 - acc if acc > 4451
acc = acc + -13
acc = 9743 - acc
acc = acc + -853
acc = acc + 4 if acc < 4456
acc = 8239 - acc
acc = acc + -186
acc = 6561 - acc
acc = acc + -214
acc = acc + -2 if acc > 2751
acc = 5361 - acc
acc = acc + 180
acc = 5092 - acc
acc = acc + 418
acc = 5439 - acc if acc < 2720
acc = 5238 - acc
acc = acc + 20
acc = 5422 - acc
acc = acc + -858
`
}

func (t Day11) Part1Solution() string {
	return solvePart1(t.Part1Input())
}

func (t Day11) Part2Problem() string {
	return `
--- Part Two ---

You and the other Elves head over to the location you identified. However, instead of finding the official North Pole hard copy of pi, you only find a book titled "Warehouse Logistics Software Operation Manual".

According to the manual, someone misremembered what the logistics software actually does. Rather than taking an item number and returning its location ID, the logistics software actually takes a location ID and returns the item number of the item stored there.

Location IDs are integers, but are otherwise unconstrained; they can even be negative! The Elves need the complete hard copy of pi and can't afford to miss any pieces, so you need to figure out every location ID which produces the item number of the hard copy, 2026.

In the above example, there are exactly 40 location IDs which produce item number 2026:

412, 415, 416, 421, 422, 423, 424, 429, 430, 433, 438, 441, 442, 447,
448, 449, 450, 455, 456, 459, 460, 463, 464, 469, 470, 471, 472, 477,
478, 481, 486, 489, 490, 495, 496, 497, 498, 503, 504, 507

How many location IDs produce item number 2026?
`
}

func (t Day11) Part2TestInput() string {
	return t.Part1TestInput()
}

func (t Day11) Part2TestSolution() string {
	return solvePart2(t.Part2TestInput())
}

func (t Day11) Part2Input() string {
	return t.Part1Input()
}

func (t Day11) Part2Solution() string {
	return solvePart2(t.Part2Input())
}
