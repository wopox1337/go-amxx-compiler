#pragma semicolon 1
enum Badge:BadgeCount { FirstBadge };
static stock abandoned() { return 7; }
score() { return 1; }
stock adjust(score) { return score; }
public pick(flag) {
    if (flag) {
        return 2;
    } else {
        exit 3;
    }
    return 4;
}
public main() {
    new Badge:tagged = Badge:1;
    return score() + adjust(_:Badge:Badge:tagged) + pick(1);
}
