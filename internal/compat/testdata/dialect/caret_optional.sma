#pragma semicolon 0
#pragma rational Float
#define PICK(%1,%2) ((%1) + \
                   (%2))

enum Coordinates {
    CoordX,
    CoordY,
}

public @dialect_case()
{
    new Float:time = 1.25
    new text[] = "say ^"yes^" // not a comment"
    new raw[] = ^"C:^temp"
    new packed[] = !"A"
    new points[Coordinates]
    points[CoordX] = PICK(1, 2)
    /* a block comment
       over two physical lines */
    return points[CoordX] + text[4] + raw[2] + packed{0} + _:time
}
