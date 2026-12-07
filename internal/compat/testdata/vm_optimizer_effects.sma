/* Deliberately small, using no SDK or extension module. The original VM
 * host supplies the trace native and checks the observable call sequence. */
native trace_step(code, &value);
new shared;

stock pair(left, right) {
    return left * 10 + right;
}

public optimizer_effects(mode) {
    new local = 10;
    shared = 100;
    if (mode && trace_step(1, local)) {
        local++;
    }
    new value = pair(trace_step(2, local), trace_step(3, shared));
    if (mode) {
        local += trace_step(4, shared) * 0;
    }
    return (local + value) * 1000 + shared;
}
