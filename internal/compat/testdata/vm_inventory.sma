// SPDX-License-Identifier: GPL-3.0-or-later
// A server-agnostic inventory calculation with no engine-native dependencies.

enum _:Item {
    ITEM_FLAGS,
    ITEM_POINTS
}

const ItemCount = 3;
stock const Items[ItemCount][Item] = {
    {1, 4},
    {2, 9},
    {4, 17}
};

stock active_points(flags) {
    new points;
    for (new i = 0; i < ItemCount; i++) {
        if (flags & Items[i][ITEM_FLAGS]) {
            points += Items[i][ITEM_POINTS];
        }
    }
    return points;
}

public inventory_points(flags) {
    return active_points(flags & 7);
}

public inventory_format(width) {
    new original[] = "Hi";
    new moved[] = "Go";
    for (new i = 0; i < sizeof original; i++) {
        moved[i] = original[i];
    }
    return (moved[0] + moved[1]) * width;
}
