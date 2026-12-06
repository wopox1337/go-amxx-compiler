#pragma semicolon 1
#include "lib.inc"

enum Slot:SlotCount {
    Slot_First,
    Slot_Last
};

new global;
new Custom:handle;
forward report(index);

public @main(id) {
    new first = id;
    new Slot:slot = Slot_First;
    {
        new global = first;
        report(global);
    }
    for (new i = 0; i < SlotCount; i++) {
        report(i);
    }
    report(global);
    report(i);
    report(read_shared());
    report(hidden);
    new Custom:other;
    handle = Custom:slot;
    goto done;
done:
    report(id);
}

public report(index) {
    return index;
}
