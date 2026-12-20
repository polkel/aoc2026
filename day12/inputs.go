package day12

type Day12 struct{}

func (t Day12) Part1Problem() string {
	return `
--- Day 12: Unfathomable Workshop ---

At long last, the very long train rolls into the station outside Santa's workshop. The only thing left to do is to bring all the supplies you've collected inside. One of the workshop Elves asks if you could please just bring everything to the receiving department in the back of the workshop so that it can be sorted.

Before you can grab anything from the train, another Elf hands you a schematic of the workshop (your puzzle input). The fact that it's a schematic and not a map is already cause for concern; apparently, you can't actually run an operation of this scale in a normal workshop, and so some recent discoveries in space-warping technology have been implemented.

The schematic describes different types of rooms; each room type has a single-character name and can be deployed any number of times in either recursive mode (shown first after each room name) or mundane mode (shown second after each room name).

A room deployed in recursive mode acts like a template which is automatically filled with other rooms. The diagram consists of a square grid of characters; each character corresponds to the name of a type of room to deploy in that position.

A room deployed in mundane mode takes on the shape shown in the second diagram below the room's name. The diagram consists of a square grid of either walls (#) or empty space (.). Every room deployed in mundane mode has a single opening along each of its four outer walls; these act as doorways through which adjacent rooms can be accessed.

For example:

Room "T":

92tt9
2929t
TTt2T
ttt29
99t9t

##.##
##..#
..#..
#...#
##.##


Room "t":

t9tt9
9t2tt
t9t9t
tt22t
9tt29

##.##
##..#
..#..
#..##
##.##


Room "9":

92229
ttt9t
t2ttt
t9t29
9tt9t

##.##
###.#
..#..
#.###
##.##


Room "2":

92299
222t2
222t2
9t222
29229

##.##
#..##
..#..
##..#
##.##

In both this example and your actual input, the entire workshop consists of a single instance of room T (room names are case-sensitive) deployed in recursive mode.

If you were to immediately deploy (in mundane mode) each room requested by room T, room T's 5x5 map of room names would expand into a 25x25 map of walls and floors:

##.####.####.####.####.##
###.##..####..###..####.#
..#....#....#....#....#..
#.#####..##..###..###.###
##.####.####.####.####.##
##.####.####.####.####.##
#..#####.##..#####.###..#
..#....#....#....#....#..
##..##.#####..##.####..##
##.####.####.####.####.##
##.####.####.####.####.##
##..###..###..##..####..#
..#....#....#....#....#..
#...##...##..####..##...#
##.####.####.####.####.##
##.####.####.####.####.##
##..###..###..##..#####.#
..#....#....#....#....#..
#..###..###..####..##.###
##.####.####.####.####.##
##.####.####.####.####.##
###.####.###..####.###..#
..#....#....#....#....#..
#.####.####..###.####..##
##.####.####.####.####.##

You can enter the workshop by starting on any empty space in the leftmost column. The receiving department in the back of the workshop can be reached by ending on any empty space in the rightmost column. Because many items from the train are quite heavy, you'll need to find the path that takes the fewest steps; because many items from the train are quite bulky, you can only step up, down, left, or right.

In the above map, the fewest steps to start on the leftmost column and reach the rightmost column is 40. One way to do that is marked here with the starting position as S and each step taken as O:

##.####.####.####.####.##
###.##..####..###..####.#
..#....#....#....#....#..
#.#####..##..###..###.###
##.####.####.####.####.##
##.####.####.####.####.##
#..#####.##..#####.###..#
..#....#....#....#....#..
##..##.#####..##.####..##
##.####.####.####.####.##
##.####.####.####.####.##
##..###..###..##..####..#
SO#OOOO#OOOO#....#OOOO#OO
#OOO##OOO##OO####OO##OOO#
##.####.####O####O####.##
##.####.####O####O####.##
##..###..###OO##OO#####.#
..#....#....#OOOO#....#..
#..###..###..####..##.###
##.####.####.####.####.##
##.####.####.####.####.##
###.####.###..####.###..#
..#....#....#....#....#..
#.####.####..###.####..##
##.####.####.####.####.##

However, this alone wouldn't give the workshop enough space. Instead, you'll need to first perform recursive expansion.

To perform recursive expansion, replace each room name in your current map with an entire copy of that room deployed in recursive mode. Because you start with a recursive deployment of room T, your initial map (before any recursive expansions have been performed) consists of the first diagram immediately below Room "T": in your schematic.

So, in this example, you would start with this map:

92tt9
2929t
TTt2T
ttt29
99t9t

After a single recursive expansion, you would have this much larger map:

9222992299t9tt9t9tt992229
ttt9t222t29t2tt9t2ttttt9t
t2ttt222t2t9t9tt9t9tt2ttt
t9t299t222tt22ttt22tt9t29
9tt9t292299tt299tt299tt9t
92299922299229992229t9tt9
222t2ttt9t222t2ttt9t9t2tt
222t2t2ttt222t2t2tttt9t9t
9t222t9t299t222t9t29tt22t
292299tt9t292299tt9t9tt29
92tt992tt9t9tt99229992tt9
2929t2929t9t2tt222t22929t
TTt2TTTt2Tt9t9t222t2TTt2T
ttt29ttt29tt22t9t222ttt29
99t9t99t9t9tt292922999t9t
t9tt9t9tt9t9tt99229992229
9t2tt9t2tt9t2tt222t2ttt9t
t9t9tt9t9tt9t9t222t2t2ttt
tt22ttt22ttt22t9t222t9t29
9tt299tt299tt29292299tt9t
9222992229t9tt992229t9tt9
ttt9tttt9t9t2ttttt9t9t2tt
t2tttt2tttt9t9tt2tttt9t9t
t9t29t9t29tt22tt9t29tt22t
9tt9t9tt9t9tt299tt9t9tt29

To get the final map, after all recursive expansions have been performed, you will still need to perform the final step of deploying all rooms shown in your map in mundane mode. In the above example, performing a single recursive expansion leaves you with a 25x25 map; deploying all of those rooms in mundane mode would then leave you with a 125x125 map! Merely the top-left corner of that map is shown here:

##.####.####.####.####.####.####.####.####.####.####.####.####.####.## -->
###.##..###..###..#####.####.##..###..#####.####.###..####.###..###..#
..#....#....#....#....#....#....#....#....#....#....#....#....#....#..
#.#####..###..###..##.####.#####..###..##.####.####..###.####..###..##
##.####.####.####.####.####.####.####.####.####.####.####.####.####.##   M
##.####.####.####.####.####.####.####.####.####.####.####.####.####.##   o
##..###..###..####.###..##..###..###..####..##..#####.###..##..####..#   r
..#....#....#....#....#....#....#....#....#....#....#....#....#....#..   e
#..###..###..###.####..####..###..###..##..####..##.####..####..##..##
##.####.####.####.####.####.####.####.####.####.####.####.####.####.##   m
##.####.####.####.####.####.####.####.####.####.####.####.####.####.##   a
##..##..####..###..###..##..###..###..####..##..####..####.###..####.#   p
..#....#....#....#....#....#....#....#....#....#....#....#....#....#..
#..####..##..###..###..####..###..###..##..####..##..###.####..###.###   t
##.####.####.####.####.####.####.####.####.####.####.####.####.####.##   h
##.####.####.####.####.####.####.####.####.####.####.####.####.####.##   i
##..####.###..##..#####.####.###..##..###..###..####..###..##..###..##   s
..#....#....#....#....#....#....#....#....#....#....#....#....#....#..
#..###.####..####..##.####.####..####..###..###..##..###..####..###..#   w
##.####.####.####.####.####.####.####.####.####.####.####.####.####.##   a
##.####.####.####.####.####.####.####.####.####.####.####.####.####.##   y
###.###..###..####.###..##..#####.##..###..#####.####.###..###..##..##   !
..#....#....#....#....#....#....#....#....#....#....#....#....#....#..
#.####..###..###.####..####..##.#####..###..##.####.####..###..####..#
##.####.####.####.####.####.####.####.####.####.####.####.####.####.##
##.####.####.####.####.####.####.####.####.####.####.####.####.####.## -->
                                                                      
|                                                                    |
V                         More map this way!                         V

Of course, this is still not enough space. Instead, you will need to start with a recursive deployment of room T, perform a total of eight recursive expansions, and then deploy every room in mundane mode.

In this example, after no recursive expansions you would be left with a 25x25 map, after one recursive expansion you would be left with a 125x125 map, but after all eight recursive expansions you would be left with a 9765625x9765625 map!

Merely the top-left corner of that massive map is shown here:

##.####.####.####.####.####.####.####.####.####.####.####.####.####.## -->
###.##..###..###..#####.####.##..###..#####.####.####.##..###..#####.#
..#....#....#....#....#....#....#....#....#....#....#....#....#....#..
#.#####..###..###..##.####.#####..###..##.####.####.#####..###..##.###
##.####.####.####.####.####.####.####.####.####.####.####.####.####.##   M
##.####.####.####.####.####.####.####.####.####.####.####.####.####.##   o
##..###..###..####.###..##..###..###..####..##..###..###..###..####..#   r
..#....#....#....#....#....#....#....#....#....#....#....#....#....#..   e
#..###..###..###.####..####..###..###..##..####..###..###..###..##..##
##.####.####.####.####.####.####.####.####.####.####.####.####.####.##   m
##.####.####.####.####.####.####.####.####.####.####.####.####.####.##   a
##..##..####..###..###..##..###..###..####..##..###..###..###..####..#   p
..#....#....#....#....#....#....#....#....#....#....#....#....#....#..
#..####..##..###..###..####..###..###..##..####..###..###..###..##..##   t
##.####.####.####.####.####.####.####.####.####.####.####.####.####.##   h
##.####.####.####.####.####.####.####.####.####.####.####.####.####.##   i
##..####.###..##..#####.####.###..##..###..###..#####.###..##..###..##   s
..#....#....#....#....#....#....#....#....#....#....#....#....#....#..
#..###.####..####..##.####.####..####..###..###..##.####..####..###..#   w
##.####.####.####.####.####.####.####.####.####.####.####.####.####.##   a
##.####.####.####.####.####.####.####.####.####.####.####.####.####.##   y
###.###..###..####.###..##..#####.##..###..#####.##..#####.##..###..##   !
..#....#....#....#....#....#....#....#....#....#....#....#....#....#..
#.####..###..###.####..####..##.#####..###..##.#####..##.#####..###..#
##.####.####.####.####.####.####.####.####.####.####.####.####.####.##
##.####.####.####.####.####.####.####.####.####.####.####.####.####.## -->
                                                                      
|                                                                    |
V                         More map this way!                         V

Once you have your fully-expanded map, you need to find the fewest steps required to get from any position in the leftmost column (the front door) to any position in the rightmost column (the receiving department). In the above example, this would take 19472200 steps.

Start with a recursive deployment of room T, perform a total of eight recursive expansions, and then deploy every room on your resulting map in mundane mode. Then, what is the fewest steps required to get from any empty space in the leftmost column to any empty space in the rightmost column?
`
}

func (t Day12) Part1TestInput() string {
	return `
Room "T":

92tt9
2929t
TTt2T
ttt29
99t9t

##.##
##..#
..#..
#...#
##.##


Room "t":

t9tt9
9t2tt
t9t9t
tt22t
9tt29

##.##
##..#
..#..
#..##
##.##


Room "9":

92229
ttt9t
t2ttt
t9t29
9tt9t

##.##
###.#
..#..
#.###
##.##


Room "2":

92299
222t2
222t2
9t222
29229

##.##
#..##
..#..
##..#
##.##	
`
}

func (t Day12) Part1TestSolution() string {
	return solvePart1(t.Part1TestInput())
}

func (t Day12) Part1Input() string {
	return `
Room "H":

bPbJDTjGb2CPTjbhMJb
fRJCbCbRJPtRbJhsRhs
2QJVD9WVqhfFHBPvNGv
hVdgDmbJhJn9hNtbh2p
bTHhbmhNmHbBrCfBfJQ
bjDdjsJdHrqfRnHNkKR
brTQMSKBbnKBRbrhJNs
csMvJhVQBhBNmHchbJf
bhbJjDTSsBRrWjqbFWt
phpbphbhVtRwTjTHRr9
BhVjWVkDTk9kdjdJbfR
NDTpJDHPDsBfnhNdChJ
JMjWTgGWbRBFDJhQnTp
2qhbTvfPdqBcGDhwTJf
hdkgKMsB2bBRcTpnDKR
MQbJ2sBbJhHhwKwjCfJ
BhJjDqbhsJrhbJFbh2b
hrdDGTjdW9WDjKcGgDb
JHJbvJDqh9DjJbhJ2jh

#########.#########
#.#.#.#...........#
#.#.#.#########.###
#.#...#.....#...#.#
#.#.#######.###.#.#
#...#.#.#.......#.#
###.#.#.###.#####.#
#.....#...#.......#
#.###.###.#.#.#####
..#.........#...#..
#######.#.#####.#.#
#.......#.....#.#.#
###.#.#.#.#.#.###.#
#.#.#.#.#.#.#.#...#
#.#######.#.#####.#
#.......#.#.....#.#
#####.#####.#######
#.........#.......#
#########.#########


Room "M":

MjTjTjgdGSgbMjDjThJ
bJbTGjqhcCFGQPhrTdq
rHJbJbDTtJBbwkTSbJh
fJRfJhJhqbNbJ2hPdTH
fwvRfRBbPHrgTjDqhMb
wtMQfnVtcTqbMbPjDWh
fhBnSChFHMTjqMSgGgp
wJhbjWQfbmhrhwKbJbJ
FjJbJTsFhwD9gq2JPjp
9TjqbK2kDkbR2TjTVJ2
NbJCbQrmbwKFdjDbrgK
PDdWdVQ2hRJfcDjTHfJ
fbtMsrmdK2bfbPbPhch
2KRJfbfJwDKFGkdShFh
PsRPSCwphbBfJfcDKch
RfJNKBRnjtBwbJwphJh
BNGJhBFgJBRwhJRcGgq
cbwGJRBhbqRnjqfhfJb
bhqhbH2DhMSTJhWbnTH

#########.#########
#.........#.#...#.#
#######.###.#.###.#
#.#.#...#...#...#.#
#.#.#####.###.###.#
#.#...#...#.......#
#.###.###.#.#######
#.#...#.....#.....#
#.#.#.###.#.#.#.#.#
....#.#.#.#...#.#..
###.###.#.#########
#...#.............#
#######.#.#.###.#.#
#.......#.#...#.#.#
###.#.#.#######.###
#...#.#.......#.#.#
#.#####.#########.#
#.#...............#
#########.#########


Room "Q":

bhJKhDpbhBhbPJbghbJ
NWjtbTVWsNsBwhJfrVv
JhpfJrbJRbfcqhfBwhb
2pNSs2pNWsfchRfRBhR
bNDjshRbDVQfMWmkqfB
nTgjVsBJprmSmbJwjvB
bjHJjVQJWvfhNJbJbJt
bDjKhjQhbjmSJPqPqhQ
PDKRbp2tbJwhbFjtJds
qJRNjtJV9SmDWVb2bhF
hQRhbWgGqr9gdGDdJbR
hV9kTDshPsJRbRJmDvR
MdqbJbmCfnpchFC2GKB
BwjhwGsRcbJhMHJbBfB
fhrDsBbfbrGgVjgQbfB
bPsbQwKwKbfcGCRFJbB
bHFJBfRBfPthbfRwbJh
PGQrsBbBRbwprsBcDWb
hbhJhJhvbPqhJbhnTDh

#########.#########
#.....#.....#.#.#.#
###.#######.#.#.#.#
#.......#.#.#.#...#
#####.###.#.#.#.#.#
#.....#.........#.#
#.###.#######.#.###
#.#.....#.#...#...#
###.###.#.#.###.###
....#.#.....#.#.#..
#####.#.#.#.#.#.#.#
#...#...#.#...#.#.#
###.#.#.#.###.#.#.#
#.....#.#...#.#.#.#
#.#.#.#####.#####.#
#.#.#.....#.....#.#
#.#.###.###########
#.#...#...........#
#########.#########


Room "p":

hJbhDTjdgmDGTjGTDTJ
nWshTgGvhFK2jb2bJbJ
hCfMTtfJbhnjbPbhRFv
JSsbJvJRBhrgDVJ2kqb
JhWdJbhsfcqhJrbhQhQ
ndTVDQhW9VTGqnpbtJB
bvJDdmTDVKhbhbFdVkH
rDjdHbJbJS9DqfJwbhJ
wKhShbSsbCwjTHPWJhB
thbCbJbRMkWjTjSbJBc
hJbtNtNQbwhMhJbhfnv
hSpFgSTmgWgVGSV9vrh
bhSHJPGsBhsJNTKNTSb
NjDjDtfBFJckdbcjgGC
bJDGgsfBRhQhcJRJtbh
cjgQfRJBfrHMmhcC2TC
RhvBRfJQhcCJFhJcGhJ
BhgsBRh9bhfJkGhJngC
bhqhJnJbJdqhvNDbJqJ

#########.#########
#.#.#.....#...#.#.#
#.#.#.###.#.###.#.#
#.....#...#.#.#.#.#
###########.#.#.#.#
#.#.......#.#...#.#
#.###.###.#.#.###.#
#.....#.....#.#.#.#
#.#######.###.#.#.#
..#.............#..
#####.###.#########
#.....#...........#
#.#.###.###.#####.#
#.#.#...#.......#.#
#.###.###.#.#.#.#.#
#.#...#...#.#.#.#.#
#.#.#######.#.###.#
#.#.#.......#.#...#
#########.#########


Room "S":

bJbjgbhGh2TCJbrjhbJ
NSpbfrTvJjpNQBfhGHf
JbNsRBhJhJcTQwHJfJf
2VC2SQBRwqbhRfhkSHB
bhsbjQBFHJhNsBbFGDq
NDVTKNVtbmHJBcHfnhb
MjdjVjDVpfhRfcGWbJf
BhHbhjDKBRwHwH2TdmQ
hJp2TjTtnmSGkdGJfhJ
KbSpJTgVDQbhbhNhbPD
nTjWTjvrgWVTDpPdhFC
bTjTDTDvFGghJmHNTvB
bTjGdgdTQJbMb2GdGCJ
rdTqbfbhsbPWTJhbRNJ
bhbDTmJb9VSTjgGb2KJ
bjTjTHPDvbPJhJcgbFq
MGdgjTqbjk9jkJRJb2C
BJhbJjKhMsNhbhbMmpJ
bJTDjTSWqFTDTSjvbNJ

#########.#########
#.#.#.#...........#
#.#.#.###########.#
#.....#.....#.#.#.#
#####.#####.#.#.#.#
#.#...#...#.#.#...#
#.###.###.#.#.#.#.#
#...#.#...#.#...#.#
#.###.###.#.#.#####
..#.#.#.#.#.#.#.#..
#.#.#.#.#.#.#.#.#.#
#.#...#...........#
#.###.#.#.#.###.###
#.#.....#.#...#...#
#.#####.#.###.#.#.#
#...#.#.#...#.#.#.#
###.#.#.#########.#
#.......#.......#.#
#########.#########


Room "F":

rjhMjbhGjVTjJPhMTbh
fPJfhbJfMhJbdvMWhJB
FqhwHBRcVh2CRPVJMWv
fJnthFqnphDsBRMJFjh
fBhfRBJhBhpRBFHJFTJ
BwHwq2QRFbntwqrVWDJ
fRMVhJt2sJdHcbBrTbJ
Nk9phb2pnD9hwGHFJbR
JQbJf2pBbJ9DsJMHrWv
T9bhVjmtcdkhNT9DVbM
hkGhbTqFsRwGjCcGDhR
JRBhTjTvfRBwhbB2TDt
BRJhTDgjthB2jbwdCMs
wkhbTg9KwhcGdpbBfJB
RbMgdqBRBMvfRnJbJMQ
fbtBcCRJfNhBwgDTpfh
FJBfJbBbkTpBbwgCbNh
RMsJrGkCbJschfBNTgb
hbNbJhJbJdqnJhnTbnJ

#########.#########
#.....#.......#.#.#
#####.#.#.#.#.#.#.#
#.#.#.#.#.#.#.#...#
#.#.#.#######.###.#
#...#...#.....#.#.#
###.#.#####.###.#.#
#.#.#...#.........#
#.#.###.#.#########
....#..............
#.#.#.###.#.#######
#.#.#.#...#.......#
#.#.#.###.###.#.#.#
#.#.#...#...#.#.#.#
#.#.#.#.#######.#.#
#.#.#.#...#.....#.#
#.#.#.#####.#.#.###
#.#.#...#...#.#...#
#########.#########


Room "d":

JrJhrjCPGWdjDjGjTjJ
wSKnHJFswhnghbvJrDJ
hJSjgkvbJhJQbGbfBPh
hdTjQhJChmh2hfhkSHb
hHhTqJDtJfbhMqbwChf
hTKJpbCB2SkVvPSHNWH
PDVTkjStJbwbhFhbrTb
frdTqPKBRnmjqcjSWjC
Bfhbhqn9vrVjbfrTbhq
qhJRbJbVKwjbJRFbhbM
JTWVSQJG9mDdSWSDWVq
JTDCbSDtBFCcGDjTDJh
bhDtbdgsfhbBwDjDTdq
NDTmdvBRnjpRnJrDbcK
JbhvfhvFJbtwGgVjpfR
2SphcpPqPDsBhcgCRhB
bGk9thNhcbhRbQBbNCB
PQBbNpbgSDbcpbcjhJf
Jh2JhqbWDpJvnhNTjJb

#########.#########
#.....#...........#
#.#################
#...#...#.#.#...#.#
#.#####.#.#.#.###.#
#.....#.#.......#.#
#####.#.#.###.###.#
#...........#.....#
#######.#.#####.#.#
..#.....#.....#.#..
#.###.###.#.#######
#.....#...#.......#
###.#.###.#.#######
#...#...#.#.......#
#.#.#.#####.#######
#.#.#...#.........#
#.#.#.#.###.#.#.###
#.#.#.#.#...#.#...#
#########.#########


Room "t":

JrdDjDpbhNKJPbhGjbh
nqJhbJfRfJFqwhPVDjs
hjpBNQnVtNtbfJwTjJb
bjVWKRbCRJkHwHcpPjb
bpJCBRbRNDQbfbBhBJb
hSC2VWVsbhsBcqFJcVQ
bhtJbJbRBbtFSJwjWhb
RJ2QRwSWVpRcJbRPDjb
cSTVQJhTjmVWTkWsJbJ
qbDTQrKbJwTjJNpnHNm
PTDTmvn9mVGdTb2dKhQ
RhjpbMgvBMtFgTpBhbh
hbJshqBMthRJ2hRwTvJ
JVG9gdvJcpcpMCBcGJf
rDHJRJMjsbRcQhfRfbt
BMjTvrSpBJQhNCBfFdQ
fBrgjkChBM9hbqRfRfh
BRh2CfNhbJcTDJhfbFC
bnbJH2TDjpnTDjJbJqJ

#########.#########
#.#.#.............#
#.#.#########.###.#
#.#.#.#.#.......#.#
#.#.#.#.###.#######
#.......#.......#.#
###.###.#.#.#####.#
#...#.....#...#...#
#.###.###.#######.#
..#...#.........#..
###.###.#.###.#.#.#
#...#...#.#...#.#.#
###.#####.#.###.###
#...#.....#...#.#.#
#.#.#.###.#.#.#.#.#
#.#.#.#...#.#.#...#
#.#.#.#.###.#.#####
#.#.#.#.#...#.....#
#########.#########


Room "J":

PgGTDGjTG9TdKhPhbPK
JBfMDsMgtFbRcWVTWQh
hqBRMtJfRcKhcdgGJbh
hJbBfhrQBJFbBJbFCPq
2SCJwhJhbPQMkdCfNvh
bjQJmhJdGvBRfhRcGjq
JCBhJhgqBPQfwhbJhbJ
h2QwjbNJhbBhnhrhbcv
BrVSCMjbrjHrbJwCwmK
m9dbhcjJbJhRrWvbfJN
fBcDjqJDCBcWVDhbnDJ
RfcGThbhWSVGjbMkTdb
fBbhbMqJpJbchMvhb2h
RcphWtJbBf2sbwDTSjb
JfJbMStfRfbmVvMTjJh
JhbkvhsRBRPvMJRJPbf
nDjqbTtNSVmj9dWVvrq
hjpPdDWDKrWhbnTDTHh
bjVHhbTjSmTDTjTjTjq

#########.#########
#.........#...#...#
#.#.#.#.###.###.###
#.#.#.#...#.#.....#
###.###.#.#.#####.#
#...#...#...#...#.#
###.###########.#.#
#.#.#.#...#...#...#
#.###.###.###.###.#
..#.....#.#.....#..
#.#.#####.#####.###
#...#...#.......#.#
#.###.#.#####.###.#
#.....#.#.#...#...#
#.#######.###.#.###
#...#.#...........#
###.#.#####.#######
#...#.............#
#########.#########


Room "B":

JjDjpbdThBMDTjDjTjK
PGKJnTVTjswjhbgjChJ
Jh2thJMbhcSKJbcpbRJ
hjTWsnsrWVhbBfBnhBR
bJbJshBcTjbJBfFTjkt
cSQhQ2kHMJbwHw9hJbh
hMSK2KNDshfcjHfbRMb
hvJVDSTj9WS9Ghnv2sJ
JdGgTjdjSgKJnDbhjmq
pBRhbD9CPvcJPhbMGmG
RhbhTgsbwJ2gVGHJbRB
cJbgjthrkhr9bcTCbtf
cCrQbFhbFhfFCJMWpBR
fBbJckJrtJQRnpRrHBf
RBPDQnhfFCbcJhBhPtJ
RfJPthDshwCFjp2hBFK
fRhthbgSJhRNp2JrQBh
hJPvrTkdGJnpRJbJhnK
hDHJVhJb2dhbNVShbjq

#########.#########
#...#.#.#...#.#...#
#.###.#.#.###.#.###
#.#.#.......#.#.#.#
#.#.###.###.#.#.#.#
#.....#.#.#.#...#.#
#.#.#.###.#.#.###.#
#.#.#.#.#.#.#.#...#
#.#.###.#.#.#.#.###
..#...#.......#....
#########.#.#.###.#
#.#.#.....#.#...#.#
#.#.###.###.#.###.#
#.......#...#.#...#
###.#.#.#.#####.#.#
#...#.#.#...#.#.#.#
#####.#######.###.#
#.........#.......#
#########.#########


Room "G":

JTCbCJhJb2dDjDbJhbJ
rJ2Dt2StBJkgTGjVHwv
npJbQhJtBhvNhNDjTmb
JmshntJNtPDjDThbhJb
JqfnTQNKnmbhbhP9SDH
PJnTDthtbQbFvwHNjhb
2jKJbWKRbwVWjVGdhPH
MDQfbCNtfNGgDKh2jWJ
BPV9jkK2mGvnpwgGgDC
HhJHPtwgtFjKhbJR2J2
bdTGsfbRfwhcDbhqMbh
bvJsRfJqhFbwgDjDkjv
hCbfBFjgpRMqFDdJNjJ
MmkQBwpRhJwJFK2DTDh
RJhRBRB2TChrs2GdjCb
bhTshbFgKhrswKbwCFt
MGdVKMqBJhtJRbhthbB
RhFKJNKNbhthsPT9Dhf
hbqnTbnTJPqJHJbWjhJ

#########.#########
#.#.......#.#...#.#
#.#########.#.###.#
#.#.........#.#...#
#.#####.#####.#.###
#.#.#...#...#.....#
#.#.###.#.###.###.#
#...........#...#.#
#.#######.###.###.#
..#.............#..
#########.###.#####
#...........#.....#
#.#.#.###.#.#######
#.#.#.#...#.....#.#
#.#.#.#.###.###.#.#
#.#.#.#.#...#.....#
###.###.#.###.#.#.#
#.....#.#.#...#.#.#
#########.#########


Room "N":

hJhDTjGbrWTJbhJbgJb
BnCJTKwbfhJbRBRMHbf
RJfbhtfJRBfcHwH2gSq
BNtRhQfRfRcHPvhKRrh
BJQBhnVsRfBhBrjvcqb
BJSWtrjWt2mVqwJrSTs
FbJGSQhpFhcjJwDHMbh
wCJvbvbtFJFTJchMkjp
hfJDGdgmkgqhM9GH2hJ
CFJrqbJBRwGvRJFdDhP
FmCBbjgqJfBMVbR2jgH
fJBJPgvbgHFVKhwgKNh
hrQPsJhTmbcJwvRBwjb
MQhBfMjDmpNCcpfBcgp
BhbsJhbGqbhqhbRhfRf
BbgvbDCbhPTbPJchJfB
RJHPDjSKFHPDtJSgCbf
nKhbJjKcqhwJngKhJrQ
hq2jDTSWD9VjJbNhbqJ

#########.#########
#...#.....#.#.....#
#.###.#####.###.###
#.#.#.#.#.......#.#
#.#.#.#.#######.#.#
#.#...#.#...#.#...#
#.###.#.###.#.#.###
#...#.#...#.......#
#.###.#.###.#######
..#.#...#.#.#......
#.#.###.#.#.#.#####
#.#...............#
#######.#.#####.###
#.......#.....#...#
#######.#.#.#######
#.#...#.#.#.......#
#.###.#.###########
#.......#.........#
#########.#########


Room "s":

JCPhPbJChWGJhJhdDhJ
hQ2CRhbQbCfbsRhBMhR
hsJBfBhFJN9JFH2kqbB
hVtfRfRfbgVCBPJwbBR
JjVQf29SJbJnWthwhFv
Jbd9QJkJhJBhbBcShcb
NKfbnjsJBRcHfwWTDWC
b2HJhJfRf29TqwjJhpJ
2jTkSkVSsbmTbFDJhch
CJhvJHhbBJmJrSTbRnd
wsJgCbkm9dVdmdTbNjt
hwjQBhqfhJrsBFbJgGt
MtPHcdgVCPHBfcDhJBJ
fBbPqbhMtfhRbnKMGSK
fJhmJhdsf2snDpfRNKR
JbdvJgsJcJFghBRnKRf
JgQMgqfM9KRcKfFpfbf
JtRJBbshbJbfbRhJhJf
bHhJvJqhjdTVhnjJhVv

#########.#########
#.#.#...#.........#
#.#.###.#####.###.#
#...#.#.#.....#.#.#
#.###.#.###.###.###
#.#...............#
#.#####.#.#########
#.......#.#...#...#
###.#####.#.###.###
....#.........#....
#.#######.#########
#.#...............#
#######.#.#.#.#####
#.......#.#.#.....#
#####.#.###.###.###
#.....#...#.#.....#
#.#####.###.#.#.#.#
#.#.......#.#.#.#.#
#########.#########


Room "v":

bhJhKJbJbNGdDdThrDh
fBNC29qfRMQbhtbMWhJ
R2KfJfhnthJbDkSWjTv
BJSVSkvJBhDKhtMgJhJ
fbJpJBhfFbhshBRJhfR
fBJNtBRfBbPvwWHhfRB
RnVjWs2QfBRhfbhfBwv
cjTjDVDtwtnQwVSq2SK
bhjKrTG9sJMSVJrjbJf
jTDQbhHJcDsMjDmhJSV
hJhnDTgdQMkSjbFGgdJ
2SWpbTtRBhwgDKRfRnp
JGTSgTvhbJQwJhJbNKh
hQJjvJhgTGsFjDbPdkh
rsPdT9dsPvJfrjJBfNK
hbfbJfRbJbpN9ghJ2Kf
MhfJSsbJTDmhbhMjJhJ
FGqJgvbjGKBMbJRrjTb
bJhTqJDTHFVSDSWSDjh

#########.#########
#...#.#.......#...#
###.#.#######.#.###
#.......#...#...#.#
###.###.###.#.###.#
#...#.#...#.#.#...#
#.#.#.#.#.#.#.#.###
#.#.#...#...#.#...#
#.#.#.#####.#.#.###
..#.#.#.........#..
#########.#.#####.#
#.....#...#.#.....#
#####.###.#.###.#.#
#.#...#...#.#...#.#
#.###.#.#.###.#####
#.#...#.#.#.......#
#.#.#.#######.###.#
#...#.......#...#.#
#########.#########


Room "P":

JPbJhTjdDQJbrTJbhbJ
wvhfbhjSpNWqfJPWSWs
RbcvnGjTVbrhfwVTDbJ
cqwTbJbKJhWpcSDTDjJ
BPSbhbJSsJhBcDjbrTJ
FShJBfhgsfRBfMhMqMb
BPKRcmJbNtfcvcjVTkp
cHJNv2phJkqwpwTDJbf
fJbhjTSWCwgQFmGdDCf
Qw9phbKJmvBRhBh2bJN
BfJnmK2TmJhJhWTDjGb
BbJhvndgmjgdgCMDb2h
RhNChDQfNbfhfcVGDTJ
RNGWgdqFCJQhtcKcTjJ
BhQrQhrsJbshvbJcGgK
cKhJFpBcTJwDjpMsbJf
BfJGtRfnKbWGJRhcGJB
JwJBfJNChJgWbcJBnJh
JqJv2TJNhMWjh2bNTDb

#########.#########
#.#.............#.#
#.###.###.###.#.#.#
#.......#...#.#...#
###################
#.#.......#.......#
#.#####.###.###.###
#...#...#.#.#.#...#
#.#####.#.#.#.###.#
..#.............#..
###.###.#.#.#.#####
#...#...#.#.#.....#
#####.#.#.###.#.#.#
#.....#.#...#.#.#.#
#.#####.#.#.#.#####
#.#.....#.#.#.....#
###.#.#.###.###.###
#...#.#...#...#...#
#########.#########


Room "V":

MDhJhDpbPqbrpbTgbrh
RhjtJTsFVhRhRJCFJFh
fJTtbJQcbhRhshfRhRb
NCbBfJsfJfwbfnkVHwH
hVQnthStFHRh9bcDhwJ
JDsbsJjVsJBPHbcDGkb
bjVTSTjKfBRBbBfbBNb
hjTjTDTtNWkWVSmtnjK
hMjDTjCBJGWjGJfcjhb
QhbJbTksJwjpchJNhJg
NjsBhjvw9tJtFTDJbJR
hDV9jdTqfcCRwGTjVSv
hMdth9ChQfbRh2GgTgp
nvbJhsRJq2J2JrtNCRf
bDjDTqbhbJhrhJnCfBJ
MjGDphpfBfFvPhJHfNp
hbvJNdVsfFHMVTJPkKJ
JdTWDQJmqRbcTjhbJNC
hqhDTvhSDkVWTDTDJhv

#########.#########
#.#...#.#.......#.#
#.###.#.#######.#.#
#.#.#.#.#.#.#...#.#
#.#.#.#.#.#.#.###.#
#.........#.#.....#
#.#.#####.#.#.###.#
#.#.#...........#.#
#.#.#####.#########
..#.#.#.....#.#.#..
#####.#.###.#.#.#.#
#.......#.....#.#.#
###########.#.#.#.#
#...#.......#.....#
#.#.#######.#.#####
#.#.....#.#.#.....#
#.#.###.#.###.###.#
#.#.#.....#.....#.#
#########.#########


Room "k":

hJKhJjKbhNChJhbdDdb
RbRBhJRfcb2QRBhwbJh
fRBfBfBRfJbtfRFvMgQ
R2WVStNsfwjHfFmgHbh
NDKJDsJQcVjdkHhnDjb
rTkTGkJNmhbvwjgTDTh
fhJbqNphFbMhbJkjDGb
fNGgDGmQFT9bPhnTh2h
cJBJPvbw9hJrVTDjTDJ
vbqJhJDtwgGWGCbrhbM
hTjWTdgtfBNKRNHcGSq
JjTgGsRBfnpbcGTtNgC
bDjsJRfBcJfbfcJFhbh
JTCFhbRBwKJFtnKwbMh
Jhm9JbfBhJhvwKRcGmJ
RrqwGQfcKJjgshJbJFp
FqrqfRbfRhDQFDjgbJh
Jb9KBwCJcpJQcdhndGC
hjHbJbhJvBhvhnDJhJb

#########.#########
#.....#...#.#.#.#.#
#####.#.###.#.#.#.#
#.#.....#.........#
#.###.#####.#####.#
#...#...........#.#
###.#####.#######.#
#...............#.#
#.#.#.#.#.#.#####.#
..#.#.#.#.#.....#..
###.###.#.#########
#...#...#.........#
#.###.#####.#######
#.#...#...........#
###.#.###.#.#.###.#
#...#...#.#.#.#...#
#######.###.#.###.#
#.......#...#.#...#
#########.#########


Room "b":

JjCJpbhJCcjdGDdDTjb
bjQMSVkdVkhbcpcDjDJ
bhRJhGHRhFghJfBJhbh
Bn9bJhbsnswgKBbfRBR
BPSgkpJqrsBJfRJVsFv
fchJbhJdqf2hJwbhBRJ
2tbhJMCRJ2KMjqbVtRB
hRFqwshwtJqJbjTjs2s
cVWDqnpBwKPdgdjDkCf
kGTjThBJhfRfhJPdq29
RwKhPbNpJHRBhjqRhgt
hbwm9ChnhJhbhJKbPsB
MDtBbfBhJtbJ2TmTvBR
RMsBMmSvhRfnDdtbgsB
RhbhJhJhnscghBbrqRB
NJhJbKBfhcqFCJrvbhR
MjQnp2VsBnKh2bJbmTs
whwDSGdS9jkThJDgQJQ
NhbhjHNhbPVTDbhqbhv

#########.#########
#...#.........#.#.#
###.#.#.#######.#.#
#.#.#.#...#.#...#.#
#.#.###.###.###.#.#
#...#.#.#.........#
#.###.###########.#
#.#.#.#.......#...#
#.#.#.#######.#.###
..#...#............
#.#.#####.#####.#.#
#.......#.#.#.#.#.#
#.#####.###.#.#####
#.....#.#...#.#.#.#
#.#.###.###.#.#.#.#
#.#...#.#.........#
#.#####.###.#######
#.....#.#.........#
#########.#########


Room "D":

hMTjDpJhbRMjDTjDhbh
2vbDTtnSWVHPjTDjpfB
bhjDTtMGhbd9Jbhb2Wq
nCJTDVq2GpBbPHfFhrh
PHhbCbdphRFdWTHRMqJ
fb2p2phfhmHNTjDkmjQ
cVj9DQJSgtMjDJhtwKB
JbTvbQbDHBRPTDKRhbJ
hbMDCwTpJm9mTbhNDdp
sRbJSsPWgtfFdTjGKBF
cSTjDshrvBfBcKJhfbR
wCbDdsPHrvBJh2ShnCh
BRrgQbcpJMmDhJbrbJh
hfJBRhQbhbNJPmWVJbR
rHhvFbfhBbKbBJbMTvR
JbjdmKJBfJswHJRwhJf
bKbQhbJSWDQFJRBwDqf
MkgHhbDdTD9qMHFWgjq
hbhbWjDHhGSTWjSb2jJ

#########.#########
#.........#.#.#.#.#
###.#####.#.#.#.#.#
#.#.#...#.#.#.....#
#.#####.###.#.#####
#...#...#.........#
#.#.###.#.#########
#.#.......#.#.....#
###.#####.#.#.###.#
....#.#...#.#.#....
#####.###.#.#.#####
#.............#.#.#
###.#####.#.###.#.#
#...#.....#...#.#.#
###.#.#####.#.#.#.#
#...#.#...#.#.....#
###.#####.#.#.#.###
#...#.....#.#.#...#
#########.#########


Room "h":

rJbDjphJg9dgdJbJbrJ
fJbhCwSjtbBRFDHBRFh
wHNDVqJgsbQfnTjVvcC
cbhTDjTHJbvcDjTjhfb
FDhJhJgGdgG9hbGjTHb
FhJRnpJRfBRFJhRJMJB
chwVbFJbBbfhJfRBRJB
cTHbJsMbJhvhVmtBR2Q
chbcD9VbJTDpJvnQBPv
sbcSbfPDbJjVjTDVkVT
cSWjp2kDhbTjTdTgWGb
wgDKbJnDhJDKhQJHJmh
fcJwTVhJhTDtJHJGT9C
BwpcdJhBhphQrhJQJtB
fBRfBbVWKRbRwKh2phB
BfhJhJKbSVtRfhcJchR
bFbJgh2KJDQFWTSbwCh
MkChmgTkjgSWbrDhJ2K
bhbJvbhvJ9TDjWjTDhJ

#########.#########
#...#.............#
#.#.###.#.#.#.#.###
#.#.#...#.#.#.#...#
###.###.#.#.#.#.#.#
#...#...#.#.#.#.#.#
###.###.#.###.###.#
#...#...#...#...#.#
###.#####.#.#.#####
......#...#.#.#....
###.#####.###.###.#
#.....#...#...#...#
#.#.#####.###.#.###
#.#.#.#.#.#...#...#
#.###.#.###.#.###.#
#.....#...#.#.#...#
#.#####.#####.###.#
#.....#...#.....#.#
#########.#########


Room "C":

hbTDjCJbj9TDjJbJbMb
fbTjCBwbJfrTbMVvfBb
nTCJsfnCfJfJbsbJQns
bh2jSWpFvbfcDWSJcbB
NVTKMDQwTWSHbhbhfMv
bTDmqJQRbhJbNQfNQwb
JTjqhbWV9HFqJfFbcSh
hJgTSdKMvPqrqBFDWJb
RMvhDQNVg9JFTmWhbhf
shJbDqbgtcgshwjCcW9
njVgjdGtBhBwqnKRJrs
PgdqhJhRfhQFGKJFhfB
bBRb9GdsJhqfB2hwJfb
rshJHRhBhgGHFdbnCBJ
fBJGdsJHrHhMQNDpJFq
RBhqJFgJwKJscgCcKFp
RchPTvcKRBJHfBRBbhB
BRMqhdQBJhMgQBRNGKR
hbhJjHbnbrvhbhNhJhJ

#########.#########
#.........#.#.....#
###.#####.#.#.###.#
#...#...#.#.....#.#
#.###.#####.#######
#.#...#.......#...#
#.###.#####.#####.#
#.#...........#.#.#
#####.#####.###.#.#
..#...#.........#..
#.#####.###.###.#.#
#...#...#...#...#.#
#.#.#.#.#.#####.###
#.#...#.#.....#...#
###########.#.#.#.#
#.#.........#.#.#.#
#.#####.#####.#####
#.......#.........#
#########.#########


Room "T":

bJbhGKbJb9GgdGgjJhJ
2WQhbnmvJvRJbfNhJQf
bJsBbhFDhMWjh2hbDmv
NDVtntNdbJbPDjhJDkb
MTjWC2DmJbFWThPbhsb
fhGTsJhfJfRbJPkjd9t
RhsbtnSt2mvwSHNJRbB
BbshVTDmbwhwphMJfhQ
fhfhGDjSCwKBJFmh2CR
HwqhbhdjkQfBMq2DJbc
bHJkTjQbsfF9VbPDgbB
hdjqPGmKJfRNgGVJwpB
JqrjqhRnbB2CJNCJbhR
JTQhdgSTp2bwCb9mgbB
hjtMtfMgVjJRwJRJFbJ
bgshJbJhrdJh2hnbNjJ
bQJPTphKfbJbJPDjJrJ
htbQhsMVkhRfwWjTbFK
bvJvhVvJWgWSVTjDjqJ

#########.#########
#.....#.#.....#.#.#
#.###.#.#####.#.#.#
#.#...#.#...#.#.#.#
#.#.#.#.#.#####.#.#
#.#.#.#.#.#.#.#...#
#.###.#.#.#.#.#.###
#.#...#...........#
#.#.#.###.#####.#.#
..#.#.........#.#..
#########.#.###.#.#
#.#.......#.#...#.#
#.#.###.###.###.###
#.#.#...#.#...#...#
#.#######.#####.###
#.............#...#
#####.###.#.#######
#.....#...#.......#
#########.#########


Room "c":

JbTDKhdjTvhbJPbMJhb
NChTWCRPDTvRfRhBJQB
JnTjDkWvhbhRBRfRhRf
fJhbTQbPSVSHRfRFHFH
fn9TCwvBrJhbBRBcbFp
RJvbtBPWVJwvcVSthRb
RJhTVSQMbhfhFGh2kQh
fRJhJT9QbRcVvnjbBcq
fRBRhCbRwWmTDgKJhnK
9kHnKcGSkCnjCbNsJh2
RfPgktbJt2dhnjKnSVJ
fRhJhfbdmb2DTbnjgjh
BfJTdQPQFDgjTDjb2Dh
fBbTtfBfFhcgjGDhbMh
fbMjQBbBNbBwKFjDVkC
FK2hbhMmDKbBfRrTKRB
JcdTbMHcKhPtfwWKRBh
bhcgpBPsNCBfRJhfBwC
2jHhJbJnhRhbNTqhbhb

#########.#########
#...#.....#.......#
#.#####.###.#####.#
#.........#.#...#.#
###.#.#.###.#.#####
#.#.#.#...#.......#
#.#.###.###.###.#.#
#.#.#...#.#...#.#.#
#.#####.#.#.###.#.#
......#.....#.#.#..
#######.###.#.#####
#.......#.........#
#.#.#.#####.#.###.#
#.#.#.#.....#...#.#
#.#########.###.###
#.#...........#.#.#
#####.#.###.#.#.#.#
#.....#.#...#.#...#
#########.#########


Room "2":

hjTpJhPbr9DThrjJrTC
JDTQRB2Kf2DTjWKrWhJ
JTjSQRb9VbhMDKnSTDJ
bhJDtnTsrbFHbhPjTph
wkDp2TjsFDVDSTWhJhf
b2JnDjTmVbPjhbhJfrq
MjDphKhWdTHJbfwWSVh
hJDtJfhJkDjWH2kDjDC
JDCRBfRbVKMDjdSdGKb
CJ9mksnTj9VDJNJhJbP
cbhJB2gTdkjTCPTjbMq
wJhJvPqbQndJNSbPGkb
cDthG9KMqM9TdDgqf2K
FCBbqhbwKhwbJbhbkJR
Rh2hJTjtRMWgGWjpnhf
cdDgbhbqJBbHFghnThR
BNJBbmDTKNhPtwjDgJh
wCrVhbhTkjhJfcjCFgK
JhJhTDTjWGDJbNJhJbJ

#########.#########
#.....#.........#.#
#####.#.#########.#
#.#.#.#.#.#.#...#.#
#.#.#.#.#.#.#.###.#
#.#...#.....#.#...#
#.#.###.#####.#.###
#.#.#...#.#.....#.#
#.#.###.#.#.#####.#
..#.#.....#.....#..
###.###.###.#####.#
#.........#.......#
#.#####.###.#######
#.#...............#
###.#####.#########
#...#.......#.....#
#.#.###.#####.###.#
#.#.#...#.......#.#
#########.#########


Room "n":

rpJCJdjTDvMhbPDJPhb
hNCNjQbJhJNgW9TDWDH
hjWpJsfFVvrWpJPTjJb
hJhBJQnSGhFJcbFTJbf
BfR2j9bJfhwbJbNgbBR
BR2KbNKFvFShJkhRbRB
wWjvBbRndWTDbRJFVtB
FDJbfBfJwjhMbfcWKNH
FJhtNsRnsrTWdvRh2Tb
mbPVD9mTS9DhJrHfrJP
whBrdqRbDmDJMVD9qhR
wbJBJMthd9GT9GbJrWv
RrdsPsRbsfFhfchMSDb
BJbRBhfMQBFbJwjkdGb
JMjQNhbRhfFDbNJfBNJ
MtbkdGJbJbFbPGKJbMh
hRhsJhJjVK2TthcgTHh
MVKJhdTDjmDKwChFgdq
NJhbjHJDjkJbJnbJh2h

#########.#########
#...#.....#...#...#
#.###.###.#.#####.#
#.#...#.#...#.#.#.#
#.###.#.#####.#.#.#
#.#.#.....#...#.#.#
#.#.###.###.###.#.#
#...#...........#.#
#.###.#.#########.#
..#...#...#.....#..
#.###.#.#.#.#####.#
#...#.#.#.......#.#
#########.###.###.#
#...#.......#.....#
###.#####.#####.###
#.#.#.......#.#...#
#.#.#########.#####
#.................#
#########.#########


Room "g":

hbDjdgDKMWKMTJbMDjK
BbJCbJbWtPmVTDWSChf
BRbWTDgTHb2bMJrbnvJ
NmbJhJvJKPbrqPVDhJb
bthWVChJQcTmGWjhrVq
MkDTKNtJRFJhNbJrkbJ
bJrgWDtNStrbMjmHNDs
JDshbGVGKFWjqJWTjCf
bdvhgQrqFmTjDTjgpbR
GqJgvhbJQwgjGjKb2hw
BJjQJdgTtJNKnhcGjhf
bhDkpbfb9JhwGhJnJbt
PDdqfbQJ9dvbwgJbMbJ
BPqPtJfJsNgJb2dSkjK
fJbHbNQMkbwgTChb9hB
BPjDgdtRnbBwCFgpfMq
BfJjQBJBPbBRhRbhJNp
RbJgqJhkHhs2JNjTDCB
2hbSbJTWDC2DTDTDbJh

#########.#########
#.#.#...#.........#
#.#.###.#########.#
#.#.#...#.......#.#
#.#.#.###.#.#######
#.......#.#.#.....#
###.#.###.#####.###
#...#.......#.....#
#######.#.#####.#.#
........#.....#.#..
#.#######.#####.###
#.#...............#
###.#####.###.###.#
#...#.......#...#.#
#.###.#.#.#####.#.#
#.#...#.#.....#.#.#
###.#.#########.#.#
#...#.#.........#.#
#########.#########


Room "W":

rTDjphJMJwKJhrKJGjJ
bhChRwvcbh2twqnjqbh
bhs2SQbnCJpBchbJhcq
2pBJjSQbBbmWvrWHfBb
hVsbDpRfRJ9TJnpPHRf
bTVKhVWmHhQPhrHndVv
MbJ9GjKBhDtBhNGdvMh
wjTHJhVWCJFVqhbcG9K
hMjDTprDsBfJPSdHRfh
DvbhJsJrSk9Hfh2JhJM
hbWQJNGHrsFDVWjTDhR
fbK2VjvMvRwTKMDhrgv
BJSGDTDvrqwhwWTDqhb
fhTvbTgGtJmCFpMJhJB
nDpJjGqfBbRbhwVjVSv
JTWpPqhqNH2jJNGgdTK
rTg9HbjCbMJhbJsh2hb
JMvhbJpnscDSWJNhJhb
hqJDSDVDWmjTjTDTSVH

#########.#########
#...#.#.....#.#...#
#.#.#.#.#####.###.#
#.#.......#...#...#
#####.#######.###.#
#.#.......#.#...#.#
#.###.#####.###.#.#
#...#...#.#...#...#
###.#.###.#.###.###
..#.....#.#.....#..
#.#####.#.#.###.#.#
#.............#...#
#########.#.#.#####
#.........#.#...#.#
#.#####.#.###.###.#
#.#.....#...#.....#
#.###.###########.#
#...#.#.........#.#
#########.#########


Room "R":

hJhbjKhPjvJbKJbMJhb
FHBJgvcHbJQbRBfcTSq
cbfJRhBhwbBfRcSWThJ
fhsR2VQRwGqBRfJbhJB
cjHBhD9HRbhBcVQwqBf
wDhRhpfhRhRn9bhRhRf
fbJBhtNsBRfrHJbBFSH
fFvBrVdWtNtwJRwSWjh
fcDHJbqMSTswDSWbhPh
k9DdbJChJG9tMTjhBfP
BcK2JbmjTtJcSDGKNmt
hfcdpbkGpwhFDKhFhJB
rsRhBrQBRFbcK2bJhGH
fJBPsJRBRfMsNdTDhNC
hPQJ2pBRfbBcK2TjJPQ
JscGpJBf2CfR2gdhbqR
PtRfRJsNpbRJPs2CMdQ
BJhRfJsrQMtbtcbJbJB
bJDvhbqhJBbJHJbjTDq

#########.#########
#.#.#.......#.#...#
#.#.###.###.#.#.###
#...#.#.#.....#...#
#.###.#####.###.###
#.................#
#.#########.#.#####
#.#.........#...#.#
###.#.#.#.#.#####.#
..#.#.#.#.#.....#..
#.###.#####.#.###.#
#.#.....#...#...#.#
#.#####.#.#####.#.#
#.#.....#.#.....#.#
#.###.#.#.#.###.###
#...#.#.#.#.#.....#
#.###.#####.###.#.#
#.#...#.......#.#.#
#########.#########


Room "9":

MgdJbDChJnDTdJhPbPb
fJNGJbBRBJpbtrWVTVh
hJpNCBRBNDshmVbhrhJ
rjmCFvwvJhtbfrhRFDv
bPqfBhBbQhWkvRJfRMJ
JqbFvBRhsJTsJBFWSmb
hbkmKB2KfhJfFVSjJNh
BbvhnsbRBfBRFTDjDTb
fhjChkSkQfFVWgDjgGJ
khP9Dshv29mbJVhbJbP
2GvhbvJTKhwDCJPvbhB
bvbTDdDjVjmpwVqrWSH
hgTdgqMjGjQRwKMWhJh
hbPQbrtJtbQBJwkdjWv
fMsfbQfPsbQBhQbndDJ
nsBchbhRwhJfJkdJwdp
htBFbJGQwpr9CRwChBf
JHJ2KbtJRbBRhbfnJRb
bDTDvhHbqPqhbTWDbNb

#########.#########
#.#.#.....#...#.#.#
#.#.#.#####.###.#.#
#.#.#.#...#.#...#.#
#.#.#.#.###.###.#.#
#.#.#...#...#.#...#
#.#.###.###.#.#.###
#.....#...#.#.....#
#.#.#.#.###.#.###.#
..#.#...........#..
#########.###.#.###
#...........#.#...#
#####.#.#.#######.#
#.....#.#.......#.#
#####.#.#.###.###.#
#.....#.#.#.#.#...#
#####.#####.###.###
#.............#...#
#########.#########


Room "f":

hPDbJphbCfPDjhJbKhJ
NQrJbwmbR2thJhFJfNQ
bfRrHJNDSK2QfBcbRbs
wqfBbJhTpNTmtfBMmCR
chRBFHhJfbTHfRcQJ2q
BbfRBhR2WjphSkHnDjb
fw9HBNthbJ2gjWbJbhb
cqbrVDtf2SdSTjC2sfB
wJbJbgQBJhcDjbJPvcs
kKFhJb2WswSgDjT9bhw
JFVTvhChkmhnDjhbMGQ
rkgjDCwGs2GdGDJhJfB
RJwGbhBbRbQfcGTVhJR
chJ2gCBrHJsfBRbhPjQ
wdDKbfRhPTsJbcWs2bh
RnKbJsfJQhnKhkpNGdb
npFGhJRMsNdtMtwbRwK
MvbhJbtRfJsbRbBJtBJ
nTjhnTHbhrVhnbNbJnh

#########.#########
#.#.....#.....#...#
#.#####.#.#.#####.#
#.#.#...#.#.#.#.#.#
#.#.###.###.#.#.#.#
#.#.#...........#.#
#.#.###########.#.#
#.....#.#...#.#.#.#
#.#####.#.###.#.#.#
..#...#.#.......#..
#.#.###.#.###.#.###
#.#.........#.#...#
#####.###.#.#.###.#
#.......#.#.#...#.#
#.###.#.#####.#.#.#
#.#...#...#...#.#.#
#####.#.#.#.#.#.#.#
#.....#.#.#.#.#.#.#
#########.#########


Room "q":

bjDphbhbDWKrJhMDTbJ
hbDtNtRbJhRfbBcjbJB
RbJVCfRBRNmHBFSJhRB
BNGDSWtNtJQb9VjTvcv
BJHhDjWKfJkjHhPDJBb
BJpJbJKNQbwTDmVDTqR
RJV9mjQJNswjhNTbhbB
2DTqhJwWCcVGgdhb2tB
hTdjK2tJV9pJB2JnjQf
pbJbSKfPdsFbnbJbgV9
BfJDjVsBfhcGdhNgshs
B2GDjGsbwChJcbrtfrt
NgsMTHcKR2jKJMvRfbR
MvfcDJBRnbJVKnKJFKB
RrsBhCJhbJdJNhJhQRf
RJbRhFKJSCBbrhbhJbR
hPpJ2HNphRwVqrHRrhf
hvRhJTDVQBRbMqbFvhb
bTWVTDTDW9VWSDWVDSh

#########.#########
#.#.#.#.#.#...#.#.#
#.#.#.#.#.#.###.#.#
#.....#...#.#.#...#
#.#.#.#.###.#.###.#
#.#.#.........#.#.#
#############.#.#.#
#...........#.....#
#.#########.#.#####
..#.#...........#..
###.#.###.#.###.#.#
#.....#...#.#...#.#
###.#.###.#.#.#.#.#
#...#...#.#.#.#.#.#
#.###.###########.#
#.#...#.......#...#
#####.###.#.#####.#
#.....#...#.#.....#
#########.#########


Room "K":

JpJGTDdgD9dDTdghJrp
hnjHJdsbPsnTKJnJFvJ
2phbKJhJq2jpcjJPvMb
hWsh2KhgGjKbcDhNgHb
PDWth9bJBhbJNDjTvbs
bMDWKRJDmShBPbhbPJB
rHhTkVCJchb29jSvNTt
BMDjsbsfwbcDWhPjChR
RJbhHbsBnpBbhJFhJRB
HJ2pbp2SdSktwVvhDW9
JSpRhmgdmJfnSjpJGgq
hb9mDtBfbhmdTJhbqwC
nGsbrvRFdKRwdbJrgQR
hvfMqbQBfJBRBPtRBRf
brtBPdHfwKRfwvhfBJR
nvfJbhJtBfBhFJhtRrv
Mj9KbdgQhJwCbJgtR2h
FKBbMQRwDpfhbDQhcTh
JbhbHbJ2JfNJbTvJWTb

#########.#########
#.....#.......#.#.#
###.#.#########.#.#
#.#.#...#.#.#.#.#.#
#.#####.#.#.#.#.#.#
#.#.#.....#...#.#.#
#.#.#.###.#.###.#.#
#.....#.......#.#.#
#.#####.#.#.###.#.#
..#.#...#.#.....#..
###.###.#.#.#.#.#.#
#.......#.#.#.#.#.#
#####.#.###.#.#.###
#.....#...#.#.#...#
#####.###.#.###.#.#
#.......#.#...#.#.#
#####.#.#.#.#.###.#
#.....#.#.#.#.#...#
#########.#########


Room "m":

bhjChjCJjsbPDJbKbJh
fJhRbJRJbntRJPhRwvR
NtRfBnQBfbsRBRPmkTv
bFqBfJwHFJfBFVvbnTh
wshRNWsJcbwSWKJPTDC
B2WshC2WkDVTJ2QBPhb
fbTmTtMbcJbPhbSW9TJ
wbMqbSshQhFVTJrbJrC
RMvPpbVjscvMjDSTJBb
tbJqBJbJ9STqrjbJPWd
hrDjW9mTkgTDQPTWVhb
JtJjKJfbQ2gKnmjgjTK
hbJjkgvMqhtRrWJ2jbB
NphbRfbWKhtfFdDgDJB
bW9WtFpPHrQbBFbJMJf
PGtJsJBJhqJrsFdGSpf
BJBMthkDGdJhbBbcKfb
RJvRFpFJRFgDhwpBfcb
hJDvJbJhqR2hJHbhbNh

#########.#########
#.#.#.............#
#.#.###.###########
#.....#.....#.#...#
#####.#.#####.#.###
#...#...#.....#...#
#.#.###.#.#####.#.#
#.#...#.........#.#
#.###.#.#.###.#.#.#
..#.....#...#.#.#..
###.###.#.#.#.#.###
#...#...#.#.#.#...#
#.###.#.###.#######
#.#...#...#.......#
#####.###########.#
#.............#.#.#
#######.#######.###
#.................#
#########.#########


Room "r":

bjTCJhJhGkGdTgGDjbh
rTdmkQBhHJbnJh2Jhbs
hJhRfnsbrDhrgbhb2pf
rqbtJb2mqrhfnDWHbBR
fJTHbshtJRbsbJbhVmq
RbTChQbwvRhfFqfbgvb
fbhsMmW9JNkWShBrVTq
cvhfJRJ9TpBMDj9WTjC
fJwqhqrshkSWbJbPDJB
Vm9JbJHbPmjChBPHMhN
PqwhFDjGsnp2WSmd9jK
FCcCBrgQfh9DGhfBJbs
BfBhJhfbfhtMSCJ2hJB
hfFJhjsJkJRFhFGgTHJ
Jhwbrd9JRMQFpbBNDdK
nDtrQBhPsRBf2K2gpBR
PgHfbwJfRJBcJFpRBRh
JFJwbNpBwbhRPsBhfwC
hWbJbjvbhMTvJhnbhbh

#########.#########
#...#...#.#...#...#
###.###.#.###.#.###
#.#.#.#.#.........#
#.#.#.#.###.#.#.###
#.#.......#.#.#...#
#.#####.#####.#.#.#
#...#.......#.#.#.#
#.###.#.#.#########
..#...#.#.....#....
#.#.#.#.#.#####.###
#.#.#.#.#.........#
#.#.#.#.#.#.#######
#.#.#.#.#.#.......#
#####.#.###.###.###
#.....#...#...#...#
#.###.#.#####.###.#
#...#.#.....#...#.#
#########.#########


Room "j":

JDjGDhbhKNgdjdDpPjC
bjDsJbNjtbfwhnpnvbv
hCJSsNjCR2qnjbFjDhJ
PtbTVTG9HbMjdb2DjJf
h2DdChHFJRfhNTJbhbf
JGTQnDpBJs2sPbPqfRf
PHrHJb2WjQJmvhcDW9H
bhbrWtrTG9pFhwSDJ2h
PVTHJktMvhfcjSjDjTb
HhjdjvhbhJ9VjJrTJbP
bhrQbCbdSTSdjTSDJwq
cVqhbSjtrgjmgDdTdVK
JbhbGhPHbJbsnhnJNKR
JVWDmdHhTjg9TDbPhJb
JjDjqJbDGgvwdgdWjgJ
hDjTDjTKJbJQBRNgbJb
MGDTjgjVCJhHR2JcDTq
JhbDjHbpcSDbwGhnDTb
JjDTDTjVWGDJbNTjDTb

#########.#########
#...#.......#.#.#.#
###.#########.#.#.#
#.........#.#.#...#
###.#####.#.#.#.###
#...#.....#.......#
#.#.#####.#.###.#.#
#.#.#.........#.#.#
#.#.#####.#.#.#.###
..#.#.....#.#.#....
###################
#.............#...#
#####.###.#.#.#.###
#.....#...#.#.....#
#########.###.#.###
#.........#.#.#...#
#######.###.#.###.#
#.......#.......#.#
#########.#########


Room "w":

JbphTDKbMHhrbJbPTjh
cJ2DjTkqBJsfbcSVhJb
2KbhjpwDHJRcVSJbJRf
hQfJhtFJhBRcjhJFSqf
JntRbQBrSqRBrbBRJGH
njSWTVsfrh2SsbBcDVJ
bhbKhTtwShbhfRBRPJb
NtbQbjSsrJfBcvRfcbf
PQhBrbJRwJBFVjvwSgH
sJfRfhnsRbRfJbhwbJP
wDkv2Sg9mW9QcWSqbJf
chRMGdsbRJtcVgGdWmq
wCBRBRfJsPQwpBR2pFC
RJhRbRfJsJhbfJcpJhB
FpMHMshMHrGgkpJBrbR
RJRrqFCwCRJfhbJWkpb
FJhJhRBRfRPmgGdJh2b
JbJdSQbJhJBbRf2TjdJ
JVDvhWjDTChbq2Tjbnb

#########.#########
#.#...#...#.....#.#
#.###.#.###.#####.#
#.#.#.....#.#.....#
#.#.#.#####.#.#####
#...#.#.#.#.....#.#
###.#.#.#.#.#####.#
#...#.#.#.....#...#
#.#.#.#.#.#####.###
..#.#...........#..
#.###.#.#.#.###.#.#
#.#...#.#.#.#.....#
#.###.#.###.#.#####
#.#...#...#.#.....#
#.###.#.###.#####.#
#...#.#.#.......#.#
#.#.###.###.#.#.###
#.#.#.....#.#.#...#
#########.#########
	
`
}

func (t Day12) Part1Solution() string {
	return solvePart1(t.Part1Input())
}

func (t Day12) Part2Problem() string {
	return `
This is another test.	
`
}

func (t Day12) Part2TestInput() string {
	return "1, 2, 3, 4"
}

func (t Day12) Part2TestSolution() string {
	return solvePart2(t.Part2TestInput())
}

func (t Day12) Part2Input() string {
	return "1, 2, 3, 4"
}

func (t Day12) Part2Solution() string {
	return solvePart2(t.Part2Input())
}
