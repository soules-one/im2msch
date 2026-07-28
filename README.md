# im2msch
Program that creates Mindustry schematics for you images

## Usage
Either clone and compile main.go on your PC or download version for your OS in release section.
As of now, png and jpeg are supported.

There is no validation checks for sizes of schematics so be aware it might not be correct

`im2msch filename schematic_name width height [area] --palette-step=[value] --palette-size=[value] --tolerance=[value]
`

If width and height are set to 80x80 or 176x176 schematic will use logic display and large logic display instead of tiles.

After generation you will find preview image, processors programs, binary schematic and txt string in .schem.txt file that you can import in game.

##### flags and area are optional and used for schematic optimisation

area is value that defines smallest area of a drawn element on screen (by pixels)

palette-step is a value that defines how much is deference between colors RGB value. If set to i, each color would be rounded to closesth i'th color/

palette-size is value that defines how many different colors will be drawn. It selects top palette-size colors and others are rounded to closest from palette.

tolerance is value that defines how much colors of two neighbor nodes should close for program to replace them with one bigger node during optimisation.

## How it works

Image are being compressed into quad-tree (which consist of hierarchy of rectangles).

Since each subtree represent independent part of image, so we split tree into list of subtrees of set size (so number of draw commands for at least 1 part of image would meet in-game processor limit). 

After that, since each subtree is independent part of image, we could flatten tree and sort it by each tree node height (where each rank actually represents drawn image layer) or draw leaf nodes on top of dominant color of this subtree. We also can merge some rectangles to make programs more compact and fast. Programms runs both compressions for each subtree, chosing smallest one.

After all optimisation we build draw programs for each flattened subtree and then pack them into processors (if there is enough space, processor can actually draw more than one subtree).

Then we save schematic of tiled display with programmed processors.
Schematic also have switch that can start image regeneration.

## Known bugs/issues
- display border calculation is not implemented
- on map with lots of processors some draw operation can be omitted, so you may need to press switch to build image properly. As far as I concerned, it is not fixable due to a way my algorithm builds image. Drawing image several times may still be ineffective and taking more time for image to draw.

## Features to implement
- greedy compression algorithms (slow and not totally accurate but may reduce image build speed and command count).
- gif support
- different processors placements and display blocks
- different processors setups (like one processor and memory blocks)
- simple GUI
- proper documentation

