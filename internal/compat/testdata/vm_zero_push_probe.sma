/*
 * Test-only hand-emitted pair; never enables a compiler transform.
 * The frame-local zero store survives both variants. A different value
 * is loaded into PRI before anything else reads PRI after the push.
 */
native trace_step(code, &value);

public optimizer_zero_push(mode)
{
    new score = mode, argument = -1, observed = 10;
    if (mode < 0)
    {
        trace_step(5, observed);
        return observed + score;
    }
    score = 0;
#if defined USE_IMMEDIATE_PUSH
    #include "vm_zero_push_after.inc"
#else
    #include "vm_zero_push_before.inc"
#endif
    #emit load.s.pri mode
    #emit pop.alt
    #emit stor.s.alt argument

    trace_step(argument, observed);
    trace_step(mode, observed);
    return observed + score;
}
