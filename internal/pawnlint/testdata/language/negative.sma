#pragma semicolon 1
enum Badge:BadgeCount { FirstBadge };
stock SDKWrapper() { return 7; }
static stock used() { return 1; }
stock adjust(points) { return points; }
public pick(flag) {
    if (flag) {
        return 2;
    } else {
        return 3;
    }
    return 4;
}
public main() {
    new Badge:tagged = Badge:1;
    return used() + adjust(_:Badge:tagged) + pick(1);
}
