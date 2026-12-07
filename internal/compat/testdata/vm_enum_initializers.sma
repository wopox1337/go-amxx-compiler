// SPDX-License-Identifier: GPL-3.0-or-later
// Contrast enum-field initializers with flat numeric extents (AMXX #927).
enum _:Rows { RowFirst, RowSecond, RowThird, RowEnd }

stock const byShape[Rows] = { -7, ... };
stock const byField[Rows] = { 10, 20, 30, 40 };
stock const byValue[RowEnd] = { -7, ... };
stock const byLiteral[3] = { 2, 4, ... };

public enum_initializer(test) {
    switch (test) {
        case 0: return byShape[RowFirst];
        case 1: return byShape[RowSecond];
        case 2: return byShape[RowEnd];
        case 3: return byField[RowThird];
        case 4: return byValue[2];
        case 5: return byLiteral[2];
    }
    return -99;
}
