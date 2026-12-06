// Fixed, native-free workloads shared by timing and instruction counting.

public loop_mix(rounds)
{
    new value = 17;
    for (new i = 0; i < rounds; i++)
    {
        if (i & 1)
            value = (value * 3 + i) % 4093;
        else
            value = (value * 5 + i) % 4093;
    }
    return value;
}

stock element_value(key)
{
    switch (key)
    {
        case 0: return 7;
        case 1: return 13;
        case 2: return 17;
        default: return 23;
    }
    return 0;
}

public array_switch(rounds)
{
    new values[16];
    for (new i = 0; i < 16; i++)
        values[i] = element_value(i & 3) + i;
    new total;
    for (new i = 0; i < rounds; i++)
    {
        new slot = i & 15;
        total += values[slot];
        values[slot] = (values[slot] + 1) & 63;
    }
    return total;
}

stock descend(depth)
{
    if (depth <= 0)
        return 0;
    return depth + descend(depth - 1);
}

public call_stack(depth)
{
    return descend(depth);
}
