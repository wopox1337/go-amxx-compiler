public pawn_probe(value) {
    return value * 4 - 3;
}

public pawn_arrays(seed) {
    new values[2][3] = {{1, 2, 3}, {4, 5, 6}};
    new sum;
    for (new row = 0; row < sizeof values; row++) {
        for (new column = 0; column < sizeof values[]; column++) {
            sum += values[row][column];
        }
    }
    values[1][2] += seed;
    return sum + values[1][2];
}

public pawn_switch(value) {
    switch (value) {
        case 2, 4, 6: return 100 + value;
        case 8 .. 10: return 200 + value;
    }
    return -value;
}

public pawn_logic(value) {
    new side_effects;
    if (value && ++side_effects) {
        return side_effects + 10;
    }
    return side_effects;
}

const Limit = 11;

public pawn_shadow(addend) {
    const Limit = 29;
    return Limit + addend;
}

public pawn_global(addend) {
    return Limit + addend;
}

public pawn_step() <motor:ready> {
    state motor:running;
    return 1;
}

public pawn_step() <motor:running> {
    return 2;
}

public pawn_step() <> {
    return 0;
}

public pawn_state(addend) {
    state motor:ready;
    return pawn_step() + pawn_step() + addend;
}

#pragma rational Float

public Float:pawn_float(value) {
    if (value) {
        return 1.0;
    }
    return 3.125;
}

ProbeValue:operator+(ProbeValue:a, ProbeValue:b) {
    return ProbeValue:(_:a + _:b);
}

public pawn_operator(increment) {
    new ProbeValue:value = ProbeValue:2;
    return _:(value + ProbeValue:increment);
}
